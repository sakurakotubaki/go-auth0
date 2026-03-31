package main

import (
	"net/http"

	"github.com/labstack/echo-contrib/session"
	"github.com/labstack/echo/v4"
)

// RequireAuth is middleware that redirects unauthenticated users to the home page.
func RequireAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		sess, err := session.Get("auth-session", c)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}

		if sess.Values["profile"] == nil {
			return c.Redirect(http.StatusTemporaryRedirect, "/")
		}

		return next(c)
	}
}
