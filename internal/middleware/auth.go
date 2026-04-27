package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/labstack/echo/v4"
)

// APIKeyAuth returns middleware that validates the API key from the
// Authorization header (Bearer token) or X-API-Key header.
// The expected key is read from the API_KEY environment variable.
func APIKeyAuth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			expectedKey := os.Getenv("API_KEY")
			if expectedKey == "" {
				// If no API_KEY is configured, reject all requests
				// to avoid accidentally leaving endpoints unprotected.
				return echo.NewHTTPError(http.StatusInternalServerError, "API_KEY not configured")
			}

			// Check Authorization header first (Bearer token)
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader != "" {
				if strings.HasPrefix(authHeader, "Bearer ") {
					token := strings.TrimPrefix(authHeader, "Bearer ")
					if token == expectedKey {
						return next(c)
					}
				}
			}

			// Fallback to X-API-Key header
			apiKey := c.Request().Header.Get("X-API-Key")
			if apiKey == expectedKey {
				return next(c)
			}

			return echo.NewHTTPError(http.StatusUnauthorized, "invalid or missing API key")
		}
	}
}
