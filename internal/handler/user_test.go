package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCreateUserRejectsBadInput(t *testing.T) {
	app := gin.New()
	app.POST("/users", NewUserHandler(nil).Create) // bad input must never reach the database

	for name, body := range map[string]string{
		"not json":       `{`,
		"bad email":      `{"email":"nope","password":"password1","full_name":"A"}`,
		"short password": `{"email":"a@example.com","password":"short","full_name":"A"}`,
		"long password":  `{"email":"a@example.com","password":"` + strings.Repeat("a", 73) + `","full_name":"A"}`,
		"no name":        `{"email":"a@example.com","password":"password1"}`,
	} {
		w := httptest.NewRecorder()
		app.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", name, w.Code)
		}
	}
}

func TestGetUserRejectsBadID(t *testing.T) {
	app := gin.New()
	app.GET("/users/:id", NewUserHandler(nil).GetByID)

	w := httptest.NewRecorder()
	app.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/users/8c35b0c6-1d20-45c2-8486-3b30884492a", nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("got %d, want 400", w.Code)
	}
}
