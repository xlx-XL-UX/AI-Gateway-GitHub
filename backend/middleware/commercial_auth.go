package middleware

import (
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// SessionOrTokenReadOnlyAuth authenticates browser sessions first and falls
// back to an API token without requiring the token to have remaining quota.
// It is intended for read-only commercial compatibility endpoints.
func SessionOrTokenReadOnlyAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		if id := session.Get("id"); id != nil {
			c.Set("id", id)
			c.Next()
			return
		}

		TokenAuthReadOnly()(c)
	}
}
