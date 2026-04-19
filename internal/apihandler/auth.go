package apihandler

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/thomiceli/opengist/internal/db"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token  string `json:"token"`
	UserID uint   `json:"user_id"`
}

func generateToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func APILogin(c echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return jsonError(c, http.StatusBadRequest, "Invalid request body")
	}

	if req.Username == "" {
		return jsonError(c, http.StatusBadRequest, "Username is required")
	}
	if req.Password == "" {
		return jsonError(c, http.StatusBadRequest, "Password is required")
	}

	user, err := db.GetUserByUsername(req.Username)
	if err != nil {
		return jsonError(c, http.StatusUnauthorized, "Invalid username or password")
	}

	if !user.VerifyPassword(req.Password) {
		return jsonError(c, http.StatusUnauthorized, "Invalid username or password")
	}

	token, err := generateToken()
	if err != nil {
		return jsonError(c, http.StatusInternalServerError, "Failed to generate token")
	}

	user.ApiToken = token
	if err := user.Update(); err != nil {
		return jsonError(c, http.StatusInternalServerError, "Failed to save token")
	}

	return jsonSuccess(c, LoginResponse{
		Token:  token,
		UserID: user.ID,
	})
}
