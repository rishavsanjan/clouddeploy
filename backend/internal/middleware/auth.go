package middleware

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"

    "clouddeploy/internal/config"
)

func AuthMiddleware(cfg *config.Config) gin.HandlerFunc {

    return func(c *gin.Context) {

        authHeader := c.GetHeader("Authorization")

        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "Authorization token required",
            })
            c.Abort()
            return
        }

        parts := strings.SplitN(authHeader, " ", 2)

        if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "Invalid authorization header",
            })
            c.Abort()
            return
        }

        tokenString := parts[1]

        claims := &jwt.RegisteredClaims{}

        token, err := jwt.ParseWithClaims(
            tokenString,
            claims,
            func(token *jwt.Token) (interface{}, error) {

                if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
                    return nil, jwt.ErrSignatureInvalid
                }

                return []byte(cfg.JWTSecret), nil
            },
        )

        if err != nil || !token.Valid || claims.Subject == "" {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "Invalid or expired token",
            })
            c.Abort()
            return
        }

        c.Set("user_id", claims.Subject)

        c.Next()
    }
}