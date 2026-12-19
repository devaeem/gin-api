package pagination

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestNew(t *testing.T) {
	for query, want := range map[string][3]int{ // page, limit, offset
		"":                  {1, 10, 0},
		"?page=3&limit=20":  {3, 20, 40},
		"?page=0&limit=-1":  {1, 10, 0},
		"?page=x&limit=abc": {1, 10, 0},
		"?limit=100":        {1, 100, 0},
		"?limit=101":        {1, 10, 0},
	} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("GET", "/"+query, nil)
		p := New(c)
		if got := [3]int{p.Page, p.Limit, p.Offset()}; got != want {
			t.Errorf("%q: got %v, want %v", query, got, want)
		}
	}
}
