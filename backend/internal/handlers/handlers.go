package handlers

import (
	"database/sql"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/agrowater/backend/internal/auth"
	"github.com/agrowater/backend/internal/config"
	"github.com/agrowater/backend/internal/middleware"
	"github.com/agrowater/backend/internal/models"
	"github.com/agrowater/backend/pkg/email"
	"github.com/agrowater/backend/pkg/irrigation"
	"github.com/agrowater/backend/pkg/irrigation/export"
	"github.com/agrowater/backend/pkg/oauth"
	"github.com/agrowater/backend/pkg/storage"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	validRoles = map[string]bool{"owner": true, "admin": true, "engineer": true, "viewer": true, "client": true}
)

type Handlers struct {
	db      *sql.DB
	cfg     *config.Config
	mw      *middleware.Middleware
	email   *email.Client
	oauth   *oauth.Client
	storage *storage.Client
}

func Register(api, auth fiber.Router, db *sql.DB, cfg *config.Config, mw *middleware.Middleware) {
	e := email.NewClient(email.Config{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		Username: cfg.SMTPUser,
		Password: cfg.SMTPPass,
		From:     "Agrowater <noreply@agrowater.app>",
	})
	o := oauth.NewClient(oauth.Config{
		GoogleClientID:     cfg.OauthGoogle,
		GoogleClientSecret: cfg.OauthGoogleSecret,
		GitHubClientID:     cfg.OauthGithub,
		GitHubClientSecret: cfg.OauthGithubSecret,
		RedirectURL:        "",
	})
	s, _ := storage.NewClient(cfg)
	h := &Handlers{db: db, cfg: cfg, mw: mw, email: e, oauth: o, storage: s}

	api.Get("/health", h.Health)

	auth.Post("/register", h.Register)
	auth.Post("/login", h.Login)
	auth.Post("/refresh", mw.Authenticate, h.RefreshToken)
	auth.Get("/me", mw.Authenticate, h.Me)

	auth.Get("/google", h.OAuthGoogle)
	auth.Get("/github", h.OAuthGitHub)
	auth.Get("/callback/google", h.OAuthGoogleCallback)
	auth.Get("/callback/github", h.OAuthGitHubCallback)

	workspaces := api.Group("/workspaces", mw.Authenticate)
	workspaces.Get("/", h.ListWorkspaces)
	workspaces.Post("/", h.CreateWorkspace)
	workspaces.Get("/:id", h.GetWorkspace)
	workspaces.Patch("/:id", mw.RequireRole("owner", "admin"), h.UpdateWorkspace)
	workspaces.Delete("/:id", mw.RequireRole("owner"), h.DeleteWorkspace)
	workspaces.Post("/:id/members", mw.RequireRole("owner", "admin"), h.InviteMember)
	workspaces.Get("/:id/members", mw.RequireRole("owner", "admin", "engineer"), h.ListMembers)
	workspaces.Patch("/:id/members/:uid", mw.RequireRole("owner", "admin"), h.UpdateMember)
	workspaces.Delete("/:id/members/:uid", mw.RequireRole("owner", "admin"), h.RemoveMember)
	workspaces.Get("/:id/activity", mw.RequireRole("owner", "admin", "engineer", "viewer"), h.GetActivityLogs)

	projects := api.Group("/projects", mw.Authenticate)
	projects.Get("/", h.ListProjects)
	projects.Post("/", h.CreateProject)
	projects.Get("/:id", h.GetProject)
	projects.Patch("/:id", h.UpdateProject)
	projects.Delete("/:id", mw.RequireRole("owner", "admin"), h.DeleteProject)
	projects.Post("/:id/share", h.CreateShareLink)
	projects.Get("/:id/share", h.ListShareLinks)
	projects.Delete("/:id/share/:link_id", h.DeleteShareLink)

	projects.Post("/:id/upload", h.UploadFile)
	projects.Get("/:id/file-url", h.GetFileURL)

	projects.Post("/:id/parcels", h.CreateParcel)
	projects.Get("/:id/parcels", h.ListParcels)
	projects.Get("/:id/parcels/:pid", h.GetParcel)
	projects.Patch("/:id/parcels/:pid", h.UpdateParcel)
	projects.Delete("/:id/parcels/:pid", h.DeleteParcel)
	projects.Post("/:id/parcels/import-geojson", h.ImportGeoJSON)
	projects.Post("/:id/parcels/import-kml", h.ImportKML)
	projects.Get("/:id/parcels/:pid/export-geojson", h.ExportGeoJSON)
	projects.Get("/:id/parcels/:pid/compaction", h.GetCompactionRisk)
	projects.Get("/:id/parcels/:pid/row-layout", h.GetRowLayout)

	projects.Post("/:id/paths", h.CreateFieldPath)
	projects.Get("/:id/paths", h.ListFieldPaths)
	projects.Patch("/:id/paths/:path_id", h.UpdateFieldPath)
	projects.Delete("/:id/paths/:path_id", h.DeleteFieldPath)

	projects.Get("/:id/water-budget", h.GetWaterBudget)
	projects.Get("/:id/water-budget/daily", h.GetDailyWaterBalance)
	projects.Post("/:id/water-budget/weather", h.FetchWeather)

	projects.Get("/:id/design/:pid", h.GetIrrigationDesign)
	projects.Post("/:id/design/:pid", h.RunDesignEngine)
	projects.Get("/:id/design/:pid/export-pdf", h.ExportPDF)
	projects.Get("/:id/design/:pid/export-csv", h.ExportCSV)

	api.Get("/crops", h.ListCrops)
	api.Get("/crops/:id", h.GetCrop)
	api.Post("/crops", mw.Authenticate, h.CreateCrop)

	api.Get("/soils", h.ListSoils)
	api.Get("/soils/:id", h.GetSoil)

	api.Get("/equipment", h.ListEquipment)
	api.Post("/equipment", mw.Authenticate, h.CreateEquipment)
	api.Get("/equipment/:id", h.GetEquipment)
	api.Patch("/equipment/:id", mw.Authenticate, h.UpdateEquipment)
	api.Delete("/equipment/:id", mw.Authenticate, h.DeleteEquipment)

	api.Get("/irrigation-system-types", h.ListIrrigationSystemTypes)
}

func (h *Handlers) Health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok"})
}

func (h *Handlers) setAuthCookie(c *fiber.Ctx, token string) {
	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Value:    token,
		HTTPOnly: true,
		Secure:   h.cfg.Environment == "production",
		SameSite: "Lax",
		Path:     "/",
		MaxAge:   h.cfg.JWTExpiresH * 3600,
	})
}

func (h *Handlers) Register(c *fiber.Ctx) error {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Name     string `json:"name"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	if body.Email == "" || body.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "email and password required"})
	}
	if !emailRegex.MatchString(body.Email) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid email format"})
	}
	if len(body.Password) < 8 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "password must be at least 8 characters"})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to hash password"})
	}

	var userID string
	err = h.db.QueryRow(`
		INSERT INTO users (email, password_hash, name)
		VALUES ($1, $2, $3)
		RETURNING id
	`, body.Email, string(hash), body.Name).Scan(&userID)
	if err != nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "email already exists"})
	}

	token, err := auth.GenerateToken(userID, body.Email, "", "", h.cfg.JWTSecret, h.cfg.JWTExpiresH)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to generate token"})
	}

	h.setAuthCookie(c, token)
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"user":  models.User{ID: userID, Email: body.Email, Name: body.Name},
		"token": token,
	})
}

func (h *Handlers) logActivity(workspaceID, userID, action, entityType, entityID string, projectID, parcelID *string, details map[string]interface{}) {
	detailsJSON, _ := json.Marshal(details)
	var pid, plid interface{}
	if projectID != nil {
		pid = *projectID
	}
	if parcelID != nil {
		plid = *parcelID
	}
	_, err := h.db.Exec(`
		INSERT INTO activity_logs (workspace_id, user_id, action, entity_type, entity_id, project_id, parcel_id, details)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, workspaceID, userID, action, entityType, entityID, pid, plid, detailsJSON)
	if err != nil {
		log.Printf("activity log error: %v", err)
	}
}

func (h *Handlers) GetActivityLogs(c *fiber.Ctx) error {
	workspaceID := c.Params("id")
	limit := c.QueryInt("limit", 50)
	if limit > 200 {
		limit = 200
	}

	rows, err := h.db.Query(`
		SELECT al.id, al.action, al.entity_type, al.entity_id, al.details, al.created_at,
		       COALESCE(u.name, 'System')
		FROM activity_logs al
		LEFT JOIN users u ON u.id = al.user_id
		WHERE al.workspace_id = $1
		ORDER BY al.created_at DESC
		LIMIT $2
	`, workspaceID, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch activity logs"})
	}
	defer rows.Close()

	var logs []models.ActivityLogEntry
	for rows.Next() {
		var l models.ActivityLogEntry
		var details []byte
		if err := rows.Scan(&l.ID, &l.Action, &l.EntityType, &l.EntityID, &details, &l.CreatedAt, &l.UserName); err != nil {
			continue
		}
		l.Details = string(details)
		logs = append(logs, l)
	}
	return c.JSON(fiber.Map{"activity": logs})
}

func (h *Handlers) Login(c *fiber.Ctx) error {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	var user models.User
	var workspaceID, role *string
	err := h.db.QueryRow(`
		SELECT u.id, u.email, u.password_hash, u.name, u.avatar_url, u.locale,
		       wm.workspace_id, wm.role
		FROM users u
		LEFT JOIN workspace_members wm ON wm.user_id = u.id
		WHERE u.email = $1
		ORDER BY wm.accepted_at DESC NULLS LAST
		LIMIT 1
	`, body.Email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.AvatarURL, &user.Locale, &workspaceID, &role)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid credentials"})
	}

	wsID := ""
	if workspaceID != nil {
		wsID = *workspaceID
	}
	wsRole := ""
	if role != nil {
		wsRole = *role
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(body.Password)); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid credentials"})
	}

	token, err := auth.GenerateToken(user.ID, user.Email, wsID, wsRole, h.cfg.JWTSecret, h.cfg.JWTExpiresH)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to generate token"})
	}

	h.setAuthCookie(c, token)
	return c.JSON(fiber.Map{
		"user":         user,
		"token":        token,
		"workspace_id": wsID,
		"role":         wsRole,
	})
}

func (h *Handlers) RefreshToken(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	email := c.Locals("email").(string)
	workspaceID := c.Locals("workspace_id").(string)
	role := c.Locals("role").(string)

	token, err := auth.GenerateToken(userID, email, workspaceID, role, h.cfg.JWTSecret, h.cfg.JWTExpiresH)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to generate token"})
	}
	h.setAuthCookie(c, token)
	return c.JSON(fiber.Map{"token": token})
}

func (h *Handlers) Me(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	email := c.Locals("email").(string)
	workspaceID := c.Locals("workspace_id").(string)
	role := c.Locals("role").(string)

	return c.JSON(fiber.Map{
		"user":         models.User{ID: userID, Email: email},
		"workspace_id": workspaceID,
		"role":         role,
	})
}

func (h *Handlers) OAuthGoogle(c *fiber.Ctx) error {
	if h.oauth == nil || h.cfg.OauthGoogle == "" {
		return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{"error": "Google OAuth not configured"})
	}
	url, state := h.oauth.AuthURL(oauth.Google)
	return c.JSON(fiber.Map{"url": url, "state": state})
}

func (h *Handlers) OAuthGitHub(c *fiber.Ctx) error {
	if h.oauth == nil || h.cfg.OauthGithub == "" {
		return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{"error": "GitHub OAuth not configured"})
	}
	url, state := h.oauth.AuthURL(oauth.GitHub)
	return c.JSON(fiber.Map{"url": url, "state": state})
}

func (h *Handlers) OAuthGoogleCallback(c *fiber.Ctx) error {
	code := c.Query("code")
	state := c.Query("state")

	if !h.oauth.ValidateState(state) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid state"})
	}

	token, err := h.oauth.ExchangeCode(oauth.Google, code)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "failed to exchange code"})
	}

	userInfo, err := h.oauth.GetUserInfo(oauth.Google, token.AccessToken)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "failed to get user info"})
	}

	return h.handleOAuthUser(c, userInfo, "google")
}

func (h *Handlers) OAuthGitHubCallback(c *fiber.Ctx) error {
	code := c.Query("code")
	state := c.Query("state")

	if !h.oauth.ValidateState(state) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid state"})
	}

	token, err := h.oauth.ExchangeCode(oauth.GitHub, code)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "failed to exchange code"})
	}

	userInfo, err := h.oauth.GetUserInfo(oauth.GitHub, token.AccessToken)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "failed to get user info"})
	}

	return h.handleOAuthUser(c, userInfo, "github")
}

func (h *Handlers) handleOAuthUser(c *fiber.Ctx, userInfo *oauth.UserInfo, provider string) error {
	var existingUserID string
	var user models.User
	err := h.db.QueryRow(`
		SELECT id, email, password_hash, name, avatar_url, locale
		FROM users WHERE email = $1
	`, userInfo.Email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.AvatarURL, &user.Locale)
	if err == sql.ErrNoRows {
		userID := uuid.New().String()
		_, err = h.db.Exec(`
			INSERT INTO users (id, email, name, avatar_url, locale)
			VALUES ($1, $2, $3, $4, 'en')
		`, userID, userInfo.Email, userInfo.Name, "")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create user"})
		}
		existingUserID = userID
	} else if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	} else {
		existingUserID = user.ID
	}

	token, err := auth.GenerateToken(existingUserID, userInfo.Email, "", "", h.cfg.JWTSecret, h.cfg.JWTExpiresH)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to generate token"})
	}

	h.setAuthCookie(c, token)
	return c.JSON(fiber.Map{
		"user":  models.User{ID: existingUserID, Email: userInfo.Email, Name: userInfo.Name},
		"token": token,
	})
}

func (h *Handlers) ListWorkspaces(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)
	if limit > 200 {
		limit = 200
	}

	rows, err := h.db.Query(`
		SELECT w.id, w.name, w.slug, w.plan, w.settings, w.created_at, w.updated_at
		FROM workspaces w
		JOIN workspace_members wm ON wm.workspace_id = w.id
		WHERE wm.user_id = $1
		ORDER BY w.updated_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list workspaces"})
	}
	defer rows.Close()

	var workspaces []models.Workspace
	for rows.Next() {
		var w models.Workspace
		if err := rows.Scan(&w.ID, &w.Name, &w.Slug, &w.Plan, &w.Settings, &w.CreatedAt, &w.UpdatedAt); err != nil {
			continue
		}
		workspaces = append(workspaces, w)
	}
	return c.JSON(fiber.Map{"workspaces": workspaces, "limit": limit, "offset": offset})
}

func (h *Handlers) CreateWorkspace(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	var body struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	workspaceID := uuid.New().String()
	tx, err := h.db.Begin()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to begin transaction"})
	}

	_, err = tx.Exec(`
		INSERT INTO workspaces (id, name, slug)
		VALUES ($1, $2, $3)
	`, workspaceID, body.Name, body.Slug)
	if err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "workspace slug already exists"})
	}

	_, err = tx.Exec(`
		INSERT INTO workspace_members (workspace_id, user_id, role, accepted_at)
		VALUES ($1, $2, 'owner', NOW())
	`, workspaceID, userID)
	if err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to add member"})
	}

	if err := tx.Commit(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to commit transaction"})
	}

	token, _ := auth.GenerateToken(userID, "", workspaceID, "owner", h.cfg.JWTSecret, h.cfg.JWTExpiresH)
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"workspace": models.Workspace{ID: workspaceID, Name: body.Name, Slug: body.Slug},
		"token":     token,
	})
}

func (h *Handlers) GetWorkspace(c *fiber.Ctx) error {
	workspaceID := c.Params("id")
	var w models.Workspace
	err := h.db.QueryRow(`
		SELECT id, name, slug, plan, settings, created_at, updated_at
		FROM workspaces WHERE id = $1
	`, workspaceID).Scan(&w.ID, &w.Name, &w.Slug, &w.Plan, &w.Settings, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "workspace not found"})
	}
	return c.JSON(fiber.Map{"workspace": w})
}

func (h *Handlers) UpdateWorkspace(c *fiber.Ctx) error {
	workspaceID := c.Params("id")
	var body struct {
		Name *string `json:"name"`
		Plan *string `json:"plan"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	_, err := h.db.Exec(`
		UPDATE workspaces SET
			name = COALESCE($1, name),
			plan = COALESCE($2, plan),
			updated_at = NOW()
		WHERE id = $3
	`, body.Name, body.Plan, workspaceID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update workspace"})
	}
	return c.JSON(fiber.Map{"status": "updated"})
}

func (h *Handlers) DeleteWorkspace(c *fiber.Ctx) error {
	workspaceID := c.Params("id")
	_, err := h.db.Exec(`DELETE FROM workspaces WHERE id = $1`, workspaceID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete workspace"})
	}
	return c.JSON(fiber.Map{"status": "deleted"})
}

func (h *Handlers) InviteMember(c *fiber.Ctx) error {
	workspaceID := c.Params("id")
	var body struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	if !validRoles[body.Role] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid role"})
	}

	var userID string
	err := h.db.QueryRow(`SELECT id FROM users WHERE email = $1`, body.Email).Scan(&userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}

	inviterID := c.Locals("user_id").(string)

	var workspaceName, inviterName string
	_ = h.db.QueryRow(`SELECT name FROM workspaces WHERE id = $1`, workspaceID).Scan(&workspaceName)
	_ = h.db.QueryRow(`SELECT COALESCE(name, '') FROM users WHERE id = $1`, inviterID).Scan(&inviterName)

	_, err = h.db.Exec(`
		INSERT INTO workspace_members (workspace_id, user_id, role, invited_by)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (workspace_id, user_id) DO UPDATE SET role = $3
	`, workspaceID, userID, body.Role, inviterID)
	if err != nil {
		log.Printf("invite member error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to invite member"})
	}

	if h.email != nil {
		acceptURL := fmt.Sprintf("https://app.agrowater.app/workspace/%s/invite?email=%s", workspaceID, body.Email)
		inviteErr := h.email.SendWorkspaceInvite(body.Email, email.InviteData{
			WorkspaceName: workspaceName,
			InviterName:   inviterName,
			Role:          body.Role,
			AcceptURL:     acceptURL,
		})
		if inviteErr != nil {
			log.Printf("failed to send invite email: %v", inviteErr)
		}
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"status": "member invited"})
}

func (h *Handlers) ListMembers(c *fiber.Ctx) error {
	workspaceID := c.Params("id")
	rows, err := h.db.Query(`
		SELECT wm.id, wm.workspace_id, wm.user_id, wm.role, wm.invited_at, wm.accepted_at,
		       u.email, u.name, u.avatar_url
		FROM workspace_members wm
		JOIN users u ON u.id = wm.user_id
		WHERE wm.workspace_id = $1
	`, workspaceID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list members"})
	}
	defer rows.Close()

	var members []fiber.Map
	for rows.Next() {
		var m models.WorkspaceMember
		var u models.User
		if err := rows.Scan(&m.ID, &m.WorkspaceID, &m.UserID, &m.Role, &m.InvitedAt, &m.AcceptedAt, &u.Email, &u.Name, &u.AvatarURL); err != nil {
			continue
		}
		m.User = &u
		members = append(members, fiber.Map{
			"id": m.ID, "workspace_id": m.WorkspaceID, "user_id": m.UserID,
			"role": m.Role, "invited_at": m.InvitedAt, "accepted_at": m.AcceptedAt,
			"user": m.User,
		})
	}
	return c.JSON(fiber.Map{"members": members})
}

func (h *Handlers) UpdateMember(c *fiber.Ctx) error {
	workspaceID := c.Params("id")
	memberUID := c.Params("uid")
	var body struct {
		Role string `json:"role"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	_, err := h.db.Exec(`UPDATE workspace_members SET role = $1 WHERE workspace_id = $2 AND user_id = $3`, body.Role, workspaceID, memberUID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update member"})
	}
	return c.JSON(fiber.Map{"status": "updated"})
}

func (h *Handlers) RemoveMember(c *fiber.Ctx) error {
	workspaceID := c.Params("id")
	memberUID := c.Params("uid")
	_, err := h.db.Exec(`DELETE FROM workspace_members WHERE workspace_id = $1 AND user_id = $2`, workspaceID, memberUID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to remove member"})
	}
	return c.JSON(fiber.Map{"status": "removed"})
}

func (h *Handlers) ListProjects(c *fiber.Ctx) error {
	workspaceID := c.Query("workspace_id")
	userID := c.Locals("user_id").(string)
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)
	if limit > 200 {
		limit = 200
	}

	query := `
		SELECT p.id, p.workspace_id, p.name, p.description, p.location, p.bounds,
		       p.climate_zone, p.settings, p.created_by, p.created_at, p.updated_at
		FROM projects p
		LEFT JOIN project_members pm ON pm.project_id = p.id AND pm.user_id = $1
		WHERE p.workspace_id = $2 AND (p.created_by = $1 OR pm.user_id = $1)
		ORDER BY p.updated_at DESC
		LIMIT $3 OFFSET $4
	`
	rows, err := h.db.Query(query, userID, workspaceID, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list projects"})
	}
	defer rows.Close()

	var projects []models.Project
	for rows.Next() {
		var p models.Project
		if err := rows.Scan(&p.ID, &p.WorkspaceID, &p.Name, &p.Description, &p.Location, &p.Bounds,
			&p.ClimateZone, &p.Settings, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt); err != nil {
			continue
		}
		projects = append(projects, p)
	}
	return c.JSON(fiber.Map{"projects": projects, "limit": limit, "offset": offset})
}

func (h *Handlers) CreateProject(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	var body struct {
		WorkspaceID string `json:"workspace_id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		ClimateZone string `json:"climate_zone"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	projectID := uuid.New().String()
	_, err := h.db.Exec(`
		INSERT INTO projects (id, workspace_id, name, description, climate_zone, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, projectID, body.WorkspaceID, body.Name, body.Description, body.ClimateZone, userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create project"})
	}
	h.logActivity(body.WorkspaceID, userID, "create", "project", projectID, &projectID, nil, map[string]interface{}{"name": body.Name})
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"project": models.Project{ID: projectID, Name: body.Name}})
}

func (h *Handlers) GetProject(c *fiber.Ctx) error {
	projectID := c.Params("id")
	var p models.Project
	err := h.db.QueryRow(`
		SELECT id, workspace_id, name, description, location, bounds, climate_zone,
		       settings, created_by, created_at, updated_at
		FROM projects WHERE id = $1
	`, projectID).Scan(&p.ID, &p.WorkspaceID, &p.Name, &p.Description, &p.Location, &p.Bounds,
		&p.ClimateZone, &p.Settings, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "project not found"})
	}
	return c.JSON(fiber.Map{"project": p})
}

func (h *Handlers) UpdateProject(c *fiber.Ctx) error {
	projectID := c.Params("id")
	var body struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
		ClimateZone *string `json:"climate_zone"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	_, err := h.db.Exec(`
		UPDATE projects SET
			name = COALESCE($1, name),
			description = COALESCE($2, description),
			climate_zone = COALESCE($3, climate_zone),
			updated_at = NOW()
		WHERE id = $4
	`, body.Name, body.Description, body.ClimateZone, projectID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update project"})
	}
	return c.JSON(fiber.Map{"status": "updated"})
}

func (h *Handlers) DeleteProject(c *fiber.Ctx) error {
	projectID := c.Params("id")
	_, err := h.db.Exec(`DELETE FROM projects WHERE id = $1`, projectID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete project"})
	}
	return c.JSON(fiber.Map{"status": "deleted"})
}

func (h *Handlers) CreateShareLink(c *fiber.Ctx) error {
	projectID := c.Params("id")
	var body struct {
		Password  string `json:"password"`
		ExpiresAt *int64 `json:"expires_at"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	token := uuid.New().String()
	linkID := uuid.New().String()

	var passwordHash *string
	if body.Password != "" {
		hashed, _ := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
		h := string(hashed)
		passwordHash = &h
	}

	var expiresAt interface{}
	if body.ExpiresAt != nil && *body.ExpiresAt > 0 {
		expiresAt = time.Unix(*body.ExpiresAt, 0)
	} else {
		expiresAt = nil
	}

	userID := c.Locals("user_id").(string)
	_, err := h.db.Exec(`
		INSERT INTO project_share_links (id, project_id, token, password_hash, expires_at, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, linkID, projectID, token, passwordHash, expiresAt, userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create share link"})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"link": models.ProjectShareLink{ID: linkID, Token: token}})
}

func (h *Handlers) ListShareLinks(c *fiber.Ctx) error {
	projectID := c.Params("id")
	rows, err := h.db.Query(`
		SELECT id, project_id, token, expires_at, created_at
		FROM project_share_links WHERE project_id = $1
	`, projectID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list share links"})
	}
	defer rows.Close()

	var links []models.ProjectShareLink
	for rows.Next() {
		var l models.ProjectShareLink
		if err := rows.Scan(&l.ID, &l.ProjectID, &l.Token, &l.ExpiresAt, &l.CreatedAt); err != nil {
			continue
		}
		links = append(links, l)
	}
	return c.JSON(fiber.Map{"links": links})
}

func (h *Handlers) DeleteShareLink(c *fiber.Ctx) error {
	linkID := c.Params("link_id")
	_, err := h.db.Exec(`DELETE FROM project_share_links WHERE id = $1`, linkID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete share link"})
	}
	return c.JSON(fiber.Map{"status": "deleted"})
}

func (h *Handlers) ListParcels(c *fiber.Ctx) error {
	projectID := c.Params("id")
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)
	if limit > 200 {
		limit = 200
	}

	rows, err := h.db.Query(`
		SELECT id, project_id, name, geometry, area_sqm, perimeter_m,
		       elevation_m, slope_degrees, slope_aspect_degrees, soil_type_id,
		       created_at, updated_at
		FROM parcels WHERE project_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, projectID, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list parcels"})
	}
	defer rows.Close()

	var parcels []models.Parcel
	for rows.Next() {
		var p models.Parcel
		if err := rows.Scan(&p.ID, &p.ProjectID, &p.Name, &p.Geometry, &p.AreaSqM, &p.PerimeterM,
			&p.ElevationM, &p.SlopeDegrees, &p.SlopeAspectDegrees, &p.SoilTypeID, &p.CreatedAt, &p.UpdatedAt); err != nil {
			continue
		}
		parcels = append(parcels, p)
	}
	return c.JSON(fiber.Map{"parcels": parcels, "limit": limit, "offset": offset})
}

func (h *Handlers) CreateParcel(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	projectID := c.Params("id")
	var body struct {
		Name     string          `json:"name"`
		Geometry json.RawMessage `json:"geometry"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	parcelID := uuid.New().String()
	var areaSqM, perimeterM, slopeDegrees, slopeAspectDegrees float64

	err := h.db.QueryRow(`
		INSERT INTO parcels (id, project_id, name, geometry, area_sqm, perimeter_m,
			slope_degrees, slope_aspect_degrees)
		VALUES ($1, $2, $3, ST_GeomFromGeoJSON($4), $5, $6, $7, $8)
		RETURNING area_sqm, perimeter_m, slope_degrees, slope_aspect_degrees
	`, parcelID, projectID, body.Name, body.Geometry, areaSqM, perimeterM, slopeDegrees, slopeAspectDegrees).
		Scan(&areaSqM, &perimeterM, &slopeDegrees, &slopeAspectDegrees)
	if err != nil {
		log.Printf("create parcel error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create parcel"})
	}

	var workspaceID string
	if err := h.db.QueryRow(`SELECT workspace_id FROM projects WHERE id = $1`, projectID).Scan(&workspaceID); err != nil {
		workspaceID = ""
	}
	h.logActivity(workspaceID, userID, "create", "parcel", parcelID, &projectID, &parcelID, map[string]interface{}{"name": body.Name})

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"parcel": models.Parcel{
		ID: parcelID, ProjectID: projectID, Name: body.Name, Geometry: body.Geometry,
		AreaSqM: areaSqM, PerimeterM: perimeterM, SlopeDegrees: slopeDegrees,
		SlopeAspectDegrees: slopeAspectDegrees,
	}})
}

func (h *Handlers) GetParcel(c *fiber.Ctx) error {
	parcelID := c.Params("pid")
	var p models.Parcel
	err := h.db.QueryRow(`
		SELECT id, project_id, name, geometry, area_sqm, perimeter_m,
		       elevation_m, slope_degrees, slope_aspect_degrees, soil_type_id,
		       created_at, updated_at
		FROM parcels WHERE id = $1
	`, parcelID).Scan(&p.ID, &p.ProjectID, &p.Name, &p.Geometry, &p.AreaSqM, &p.PerimeterM,
		&p.ElevationM, &p.SlopeDegrees, &p.SlopeAspectDegrees, &p.SoilTypeID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "parcel not found"})
	}
	return c.JSON(fiber.Map{"parcel": p})
}

func (h *Handlers) UpdateParcel(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	parcelID := c.Params("pid")
	var body struct {
		Name       *string          `json:"name"`
		Geometry   *json.RawMessage `json:"geometry"`
		SoilTypeID *string          `json:"soil_type_id"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	_, err := h.db.Exec(`
		UPDATE parcels SET
			name = COALESCE($1, name),
			geometry = COALESCE(ST_GeomFromGeoJSON($2), geometry),
			soil_type_id = COALESCE($3, soil_type_id),
			updated_at = NOW()
		WHERE id = $4
	`, body.Name, body.Geometry, body.SoilTypeID, parcelID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update parcel"})
	}

	var projectID, workspaceID string
	if err := h.db.QueryRow(`SELECT project_id FROM parcels WHERE id = $1`, parcelID).Scan(&projectID); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "parcel not found"})
	}
	if err := h.db.QueryRow(`SELECT workspace_id FROM projects WHERE id = $1`, projectID).Scan(&workspaceID); err != nil {
		workspaceID = ""
	}
	details := map[string]interface{}{}
	if body.Name != nil {
		details["name"] = *body.Name
	}
	if body.SoilTypeID != nil {
		details["soil_type_id"] = *body.SoilTypeID
	}
	h.logActivity(workspaceID, userID, "update", "parcel", parcelID, &projectID, &parcelID, details)

	return c.JSON(fiber.Map{"status": "updated"})
}

func (h *Handlers) DeleteParcel(c *fiber.Ctx) error {
	parcelID := c.Params("pid")
	_, err := h.db.Exec(`DELETE FROM parcels WHERE id = $1`, parcelID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete parcel"})
	}
	return c.JSON(fiber.Map{"status": "deleted"})
}

func (h *Handlers) ImportGeoJSON(c *fiber.Ctx) error {
	projectID := c.Params("id")
	var body struct {
		GeoJSON   json.RawMessage `json:"geojson"`
		NameField string          `json:"name_field"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	var created []string
	var features []map[string]interface{}
	if err := json.Unmarshal(body.GeoJSON, &features); err == nil {
		for _, feat := range features {
			geom, _ := json.Marshal(feat["geometry"])
			name := ""
			if body.NameField != "" {
				if n, ok := feat["properties"].(map[string]interface{})[body.NameField]; ok {
					name = n.(string)
				}
			}
			parcelID := uuid.New().String()
			_, err := h.db.Exec(`
				INSERT INTO parcels (id, project_id, name, geometry)
				VALUES ($1, $2, $3, ST_GeomFromGeoJSON($4))
			`, parcelID, projectID, name, geom)
			if err == nil {
				created = append(created, parcelID)
			}
		}
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"created": len(created), "parcels": created})
}

func (h *Handlers) ImportKML(c *fiber.Ctx) error {
	projectID := c.Params("id")
	var body struct {
		KML       string `json:"kml"`
		NameField string `json:"name_field"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	var parser kmlRoot
	if err := xml.Unmarshal([]byte(body.KML), &parser); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid KML format"})
	}

	var placemarks []kmlPlacemark
	if parser.Document != nil {
		placemarks = parser.Document.Placemarks
	} else if parser.Placemark != nil {
		placemarks = []kmlPlacemark{*parser.Placemark}
	}

	var created []string
	for _, pm := range placemarks {
		name := pm.Name
		if name == "" && body.NameField != "" {
			name = body.NameField
		}
		if name == "" {
			name = "Imported from KML"
		}

		var coordStr string
		if pm.Polygon != nil && pm.Polygon.OuterBoundaryIs != nil {
			coordStr = pm.Polygon.OuterBoundaryIs.LinearRing.Coordinates
		} else if pm.LineString != nil {
			coordStr = pm.LineString.Coordinates
		}

		if coordStr == "" {
			continue
		}

		coords := parseKMLCoordinates(coordStr)
		if len(coords) < 3 {
			continue
		}

		geoJSON, err := kmlCoordsToGeoJSON(coords)
		if err != nil {
			continue
		}

		parcelID := uuid.New().String()
		_, err = h.db.Exec(`
			INSERT INTO parcels (id, project_id, name, geometry)
			VALUES ($1, $2, $3, ST_GeomFromGeoJSON($4))
		`, parcelID, projectID, name, string(geoJSON))
		if err == nil {
			created = append(created, parcelID)
		}
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"created": len(created), "parcels": created})
}

type kmlRoot struct {
	XMLName   xml.Name      `xml:"kml"`
	Document  *kmlDoc       `xml:"Document"`
	Placemark *kmlPlacemark `xml:"Placemark"`
}

type kmlDoc struct {
	Name       string         `xml:"name"`
	Placemarks []kmlPlacemark `xml:"Placemark"`
}

type kmlPlacemark struct {
	Name       string         `xml:"name"`
	Polygon    *kmlPolygon    `xml:"Polygon"`
	LineString *kmlLineString `xml:"LineString"`
}

type kmlPolygon struct {
	OuterBoundaryIs *kmlOuterBoundaryIs `xml:"outerBoundaryIs"`
}

type kmlOuterBoundaryIs struct {
	LinearRing *kmlLinearRing `xml:"LinearRing"`
}

type kmlLinearRing struct {
	Coordinates string `xml:"coordinates"`
}

type kmlLineString struct {
	Coordinates string `xml:"coordinates"`
}

func parseKMLCoordinates(coordStr string) [][]float64 {
	var coords [][]float64
	coordStr = strings.TrimSpace(coordStr)
	coordStr = strings.ReplaceAll(coordStr, "\n", " ")
	coordStr = strings.ReplaceAll(coordStr, "\t", " ")

	parts := strings.Fields(coordStr)
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		lonLatElev := strings.Split(part, ",")
		if len(lonLatElev) < 2 {
			continue
		}
		lon, err := strconv.ParseFloat(lonLatElev[0], 64)
		if err != nil {
			continue
		}
		lat, err := strconv.ParseFloat(lonLatElev[1], 64)
		if err != nil {
			continue
		}
		coords = append(coords, []float64{lon, lat})
	}
	return coords
}

func kmlCoordsToGeoJSON(coords [][]float64) ([]byte, error) {
	if len(coords) < 3 {
		return nil, errors.New("not enough coordinates")
	}

	closed := coords
	if coords[0][0] != coords[len(coords)-1][0] || coords[0][1] != coords[len(coords)-1][1] {
		closed = append(coords, coords[0])
	}

	type geoJSONPolygon struct {
		Type        string      `json:"type"`
		Coordinates [][]float64 `json:"coordinates"`
	}
	gj := geoJSONPolygon{
		Type:        "Polygon",
		Coordinates: closed,
	}
	return json.Marshal(gj)
}

func (h *Handlers) ExportGeoJSON(c *fiber.Ctx) error {
	parcelID := c.Params("pid")
	var geom, name string
	err := h.db.QueryRow(`SELECT ST_AsGeoJSON(geometry), name FROM parcels WHERE id = $1`, parcelID).
		Scan(&geom, &name)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "parcel not found"})
	}
	return c.JSON(fiber.Map{
		"type":       "Feature",
		"geometry":   json.RawMessage(geom),
		"properties": fiber.Map{"name": name},
	})
}

func (h *Handlers) GetCompactionRisk(c *fiber.Ctx) error {
	projectID := c.Params("id")
	parcelID := c.Params("pid")

	var soilTypeID *string
	var parcelGeom []byte
	err := h.db.QueryRow(`
		SELECT soil_type_id, ST_AsGeoJSON(geometry) FROM parcels WHERE id = $1 AND project_id = $2
	`, parcelID, projectID).Scan(&soilTypeID, &parcelGeom)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "parcel not found"})
	}

	var soil irrigation.SoilProfile
	if soilTypeID != nil {
		_ = h.db.QueryRow(`
			SELECT COALESCE(name,''), COALESCE(texture,''), COALESCE(bulk_density_g_cm3,0),
			       COALESCE(field_capacity_vol_pct,0), COALESCE(wilting_point_vol_pct,0),
			       COALESCE(available_water_mm_m,0), COALESCE(infiltration_rate_mm_h,0),
			       COALESCE(compaction_risk,''), COALESCE(hydraulic_conductivity_m_day,0)
			FROM soil_types WHERE id = $1
		`, *soilTypeID).Scan(&soil.Name, &soil.Texture, &soil.BulkDensityGCm3, &soil.FieldCapacityVolPct,
			&soil.WiltingPointVolPct, &soil.AvailableWaterMmM, &soil.InfiltrationRateMmH,
			&soil.CompactionRisk, &soil.HydraulicConductivityMDay)
	}

	rows, err := h.db.Query(`
		SELECT ep.name, ep.equipment_type, ep.width_m, ep.min_turn_radius_m,
		       ep.wheel_track_m, ep.ground_pressure_kpa, ep.attachment_width_m,
		       COALESCE(fp.usage_count, 0) as usage_count
		FROM project_equipment pe
		JOIN equipment_profiles ep ON pe.equipment_profile_id = ep.id
		LEFT JOIN field_paths fp ON fp.equipment_profile_id = ep.id AND fp.parcel_id = $1
		WHERE pe.project_id = $2 AND (pe.parcel_id IS NULL OR pe.parcel_id = $1)
	`, parcelID, projectID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch equipment"})
	}
	defer rows.Close()

	var equipment []irrigation.EquipmentProfile
	var usageCounts []int
	for rows.Next() {
		var eq models.EquipmentProfile
		var usageCount int
		if err := rows.Scan(&eq.Name, &eq.EquipmentType, &eq.WidthM, &eq.MinTurnRadiusM,
			&eq.WheelTrackM, &eq.GroundPressureKpa, &eq.AttachmentWidthM, &usageCount); err != nil {
			continue
		}
		equipment = append(equipment, irrigation.EquipmentProfile{
			Name:              eq.Name,
			Type:              eq.EquipmentType,
			WidthM:            eq.WidthM,
			MinTurnRadiusM:    eq.MinTurnRadiusM,
			WheelTrackM:       eq.WheelTrackM,
			GroundPressureKpa: eq.GroundPressureKpa,
			AttachmentWidthM:  eq.AttachmentWidthM,
		})
		usageCounts = append(usageCounts, usageCount)
	}

	if len(equipment) == 0 {
		return c.JSON(fiber.Map{
			"soil":       soil,
			"risks":      []irrigation.CompactionRisk{},
			"parcel_geo": json.RawMessage(parcelGeom),
		})
	}

	totalUsage := 0
	for _, u := range usageCounts {
		totalUsage += u
	}
	if totalUsage == 0 {
		totalUsage = 1
	}

	risks := irrigation.AssessCompactionRisk(soil, equipment, totalUsage)

	return c.JSON(fiber.Map{
		"soil":       soil,
		"risks":      risks,
		"parcel_geo": json.RawMessage(parcelGeom),
	})
}

func (h *Handlers) GetRowLayout(c *fiber.Ctx) error {
	projectID := c.Params("id")
	parcelID := c.Params("pid")

	var parcel struct {
		AreaSqM            float64
		PerimeterM         float64
		SlopeDegrees       float64
		SlopeAspectDegrees float64
		SoilTypeID         *string
	}
	err := h.db.QueryRow(`
		SELECT COALESCE(area_sqm, 0), COALESCE(perimeter_m, 0), COALESCE(slope_degrees, 0),
		       COALESCE(slope_aspect_degrees, 0), soil_type_id
		FROM parcels WHERE id = $1 AND project_id = $2
	`, parcelID, projectID).Scan(&parcel.AreaSqM, &parcel.PerimeterM, &parcel.SlopeDegrees,
		&parcel.SlopeAspectDegrees, &parcel.SoilTypeID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "parcel not found"})
	}

	var soil irrigation.SoilProfile
	if parcel.SoilTypeID != nil {
		_ = h.db.QueryRow(`
			SELECT COALESCE(name,''), COALESCE(texture,''), COALESCE(bulk_density_g_cm3,0),
			       COALESCE(field_capacity_vol_pct,0), COALESCE(wilting_point_vol_pct,0),
			       COALESCE(available_water_mm_m,0), COALESCE(infiltration_rate_mm_h,0),
			       COALESCE(compaction_risk,''), COALESCE(hydraulic_conductivity_m_day,0)
			FROM soil_types WHERE id = $1
		`, *parcel.SoilTypeID).Scan(&soil.Name, &soil.Texture, &soil.BulkDensityGCm3, &soil.FieldCapacityVolPct,
			&soil.WiltingPointVolPct, &soil.AvailableWaterMmM, &soil.InfiltrationRateMmH,
			&soil.CompactionRisk, &soil.HydraulicConductivityMDay)
	}

	var cropID *string
	var kcValuesJSON []byte
	_ = h.db.QueryRow(`SELECT crop_id FROM crop_assignments WHERE parcel_id = $1`, parcelID).Scan(&cropID)
	var crop irrigation.CropProfile
	if cropID != nil && *cropID != "" {
		_ = h.db.QueryRow(`
			SELECT COALESCE(name,''), COALESCE(category,''), COALESCE(root_depth_cm,0),
			       COALESCE(effective_root_depth_cm,0), kc_values, COALESCE(peak_et_mm_day,0),
			       COALESCE(water_requirement_mm_season,0), COALESCE(allowable_deficit,0),
			       COALESCE(row_spacing_min_m,0), COALESCE(row_spacing_max_m,0),
			       COALESCE(plant_spacing_min_m,0), COALESCE(plant_spacing_max_m,0),
			       COALESCE(tolerates_drought,false), COALESCE(frost_tolerance_c,0)
			FROM crops WHERE id = $1
		`, *cropID).Scan(&crop.Name, &crop.Category, &crop.RootDepthCm, &crop.EffectiveRootDepthCm,
			&kcValuesJSON, &crop.PeakETMmDay, &crop.WaterRequirementMmSeason, &crop.AllowableDeficit,
			&crop.RowSpacingMinM, &crop.RowSpacingMaxM, &crop.PlantSpacingMinM, &crop.PlantSpacingMaxM,
			&crop.ToleratesDrought, &crop.FrostToleranceC)
		if len(kcValuesJSON) > 0 {
			json.Unmarshal(kcValuesJSON, &crop.KcValues)
		}
	}

	rows, _ := h.db.Query(`
		SELECT ep.name, ep.equipment_type, ep.width_m, ep.min_turn_radius_m,
		       ep.wheel_track_m, ep.ground_pressure_kpa, ep.attachment_width_m
		FROM project_equipment pe
		JOIN equipment_profiles ep ON pe.equipment_profile_id = ep.id
		WHERE pe.project_id = $1 AND (pe.parcel_id IS NULL OR pe.parcel_id = $2)
	`, projectID, parcelID)

	var equipment []irrigation.EquipmentProfile
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var eq models.EquipmentProfile
			if err := rows.Scan(&eq.Name, &eq.EquipmentType, &eq.WidthM, &eq.MinTurnRadiusM,
				&eq.WheelTrackM, &eq.GroundPressureKpa, &eq.AttachmentWidthM); err != nil {
				continue
			}
			equipment = append(equipment, irrigation.EquipmentProfile{
				Name:              eq.Name,
				Type:              eq.EquipmentType,
				WidthM:            eq.WidthM,
				MinTurnRadiusM:    eq.MinTurnRadiusM,
				WheelTrackM:       eq.WheelTrackM,
				GroundPressureKpa: eq.GroundPressureKpa,
				AttachmentWidthM:  eq.AttachmentWidthM,
			})
		}
	}

	if len(equipment) == 0 {
		equipment = []irrigation.EquipmentProfile{}
	}

	layoutInput := irrigation.LayoutInput{
		ParcelAreaSqM:      parcel.AreaSqM,
		ParcelPerimeterM:   parcel.PerimeterM,
		SlopeDegrees:       parcel.SlopeDegrees,
		SlopeAspectDegrees: parcel.SlopeAspectDegrees,
		SoilTypeID:         "",
		Crop:               crop,
		Equipment:          equipment,
	}

	layoutOutput := irrigation.ComputeRowLayout(layoutInput)

	return c.JSON(fiber.Map{
		"row_direction_degrees":  layoutOutput.RowDirectionDegrees,
		"row_spacing_m":          layoutOutput.RowSpacingM,
		"plant_spacing_m":        layoutOutput.PlantSpacingM,
		"headland_width_m":       layoutOutput.HeadlandWidthM,
		"total_rows":             layoutOutput.TotalRows,
		"row_length_m":           layoutOutput.RowLengthM,
		"total_row_length_m":     layoutOutput.TotalRowLengthM,
		"headland_area_sqm":      layoutOutput.HeadlandAreaSqM,
		"net_plantable_area_sqm": layoutOutput.NetPlantableAreaSqM,
		"plants_total":           layoutOutput.PlantsTotal,
		"warnings":               layoutOutput.Warnings,
	})
}

func (h *Handlers) CreateFieldPath(c *fiber.Ctx) error {
	projectID := c.Params("id")
	var body struct {
		ParcelID string          `json:"parcel_id"`
		PathType string          `json:"path_type"`
		Geometry json.RawMessage `json:"geometry"`
		WidthM   float64         `json:"width_m"`
		Purpose  string          `json:"purpose"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	pathID := uuid.New().String()
	_, err := h.db.Exec(`
		INSERT INTO field_paths (id, project_id, parcel_id, path_type, geometry, width_m, purpose)
		VALUES ($1, $2, NULLIF($3, ''), $4, ST_GeomFromGeoJSON($5), $6, $7)
	`, pathID, projectID, body.ParcelID, body.PathType, body.Geometry, body.WidthM, body.Purpose)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create field path"})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"path": models.FieldPath{ID: pathID}})
}

func (h *Handlers) ListFieldPaths(c *fiber.Ctx) error {
	projectID := c.Params("id")
	rows, err := h.db.Query(`
		SELECT id, project_id, parcel_id, path_type, ST_AsGeoJSON(geometry), width_m, purpose, usage_count
		FROM field_paths WHERE project_id = $1
	`, projectID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list field paths"})
	}
	defer rows.Close()

	var paths []models.FieldPath
	for rows.Next() {
		var p models.FieldPath
		if err := rows.Scan(&p.ID, &p.ProjectID, &p.ParcelID, &p.PathType, &p.Geometry, &p.WidthM, &p.Purpose, &p.UsageCount); err != nil {
			continue
		}
		paths = append(paths, p)
	}
	return c.JSON(fiber.Map{"paths": paths})
}

func (h *Handlers) UpdateFieldPath(c *fiber.Ctx) error {
	pathID := c.Params("path_id")
	var body struct {
		PathType *string  `json:"path_type"`
		WidthM   *float64 `json:"width_m"`
		Purpose  *string  `json:"purpose"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	_, err := h.db.Exec(`
		UPDATE field_paths SET
			path_type = COALESCE($1, path_type),
			width_m = COALESCE($2, width_m),
			purpose = COALESCE($3, purpose)
		WHERE id = $4
	`, body.PathType, body.WidthM, body.Purpose, pathID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update field path"})
	}
	return c.JSON(fiber.Map{"status": "updated"})
}

func (h *Handlers) DeleteFieldPath(c *fiber.Ctx) error {
	pathID := c.Params("path_id")
	_, err := h.db.Exec(`DELETE FROM field_paths WHERE id = $1`, pathID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete field path"})
	}
	return c.JSON(fiber.Map{"status": "deleted"})
}

func (h *Handlers) ListCrops(c *fiber.Ctx) error {
	rows, err := h.db.Query(`
		SELECT id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm,
		       kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit,
		       row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m,
		       tolerates_drought, frost_tolerance_c, tags
		FROM crops ORDER BY name
	`)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list crops"})
	}
	defer rows.Close()

	var crops []models.Crop
	for rows.Next() {
		var cr models.Crop
		if err := rows.Scan(&cr.ID, &cr.Name, &cr.NameZh, &cr.NameEs, &cr.Category,
			&cr.RootDepthCm, &cr.EffectiveRootDepthCm, &cr.KcValues, &cr.PeakETMmDay,
			&cr.WaterRequirementMmSeason, &cr.AllowableDeficit, &cr.RowSpacingMinM,
			&cr.RowSpacingMaxM, &cr.PlantSpacingMinM, &cr.PlantSpacingMaxM,
			&cr.ToleratesDrought, &cr.FrostToleranceC, &cr.Tags); err != nil {
			continue
		}
		crops = append(crops, cr)
	}
	return c.JSON(fiber.Map{"crops": crops})
}

func (h *Handlers) GetCrop(c *fiber.Ctx) error {
	cropID := c.Params("id")
	var cr models.Crop
	err := h.db.QueryRow(`
		SELECT id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm,
		       kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit,
		       row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m,
		       tolerates_drought, frost_tolerance_c, tags
		FROM crops WHERE id = $1
	`, cropID).Scan(&cr.ID, &cr.Name, &cr.NameZh, &cr.NameEs, &cr.Category,
		&cr.RootDepthCm, &cr.EffectiveRootDepthCm, &cr.KcValues, &cr.PeakETMmDay,
		&cr.WaterRequirementMmSeason, &cr.AllowableDeficit, &cr.RowSpacingMinM,
		&cr.RowSpacingMaxM, &cr.PlantSpacingMinM, &cr.PlantSpacingMaxM,
		&cr.ToleratesDrought, &cr.FrostToleranceC, &cr.Tags)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "crop not found"})
	}
	return c.JSON(fiber.Map{"crop": cr})
}

func (h *Handlers) CreateCrop(c *fiber.Ctx) error {
	var body models.Crop
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	cropID := uuid.New().String()
	_, err := h.db.Exec(`
		INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm,
			kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit,
			row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m,
			tolerates_drought, frost_tolerance_c, tags)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
	`, cropID, body.Name, body.NameZh, body.NameEs, body.Category, body.RootDepthCm,
		body.EffectiveRootDepthCm, body.KcValues, body.PeakETMmDay, body.WaterRequirementMmSeason,
		body.AllowableDeficit, body.RowSpacingMinM, body.RowSpacingMaxM, body.PlantSpacingMinM,
		body.PlantSpacingMaxM, body.ToleratesDrought, body.FrostToleranceC, body.Tags)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create crop"})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"crop": models.Crop{ID: cropID, Name: body.Name}})
}

func (h *Handlers) ListSoils(c *fiber.Ctx) error {
	rows, err := h.db.Query(`
		SELECT id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct,
		       wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h,
		       compaction_risk, hydraulic_conductivity_m_day
		FROM soil_types ORDER BY name
	`)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list soils"})
	}
	defer rows.Close()

	var soils []models.SoilType
	for rows.Next() {
		var s models.SoilType
		if err := rows.Scan(&s.ID, &s.Name, &s.NameZh, &s.NameEs, &s.Texture,
			&s.BulkDensityGCm3, &s.FieldCapacityVolPct, &s.WiltingPointVolPct,
			&s.AvailableWaterMmM, &s.InfiltrationRateMmH, &s.CompactionRisk,
			&s.HydraulicConductivity); err != nil {
			continue
		}
		soils = append(soils, s)
	}
	return c.JSON(fiber.Map{"soils": soils})
}

func (h *Handlers) GetSoil(c *fiber.Ctx) error {
	soilID := c.Params("id")
	var s models.SoilType
	err := h.db.QueryRow(`
		SELECT id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct,
		       wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h,
		       compaction_risk, hydraulic_conductivity_m_day
		FROM soil_types WHERE id = $1
	`, soilID).Scan(&s.ID, &s.Name, &s.NameZh, &s.NameEs, &s.Texture,
		&s.BulkDensityGCm3, &s.FieldCapacityVolPct, &s.WiltingPointVolPct,
		&s.AvailableWaterMmM, &s.InfiltrationRateMmH, &s.CompactionRisk,
		&s.HydraulicConductivity)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "soil not found"})
	}
	return c.JSON(fiber.Map{"soil": s})
}

func (h *Handlers) ListEquipment(c *fiber.Ctx) error {
	rows, err := h.db.Query(`
		SELECT id, workspace_id, name, equipment_type, width_m, length_m, height_m,
		       min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom
		FROM equipment_profiles WHERE workspace_id IS NULL
	`)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list equipment"})
	}
	defer rows.Close()

	var equipment []models.EquipmentProfile
	for rows.Next() {
		var e models.EquipmentProfile
		if err := rows.Scan(&e.ID, &e.WorkspaceID, &e.Name, &e.EquipmentType,
			&e.WidthM, &e.LengthM, &e.HeightM, &e.MinTurnRadiusM, &e.WheelTrackM,
			&e.GroundPressureKpa, &e.AttachmentWidthM, &e.IsCustom); err != nil {
			continue
		}
		equipment = append(equipment, e)
	}
	return c.JSON(fiber.Map{"equipment": equipment})
}

func (h *Handlers) CreateEquipment(c *fiber.Ctx) error {
	_ = c.Locals("user_id").(string)
	workspaceID := c.Query("workspace_id")

	var body models.EquipmentProfile
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	profileID := uuid.New().String()
	_, err := h.db.Exec(`
		INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m,
			height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
		VALUES ($1, NULLIF($2, ''), $3, $4, $5, $6, $7, $8, $9, $10, $11, true)
	`, profileID, workspaceID, body.Name, body.EquipmentType, body.WidthM, body.LengthM,
		body.HeightM, body.MinTurnRadiusM, body.WheelTrackM, body.GroundPressureKpa,
		body.AttachmentWidthM)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create equipment"})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"equipment": models.EquipmentProfile{ID: profileID, Name: body.Name}})
}

func (h *Handlers) GetEquipment(c *fiber.Ctx) error {
	profileID := c.Params("id")
	var e models.EquipmentProfile
	err := h.db.QueryRow(`
		SELECT id, workspace_id, name, equipment_type, width_m, length_m, height_m,
		       min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom
		FROM equipment_profiles WHERE id = $1
	`, profileID).Scan(&e.ID, &e.WorkspaceID, &e.Name, &e.EquipmentType,
		&e.WidthM, &e.LengthM, &e.HeightM, &e.MinTurnRadiusM, &e.WheelTrackM,
		&e.GroundPressureKpa, &e.AttachmentWidthM, &e.IsCustom)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "equipment not found"})
	}
	return c.JSON(fiber.Map{"equipment": e})
}

func (h *Handlers) UpdateEquipment(c *fiber.Ctx) error {
	profileID := c.Params("id")
	var body struct {
		Name   *string  `json:"name"`
		WidthM *float64 `json:"width_m"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	_, err := h.db.Exec(`
		UPDATE equipment_profiles SET
			name = COALESCE($1, name),
			width_m = COALESCE($2, width_m)
		WHERE id = $3
	`, body.Name, body.WidthM, profileID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update equipment"})
	}
	return c.JSON(fiber.Map{"status": "updated"})
}

func (h *Handlers) DeleteEquipment(c *fiber.Ctx) error {
	profileID := c.Params("id")
	_, err := h.db.Exec(`DELETE FROM equipment_profiles WHERE id = $1 AND is_custom = true`, profileID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete equipment"})
	}
	return c.JSON(fiber.Map{"status": "deleted"})
}

func (h *Handlers) ListIrrigationSystemTypes(c *fiber.Ctx) error {
	rows, err := h.db.Query(`SELECT id, name, description FROM irrigation_system_types`)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list system types"})
	}
	defer rows.Close()

	var types []models.IrrigationSystemType
	for rows.Next() {
		var t models.IrrigationSystemType
		if err := rows.Scan(&t.ID, &t.Name, &t.Description); err != nil {
			continue
		}
		types = append(types, t)
	}
	return c.JSON(fiber.Map{"types": types})
}

func (h *Handlers) GetWaterBudget(c *fiber.Ctx) error {
	projectID := c.Params("id")
	var budget json.RawMessage
	err := h.db.QueryRow(`SELECT settings FROM projects WHERE id = $1`, projectID).Scan(&budget)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "project not found"})
	}
	return c.JSON(fiber.Map{"budget": budget})
}

func (h *Handlers) GetDailyWaterBalance(c *fiber.Ctx) error {
	projectID := c.Params("id")
	var centroid string
	var settingsJSON json.RawMessage
	_ = h.db.QueryRow(`SELECT COALESCE(ST_AsGeoJSON(ST_Centroid(bounds)), '{}'), COALESCE(settings, '{}') FROM projects WHERE id = $1`, projectID).Scan(&centroid, &settingsJSON)

	var settings struct {
		Lat float64 `json:"latitude"`
		Lng float64 `json:"longitude"`
	}
	json.Unmarshal(settingsJSON, &settings)

	var gj map[string]interface{}
	if json.Unmarshal([]byte(centroid), &gj) == nil {
		if coords, ok := gj["coordinates"].([]interface{}); ok && len(coords) >= 2 {
			settings.Lng, _ = coords[0].(float64)
			settings.Lat, _ = coords[1].(float64)
		}
	}

	if settings.Lat == 0 && settings.Lng == 0 {
		settings.Lat = 49.28
		settings.Lng = -119.5
	}

	budget, err := irrigation.GetWaterBudgetDemo(settings.Lat, settings.Lng)
	if err != nil {
		return c.JSON(fiber.Map{"daily": []interface{}{}})
	}
	_ = projectID
	return c.JSON(fiber.Map{"daily": budget})
}

func (h *Handlers) FetchWeather(c *fiber.Ctx) error {
	projectID := c.Params("id")
	var centroid string
	var settingsJSON json.RawMessage
	_ = h.db.QueryRow(`SELECT COALESCE(ST_AsGeoJSON(ST_Centroid(bounds)), '{}'), COALESCE(settings, '{}') FROM projects WHERE id = $1`, projectID).Scan(&centroid, &settingsJSON)

	var settings struct {
		Lat float64 `json:"latitude"`
		Lng float64 `json:"longitude"`
	}
	json.Unmarshal(settingsJSON, &settings)

	var gj map[string]interface{}
	if json.Unmarshal([]byte(centroid), &gj) == nil {
		if coords, ok := gj["coordinates"].([]interface{}); ok && len(coords) >= 2 {
			settings.Lng, _ = coords[0].(float64)
			settings.Lat, _ = coords[1].(float64)
		}
	}

	start := c.Query("start_date", "2024-01-01")
	end := c.Query("end_date", "2024-12-31")

	if settings.Lat == 0 && settings.Lng == 0 {
		settings.Lat = 49.28
		settings.Lng = -119.5
	}

	client := irrigation.NewOpenMeteoClient()
	weather, err := client.FetchWeather(settings.Lat, settings.Lng, start, end)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"latitude":  weather.Latitude,
		"longitude": weather.Longitude,
		"daily":     weather.Daily,
		"climate":   irrigation.ComputeClimateData(weather),
	})
}

func (h *Handlers) GetIrrigationDesign(c *fiber.Ctx) error {
	parcelID := c.Params("pid")
	var design json.RawMessage
	err := h.db.QueryRow(`
		SELECT design_parameters FROM irrigation_systems WHERE parcel_id = $1
	`, parcelID).Scan(&design)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "design not found"})
	}
	return c.JSON(fiber.Map{"design": design})
}

func (h *Handlers) RunDesignEngine(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	projectID := c.Params("id")
	parcelID := c.Params("pid")

	var parcel struct {
		AreaSqM      float64
		SlopeDegrees float64
		SoilTypeID   *string
	}
	err := h.db.QueryRow(`
		SELECT COALESCE(area_sqm, 0), COALESCE(slope_degrees, 0), soil_type_id
		FROM parcels WHERE id = $1 AND project_id = $2
	`, parcelID, projectID).Scan(&parcel.AreaSqM, &parcel.SlopeDegrees, &parcel.SoilTypeID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "parcel not found"})
	}

	var soil irrigation.SoilProfile
	if parcel.SoilTypeID != nil {
		_ = h.db.QueryRow(`
			SELECT COALESCE(name,''), COALESCE(texture,''), COALESCE(bulk_density_g_cm3,0),
			       COALESCE(field_capacity_vol_pct,0), COALESCE(wilting_point_vol_pct,0),
			       COALESCE(available_water_mm_m,0), COALESCE(infiltration_rate_mm_h,0),
			       COALESCE(compaction_risk,''), COALESCE(hydraulic_conductivity_m_day,0)
			FROM soil_types WHERE id = $1
		`, *parcel.SoilTypeID).Scan(&soil.Name, &soil.Texture, &soil.BulkDensityGCm3, &soil.FieldCapacityVolPct,
			&soil.WiltingPointVolPct, &soil.AvailableWaterMmM, &soil.InfiltrationRateMmH,
			&soil.CompactionRisk, &soil.HydraulicConductivityMDay)
	}

	var crop irrigation.CropProfile
	var cropID *string
	err = h.db.QueryRow(`
		SELECT crop_id FROM crop_assignments WHERE parcel_id = $1
	`, parcelID).Scan(&cropID)
	if cropID != nil && *cropID != "" {
		var kcValuesJSON []byte
		err = h.db.QueryRow(`
			SELECT COALESCE(name,''), COALESCE(category,''), COALESCE(root_depth_cm,0),
			       COALESCE(effective_root_depth_cm,0), kc_values, COALESCE(peak_et_mm_day,0),
			       COALESCE(water_requirement_mm_season,0), COALESCE(allowable_deficit,0),
			       COALESCE(row_spacing_min_m,0), COALESCE(row_spacing_max_m,0),
			       COALESCE(plant_spacing_min_m,0), COALESCE(plant_spacing_max_m,0),
			       COALESCE(tolerates_drought,false), COALESCE(frost_tolerance_c,0)
			FROM crops WHERE id = $1
		`, *cropID).Scan(&crop.Name, &crop.Category, &crop.RootDepthCm, &crop.EffectiveRootDepthCm,
			&kcValuesJSON, &crop.PeakETMmDay, &crop.WaterRequirementMmSeason, &crop.AllowableDeficit,
			&crop.RowSpacingMinM, &crop.RowSpacingMaxM, &crop.PlantSpacingMinM, &crop.PlantSpacingMaxM,
			&crop.ToleratesDrought, &crop.FrostToleranceC)
		if err == nil && len(kcValuesJSON) > 0 {
			json.Unmarshal(kcValuesJSON, &crop.KcValues)
		}
	}

	var params irrigation.DesignParams
	if err := c.BodyParser(&params); err != nil || params.EmitterFlowLH == 0 {
		params = irrigation.DefaultParams
	}

	design := irrigation.NewDesign(parcel.AreaSqM, crop, soil, irrigation.ClimateZone{})
	result, err := design.Run(params)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	designParamsJSON, _ := json.Marshal(result)
	sysType := c.Query("system_type", "drip")

	var sysID string
	_ = h.db.QueryRow(`SELECT id FROM irrigation_system_types WHERE name = $1`, sysType).Scan(&sysID)
	if sysID == "" {
		_ = h.db.QueryRow(`SELECT id FROM irrigation_system_types LIMIT 1`).Scan(&sysID)
	}

	_, err = h.db.Exec(`
		INSERT INTO irrigation_systems (parcel_id, system_type_id, design_parameters, design_flow_rate_l_h, design_pressure_kpa)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (parcel_id) DO UPDATE SET
			design_parameters = $3,
			design_flow_rate_l_h = $4,
			design_pressure_kpa = $5,
			updated_at = NOW()
	`, parcelID, sysID, designParamsJSON, result.DesignFlowRateLH, result.TotalDynamicHeadM*9.81/100)
	if err != nil {
		log.Printf("failed to save design: %v", err)
	}

	var workspaceID string
	if err := h.db.QueryRow(`SELECT workspace_id FROM projects WHERE id = $1`, projectID).Scan(&workspaceID); err != nil {
		workspaceID = ""
	}
	h.logActivity(workspaceID, userID, "run_design", "irrigation_system", parcelID, &projectID, &parcelID, map[string]interface{}{
		"system_type":   sysType,
		"flow_rate_l_h": result.DesignFlowRateLH,
		"pressure_kpa":  result.TotalDynamicHeadM * 9.81 / 100,
	})

	return c.JSON(fiber.Map{"design": result})
}

func (h *Handlers) ExportPDF(c *fiber.Ctx) error {
	parcelID := c.Params("pid")
	_ = c.Params("id")

	var designJSON json.RawMessage
	err := h.db.QueryRow(`
		SELECT design_parameters FROM irrigation_systems WHERE parcel_id = $1
	`, parcelID).Scan(&designJSON)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "no design found for this parcel"})
	}

	var design irrigation.IrrigationSystemDesign
	if err := json.Unmarshal(designJSON, &design); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to parse design"})
	}

	html := export.GeneratePDFHTML(&design, nil)

	c.Set("Content-Type", "text/html")
	return c.SendString(html)
}

func (h *Handlers) ExportCSV(c *fiber.Ctx) error {
	parcelID := c.Params("pid")
	_ = c.Params("id")

	var designJSON json.RawMessage
	err := h.db.QueryRow(`
		SELECT design_parameters FROM irrigation_systems WHERE parcel_id = $1
	`, parcelID).Scan(&designJSON)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "no design found for this parcel"})
	}

	var design irrigation.IrrigationSystemDesign
	if err := json.Unmarshal(designJSON, &design); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to parse design"})
	}

	csvData, err := export.GenerateCSV(&design, nil)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to generate CSV"})
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=irrigation_design.csv")
	return c.Send(csvData)
}

func (h *Handlers) UploadFile(c *fiber.Ctx) error {
	if h.storage == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "storage not configured"})
	}

	projectID := c.Params("id")
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "no file provided"})
	}

	f, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to open file"})
	}
	defer f.Close()

	key, err := h.storage.Upload(c.Context(), projectID, file.Filename, f, file.Size, file.Header.Get("Content-Type"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to upload file"})
	}

	return c.JSON(fiber.Map{"key": key, "filename": file.Filename, "size": file.Size})
}

func (h *Handlers) GetFileURL(c *fiber.Ctx) error {
	if h.storage == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "storage not configured"})
	}

	key := c.Query("key")
	if key == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "key required"})
	}

	url, err := h.storage.GetPresignedURL(c.Context(), key, 1*time.Hour)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to generate URL"})
	}

	return c.JSON(fiber.Map{"url": url})
}
