package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCreatePetRejectsBadInput(t *testing.T) {
	app := gin.New()
	app.POST("/pets", NewPetHandler(nil).Create) // bad input must never reach the database

	for name, body := range map[string]string{
		"not json":    `{`,
		"no name":     `{"user_id":"8c35b0c6-1d20-45c2-8486-3b3088449200"}`,
		"no user id":  `{"name":"Milo"}`,
		"bad user id": `{"name":"Milo","user_id":"nope"}`,
	} {
		w := httptest.NewRecorder()
		app.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/pets", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", name, w.Code)
		}
	}
}
