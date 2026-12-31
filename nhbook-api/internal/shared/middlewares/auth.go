package middlewares

import (
	"net/http"
	"slices"
	"strings"

	"github.com/NewHorizonIT/nhbook-api/internal/shared/config"
	"github.com/NewHorizonIT/nhbook-api/pkg/auth"
	"github.com/NewHorizonIT/nhbook-api/pkg/errs"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RoleAdmin is the role claim of administrators, as stored by the auth module.
const RoleAdmin = "ADMIN"

const (
	userIDKey   = "user_id"
	userRoleKey = "user_role"
)

// RequireAuth rejects requests without a valid access token with 401
// and makes the token's user available to UserID and RequireRole.
func RequireAuth(cnf config.JWTConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, token, _ := strings.Cut(c.GetHeader("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") || token == "" {
			abort(c, errs.CodeUnauthorized, "Missing bearer token", http.StatusUnauthorized)
			return
		}

		claims, err := auth.ParseJWT(token, cnf.Secret, auth.AccessToken)
		if err != nil || uuid.Validate(claims.Subject) != nil {
			abort(c, errs.CodeUnauthorized, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		c.Set(userIDKey, claims.Subject)
		c.Set(userRoleKey, claims.Role)
		c.Next()
	}
}

// RequireRole rejects users that have none of the given roles with 403.
// It must come after RequireAuth.
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !slices.Contains(roles, c.GetString(userRoleKey)) {
			abort(c, errs.CodeForbidden, "You do not have permission to do this", http.StatusForbidden)
			return
		}
		c.Next()
	}
}

// UserID returns the ID of the logged-in user, always a valid UUID.
// It is empty on routes without RequireAuth.
func UserID(c *gin.Context) string {
	return c.GetString(userIDKey)
}

func abort(c *gin.Context, code errs.ErrorCode, message string, status int) {
	HandleError(c, errs.NewDomainError(code, message, status))
	c.Abort()
}
