package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSameOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/x", sameOrigin, func(c *gin.Context) { c.Status(204) })
	cases := map[string]int{"": 204, "http://127.0.0.1:8080": 204, "https://evil.example": 403}
	for origin, want := range cases {
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/x", strings.NewReader("{}"))
		req.Header.Set("Content-Type", "text/plain")
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Errorf("origin %q: %d, want %d", origin, w.Code, want)
		}
	}
}
