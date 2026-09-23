package api_test

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api"
	"mempalace/internal/domain"
	"mempalace/internal/infra"
	"mempalace/internal/service"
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

func newMuxWith(rand *fakeRand, ids *fakeIDs) http.Handler {
	return newMuxWithLimits(rand, ids, domain.DefaultLimits())
}

func newMuxWithLimits(rand *fakeRand, ids *fakeIDs, limits domain.Limits) http.Handler {
	store := infra.NewMemoryStore(time.Hour)
	return api.NewMux(service.New(store, rand, ids, limits), func() bool { return true }, "../../../frontend/web", limits)
}
