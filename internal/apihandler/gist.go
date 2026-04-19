package apihandler

import (
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/thomiceli/opengist/internal/db"
)

// --- Request/Response structs ---

type GistResponse struct {
	ID         uint   `json:"id"`
	Title      string `json:"title"`
	Filename   string `json:"filename"`
	Content    string `json:"content"`
	Visibility string `json:"visibility"`
	CreatedAt  int64  `json:"created_at"`
	UpdatedAt  int64  `json:"updated_at"`
}

type GistListResponse struct {
	Gists []*GistResponse `json:"gists"`
	Total int64            `json:"total"`
}

type CreateGistRequest struct {
	Title      string `json:"title"`
	Content    string `json:"content"`
	Filename   string `json:"filename"`
	Visibility string `json:"visibility"` // "public" or "private"
}

type UpdateGistRequest struct {
	Title      string `json:"title"`
	Content    string `json:"content"`
	Filename   string `json:"filename"`
	Visibility string `json:"visibility"`
}

// --- Helper functions ---

func jsonSuccess(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusOK, data)
}

func jsonError(c echo.Context, code int, msg string) error {
	return c.JSON(code, map[string]string{"error": msg})
}

func getCurrentUser(c echo.Context) *db.User {
	user, ok := c.Get("user").(*db.User)
	if !ok {
		return nil
	}
	return user
}

func parseBasicAuth(auth string) (username, password string, ok bool) {
	const prefix = "Basic "
	if len(auth) < len(prefix) || !strings.EqualFold(auth[:len(prefix)], prefix) {
		return "", "", false
	}
	decoded, err := decodeBase64(auth[len(prefix):])
	if err != nil {
		return "", "", false
	}
	colonIdx := strings.Index(decoded, ":")
	if colonIdx < 0 {
		return "", "", false
	}
	return decoded[:colonIdx], decoded[colonIdx+1:], true
}

func decodeBase64(s string) (string, error) {
	decoded, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}

// parseBearerToken extracts token from "Bearer <token>"
func parseBearerToken(auth string) (token string, ok bool) {
	const prefix = "Bearer "
	if len(auth) < len(prefix) || !strings.EqualFold(auth[:len(prefix)], prefix) {
		return "", false
	}
	return auth[len(prefix):], true
}

// authenticateUser tries to authenticate via Basic Auth or Bearer Token
func authenticateUser(c echo.Context) (*db.User, error) {
	auth := c.Request().Header.Get("Authorization")

	// Try Basic Auth
	if username, password, ok := parseBasicAuth(auth); ok {
		user, err := db.GetUserByUsername(username)
		if err != nil {
			return nil, err
		}
		if user.VerifyPassword(password) {
			return user, nil
		}
		return nil, echo.NewHTTPError(http.StatusUnauthorized, "invalid credentials")
	}

	// Try Bearer Token
	if token, ok := parseBearerToken(auth); ok {
		var user db.User
		err := db.DB.Where("api_token = ?", token).First(&user).Error
		if err != nil {
			return nil, echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
		}
		return &user, nil
	}

	return nil, echo.NewHTTPError(http.StatusUnauthorized, "missing authorization")
}

// RequireAPIAuth middleware
func RequireAPIAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		user, err := authenticateUser(c)
		if err != nil {
			return jsonError(c, http.StatusUnauthorized, "Unauthorized")
		}
		c.Set("user", user)
		return next(c)
	}
}

// --- Handlers ---

func ListGists(c echo.Context) error {
	user := getCurrentUser(c)
	if user == nil {
		return jsonError(c, http.StatusUnauthorized, "Unauthorized")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	sort := c.QueryParam("sort")
	if sort == "" {
		sort = "created"
	}
	order := c.QueryParam("order")
	if order == "" {
		order = "desc"
	}

	offset := (page - 1) * 10

	var gists []*db.Gist
	err := db.DB.
		Where("user_id = ?", user.ID).
		Order(sort + "_at " + order).
		Limit(11).
		Offset(offset).
		Find(&gists).Error
	if err != nil {
		return jsonError(c, http.StatusInternalServerError, "Failed to fetch gists")
	}

	var total int64
	db.DB.Model(&db.Gist{}).Where("user_id = ?", user.ID).Count(&total)

	responses := make([]*GistResponse, 0, len(gists))
	for _, g := range gists {
		responses = append(responses, &GistResponse{
			ID:         g.ID,
			Title:      g.Title,
			Filename:   g.Filename,
			Content:    g.Content,
			Visibility: g.Visibility.String(),
			CreatedAt:  g.CreatedAt,
			UpdatedAt:  g.UpdatedAt,
		})
	}

	return jsonSuccess(c, GistListResponse{
		Gists: responses,
		Total: total,
	})
}

func GetGist(c echo.Context) error {
	title := c.Param("title")
	user := getCurrentUser(c)

	gist, err := db.GetGistByTitle(title)
	if err != nil {
		return jsonError(c, http.StatusNotFound, "Gist not found")
	}

	// Private gists only visible to owner
	if gist.Visibility == db.PrivateVisibility {
		if user == nil || user.ID != gist.UserID {
			return jsonError(c, http.StatusNotFound, "Gist not found")
		}
	}

	return jsonSuccess(c, &GistResponse{
		ID:         gist.ID,
		Title:      gist.Title,
		Filename:   gist.Filename,
		Content:    gist.Content,
		Visibility: gist.Visibility.String(),
		CreatedAt:  gist.CreatedAt,
		UpdatedAt:  gist.UpdatedAt,
	})
}

func CreateGist(c echo.Context) error {
	user := getCurrentUser(c)
	if user == nil {
		return jsonError(c, http.StatusUnauthorized, "Unauthorized")
	}

	var req CreateGistRequest
	if err := c.Bind(&req); err != nil {
		return jsonError(c, http.StatusBadRequest, "Invalid request body")
	}

	if req.Title == "" {
		return jsonError(c, http.StatusBadRequest, "Title is required")
	}
	if req.Content == "" {
		return jsonError(c, http.StatusBadRequest, "Content is required")
	}
	if !db.IsValidTitle(req.Title) {
		return jsonError(c, http.StatusBadRequest, "Invalid title format")
	}

	exists, err := db.TitleExists(req.Title, 0)
	if err != nil {
		return jsonError(c, http.StatusInternalServerError, "Failed to check title")
	}
	if exists {
		return jsonError(c, http.StatusBadRequest, "Title already exists")
	}

	visibility := db.PublicVisibility
	if req.Visibility == "private" {
		visibility = db.PrivateVisibility
	}

	filename := req.Filename
	if filename == "" {
		filename = req.Title
	}

	gist := &db.Gist{
		Title:      req.Title,
		Filename:   filename,
		Content:    req.Content,
		Visibility: visibility,
		UserID:     user.ID,
	}

	if err := gist.Create(); err != nil {
		return jsonError(c, http.StatusInternalServerError, "Failed to create gist")
	}

	return c.JSON(http.StatusCreated, &GistResponse{
		ID:         gist.ID,
		Title:      gist.Title,
		Filename:   gist.Filename,
		Content:    gist.Content,
		Visibility: gist.Visibility.String(),
		CreatedAt:  gist.CreatedAt,
		UpdatedAt:  gist.UpdatedAt,
	})
}

func UpdateGist(c echo.Context) error {
	title := c.Param("title")
	user := getCurrentUser(c)
	if user == nil {
		return jsonError(c, http.StatusUnauthorized, "Unauthorized")
	}

	gist, err := db.GetGistByTitle(title)
	if err != nil {
		return jsonError(c, http.StatusNotFound, "Gist not found")
	}

	if gist.UserID != user.ID {
		return jsonError(c, http.StatusForbidden, "Not allowed to update this gist")
	}

	var req UpdateGistRequest
	if err := c.Bind(&req); err != nil {
		return jsonError(c, http.StatusBadRequest, "Invalid request body")
	}

	if req.Title != "" {
		if !db.IsValidTitle(req.Title) {
			return jsonError(c, http.StatusBadRequest, "Invalid title format")
		}
		exists, err := db.TitleExists(req.Title, gist.ID)
		if err != nil {
			return jsonError(c, http.StatusInternalServerError, "Failed to check title")
		}
		if exists {
			return jsonError(c, http.StatusBadRequest, "Title already exists")
		}
		gist.Title = req.Title
	}
	if req.Filename != "" {
		gist.Filename = req.Filename
	}
	if req.Content != "" {
		gist.Content = req.Content
	}
	if req.Visibility != "" {
		if req.Visibility == "private" {
			gist.Visibility = db.PrivateVisibility
		} else {
			gist.Visibility = db.PublicVisibility
		}
	}

	if err := gist.Update(); err != nil {
		return jsonError(c, http.StatusInternalServerError, "Failed to update gist")
	}

	return jsonSuccess(c, &GistResponse{
		ID:         gist.ID,
		Title:      gist.Title,
		Filename:   gist.Filename,
		Content:    gist.Content,
		Visibility: gist.Visibility.String(),
		CreatedAt:  gist.CreatedAt,
		UpdatedAt:  gist.UpdatedAt,
	})
}

func DeleteGist(c echo.Context) error {
	title := c.Param("title")
	user := getCurrentUser(c)
	if user == nil {
		return jsonError(c, http.StatusUnauthorized, "Unauthorized")
	}

	gist, err := db.GetGistByTitle(title)
	if err != nil {
		return jsonError(c, http.StatusNotFound, "Gist not found")
	}

	if gist.UserID != user.ID {
		return jsonError(c, http.StatusForbidden, "Not allowed to delete this gist")
	}

	if err := gist.Delete(); err != nil {
		return jsonError(c, http.StatusInternalServerError, "Failed to delete gist")
	}

	return c.NoContent(http.StatusNoContent)
}
