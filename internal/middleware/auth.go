package middleware

import (
	"net/http"
	"os"

	"github.com/labstack/echo/v4"
)

// APIKeyAuth returns middleware that validates the X-API-Key header
// against the API_KEY environment variable.
func APIKeyAuth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			expectedKey := os.Getenv("API_KEY")
			if expectedKey == "" {
				// If no API_KEY is configured, reject all requests
				// to prevent accidental open access in production.
				return echo.NewHTTPError(http.StatusInternalServerError, "API_KEY not configured")
			}

			providedKey := c.Request().Header.Get("X-API-Key")
			if providedKey == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing API key")
			}

			if providedKey != expectedKey {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid API key")
			}

			return next(c)
		}
	}
}
