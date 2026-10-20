//go:build integration

package api_test

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api"
	"mempalace/internal/api/session"
	"mempalace/internal/domain/game"
	"mempalace/internal/domain/identity"
	"mempalace/internal/infra/memory"
	"mempalace/internal/infra/oauth"
	authsvc "mempalace/internal/service/auth"
	roundsvc "mempalace/internal/service/rounds"
)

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

func (g *fakeIDs) NewID() string {
	id := g.ids[g.pos%len(g.ids)]
	g.pos++
	return id
}

func init() {
	gin.SetMode(gin.TestMode)
}

// testSetup wires rounds + auth on one shared memory store and logs in a
// fixed test user, returning the mux plus a session cookie for authed calls.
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
	store := memory.NewMemoryStore()
	svc := roundsvc.New(store, rand, ids, limits, time.Hour)
	authSvc := authsvc.New(store, store, ids, authsvc.DefaultSessionTTL())
	user, raw, err := authSvc.Login(context.Background(), authsvc.OAuthProfile{
		Provider:    identity.ProviderGoogle,
		ProviderSub: "test-sub",
		Email:       "test@example.com",
		EmailVerify: true,
		Name:        "Test",
	})
	if err != nil {
		panic(err)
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
