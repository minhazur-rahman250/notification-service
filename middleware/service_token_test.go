package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequireToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(requireToken("the-right-token"))
	router.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })

	for header, want := range map[string]int{
		"":                        http.StatusUnauthorized,
		"the-right-token":         http.StatusUnauthorized,
		"Bearer ":                 http.StatusUnauthorized,
		"Bearer the-wrong-token":  http.StatusUnauthorized,
		"Bearer the-right-token":  http.StatusOK,
		"Bearer the-right-token ": http.StatusUnauthorized,
	} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("Authorization", header)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != want {
			t.Errorf("header %q: got %d, want %d", header, response.Code, want)
		}
	}
}
