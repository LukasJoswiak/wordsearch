package handlers

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestEmbeddedWebFiles(t *testing.T) {
	router := mux.NewRouter()
	New(nil).Init(router)
	for _, path := range []string{"/", "/static/css/style.css", "/static/js/main.js", "/static/favicon-32x32.png", "/favicon.ico"} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 200 || rec.Body.Len() == 0 {
			t.Errorf("%s: status %d, %d bytes", path, rec.Code, rec.Body.Len())
		}
		if path == "/" && !strings.Contains(rec.Body.String(), "Word Search Solver") {
			t.Error("missing home page title")
		}
	}
}
