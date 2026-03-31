package main

import (
	"net/http"

	"github.com/labstack/echo-contrib/session"
	"github.com/labstack/echo/v4"
)

// userHandler renders the user profile page.
func userHandler(c echo.Context) error {
	sess, err := session.Get("auth-session", c)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	profile := sess.Values["profile"].(map[string]interface{})

	return c.Render(http.StatusOK, "user.html", map[string]interface{}{
		"profile": profile,
	})
}

// userAPIHandler returns the user profile as JSON.
func userAPIHandler(c echo.Context) error {
	sess, err := session.Get("auth-session", c)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	profile := sess.Values["profile"].(map[string]interface{})

	return c.JSON(http.StatusOK, profile)
}
