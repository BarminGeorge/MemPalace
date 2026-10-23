//go:build integration

package api_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	testpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"mempalace/internal/api"
	"mempalace/internal/api/session"
	"mempalace/internal/domain/game"
	"mempalace/internal/domain/identity"
	"mempalace/internal/infra/oauth"
	pgstore "mempalace/internal/infra/postgres"
	authsvc "mempalace/internal/service/auth"
	roundsvc "mempalace/internal/service/rounds"
)

var (
	testDSN    string
	testPool   *pgxpool.Pool
	testPools  []*pgxpool.Pool
	testPoolsM sync.Mutex
	testSeq    atomic.Int64
)

func TestMain(m *testing.M) {
	ctx := context.Background()
	container, err := testpostgres.Run(ctx, "postgres:16-alpine",
		testpostgres.WithDatabase("mempalace"),
		testpostgres.WithUsername("mempalace"),
		testpostgres.WithPassword("mempalace"),
		testpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "start postgres container (is Docker running?): %v\n", err)
		os.Exit(1)
	}
	testDSN, err = container.ConnectionString(ctx, "sslmode=disable")
	if err == nil {
		testPool, err = pgxpool.New(ctx, testDSN)
	}
	if err != nil {
		_ = container.Terminate(ctx)
		fmt.Fprintf(os.Stderr, "connect to postgres container: %v\n", err)
		os.Exit(1)
	}

	code := m.Run()

	testPoolsM.Lock()
	for _, pool := range testPools {
		pool.Close()
	}
	testPoolsM.Unlock()
	testPool.Close()
	if err := container.Terminate(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "terminate postgres container: %v\n", err)
	}
	os.Exit(code)
}

// newTestPool gives each setup an isolated schema inside the shared container.
// Tests reuse user and round IDs, so a shared schema would collide.
func newTestPool() *pgxpool.Pool {
	ctx := context.Background()
	schema := fmt.Sprintf("test_%d", testSeq.Add(1))
	if _, err := testPool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		panic(fmt.Sprintf("create schema %s: %v", schema, err))
	}
	cfg, err := pgxpool.ParseConfig(testDSN)
	if err != nil {
		panic(fmt.Sprintf("parse postgres dsn: %v", err))
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		panic(fmt.Sprintf("open schema %s: %v", schema, err))
	}
	if err := applyMigrations(ctx, pool); err != nil {
		panic(fmt.Sprintf("migrate schema %s: %v", schema, err))
	}
	testPoolsM.Lock()
	testPools = append(testPools, pool)
	testPoolsM.Unlock()
	return pool
}

func applyMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	paths, err := filepath.Glob(filepath.Join("..", "..", "migrations", "*.sql"))
	if err != nil {
		return err
	}
	sort.Strings(paths)
	if len(paths) == 0 {
		return errors.New("no migrations found")
	}
	for _, path := range paths {
		raw, err := os.ReadFile(path) //nolint:gosec // fixed migrations directory
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, string(raw)); err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(path), err)
		}
	}
	return nil
}

type fakeRand struct {
	values []int
	pos    int
}

func (r *fakeRand) Intn(n int) int {
	value := r.values[r.pos%len(r.values)] % n
	r.pos++
	return value
}

type fakeIDs struct {
	ids []string
	pos int
}

// NewID keeps UUID literals intact and turns short test labels ("u1") into
// deterministic UUIDs, because the PostgreSQL schema uses UUID columns.
func (g *fakeIDs) NewID() string {
	id := g.ids[g.pos%len(g.ids)]
	g.pos++
	if _, err := uuid.Parse(id); err == nil {
		return id
	}
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("mempalace-test:"+id)).String()
}

func init() {
	gin.SetMode(gin.TestMode)
}

type testSetup struct {
	mux     http.Handler
	authSvc *authsvc.AuthService
	cookie  *http.Cookie
	userID  string
}

func newAuthedSetup(rand *fakeRand, ids *fakeIDs) *testSetup {
	return newAuthedSetupLimits(rand, ids, game.DefaultLimits())
}

func newAuthedSetupLimits(rand *fakeRand, ids *fakeIDs, limits game.Limits) *testSetup {
	return newAuthedSetupVersionLimits(rand, ids, limits, "dev")
}

func newAuthedSetupVersionLimits(rand *fakeRand, ids *fakeIDs, limits game.Limits, version string) *testSetup {
	pool := newTestPool()
	svc := roundsvc.New(pgstore.New(pool), rand, ids, limits, time.Hour)
	authSvc := authsvc.New(pgstore.NewUser(pool), pgstore.NewSession(pool), ids, authsvc.DefaultSessionTTL())
	user, raw, err := authSvc.Login(context.Background(), authsvc.OAuthProfile{
		Provider:    identity.ProviderGoogle,
		ProviderSub: "test-sub",
		Email:       "test@example.com",
		EmailVerify: true,
		Name:        "Test",
	})
	if err != nil {
		panic(fmt.Sprintf("test login: %v", err))
	}
	providers := &oauth.Providers{Pending: oauth.NewPending()}
	mux := api.NewMux(api.Deps{
		Rounds: svc, Auth: authSvc, Providers: providers,
		AuthCfg:    session.AuthConfig{Env: "dev"},
		SessionTTL: 7 * 24 * time.Hour, CheckHealth: func(context.Context) bool { return true },
		WebDir: "../../../frontend/web", Limits: limits,
		AuthProviders: []string{"google", "github"}, Version: version,
	})
	return &testSetup{
		mux: mux, authSvc: authSvc,
		cookie: &http.Cookie{Name: "mp_session", Value: raw}, //nolint:gosec // test-only session cookie
		userID: user.ID,
	}
}

// newMuxWith keeps the old name for tests that don't need auth;
// it returns an authed mux (rounds now require a session).
func newMuxWith(rand *fakeRand, ids *fakeIDs) http.Handler {
	return newAuthedSetup(rand, ids).mux
}

func newMuxWithVersion(rand *fakeRand, ids *fakeIDs, version string) http.Handler {
	return newAuthedSetupVersionLimits(rand, ids, game.DefaultLimits(), version).mux
}
