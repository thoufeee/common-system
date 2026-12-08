package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/thoufeee/common-system/response"
)

type contextKey string

const (
	UserIDKey   contextKey = "user_id"
	UserRoleKey contextKey = "user_role"
)

type AccessClaims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`

	jwt.RegisteredClaims
}

// punlic authentication middleware
func Authentication(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenString string

		// Read Authorization header
		authHeader := c.GetHeader("Authorization")

		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)

			if len(parts) != 2 ||
				!strings.EqualFold(parts[0], "Bearer") ||
				strings.TrimSpace(parts[1]) == "" {

				unauthorized(c, "Invalid authorization format")
				return
			}

			tokenString = strings.TrimSpace(parts[1])
		} else {
			// Fall back to access token cookie
			cookieToken, err := c.Cookie("access_token")
			if err != nil {
				unauthorized(c, "Access token is required")
				return
			}

			tokenString = cookieToken
		}

		if tokenString == "" {
			unauthorized(c, "Access token is required")
			return
		}

		claims := &AccessClaims{}

		token, err := jwt.ParseWithClaims(
			tokenString,
			claims,
			func(token *jwt.Token) (any, error) {
				// Explicitly verify the signing method
				if token.Method != jwt.SigningMethodHS256 {
					return nil, jwt.ErrSignatureInvalid
				}

				return []byte(jwtSecret), nil
			},
			jwt.WithValidMethods([]string{
				jwt.SigningMethodHS256.Alg(),
			}),
		)

		if err != nil || token == nil || !token.Valid {
			unauthorized(c, "Invalid or expired access token")
			return
		}

		// Resolve user ID from custom claim or subject
		userID := claims.UserID
		if userID == "" {
			userID = claims.Subject
		}

		if userID == "" || claims.Role == "" || claims.ExpiresAt == nil {
			unauthorized(c, "Invalid access token claims")
			return
		}

		// Validate UUID format
		if _, err := uuid.Parse(userID); err != nil {
			unauthorized(c, "Invalid user identity")
			return
		}

		// Store identity in Gin context
		c.Set(string(UserIDKey), userID)
		c.Set(string(UserRoleKey), claims.Role)

		// Also store identity in request context
		ctx := context.WithValue(
			c.Request.Context(),
			UserIDKey,
			userID,
		)

		ctx = context.WithValue(
			ctx,
			UserRoleKey,
			claims.Role,
		)

		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

// middleware for  check user  roles
func RequireRoles(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleValue, exists := c.Get(string(UserRoleKey))

		if !exists {
			c.AbortWithStatusJSON(
				response.StatusUnauthorized,
				response.Error(
					response.CodeUnauthorized,
					"Authentication required",
				),
			)
			return
		}

		userRole, ok := roleValue.(string)

		if !ok || userRole == "" {
			c.AbortWithStatusJSON(
				response.StatusUnauthorized,
				response.Error(
					response.CodeUnauthorized,
					"Invalid user identity",
				),
			)
			return
		}

		for _, allowedRole := range allowedRoles {
			if userRole == allowedRole {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(
			response.StatusForbidden,
			response.Error(
				response.CodeForbidden,
				"You don't have permission to access this resource",
			),
		)
	}
}

// helper for unathorized messages
func unauthorized(c *gin.Context, message string) {
	c.AbortWithStatusJSON(
		response.StatusUnauthorized,
		response.Error(
			response.CodeUnauthorized,
			message,
		),
	)
}

// helper too get user id
func GetUserID(ctx context.Context) string {
	userID, _ := ctx.Value(UserIDKey).(string)
	return userID
}

// helper to get user role
func GetUserRole(ctx context.Context) string {
	role, _ := ctx.Value(UserRoleKey).(string)
	return role
}
