package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// RequireServiceToken lets in only callers that know SERVICE_TOKEN, such as the learning platform.
// The service will not start without a token, so it can never be open by mistake.
func RequireServiceToken() gin.HandlerFunc {
	token := os.Getenv("SERVICE_TOKEN")
	if len(token) < 32 {
		log.Fatal("SERVICE_TOKEN must have at least 32 characters. See .env.example.")
	}
	return requireToken(token)
}

func requireToken(token string) gin.HandlerFunc {
	want := sha256.Sum256([]byte(token))
	return func(c *gin.Context) {
		given, isBearer := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		got := sha256.Sum256([]byte(given))
		// A constant-time comparison gives no hint about how much of a guess was right.
		if !isBearer || subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "service token required"})
			return
		}
		c.Next()
	}
}
