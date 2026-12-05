// Package handlers implements the /api/v1 HTTP endpoints described in openapi/openapi.yaml.
package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"lumen/backend/internal/auth"
	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/media"
	repository "lumen/backend/internal/repository/generated"
	"lumen/backend/internal/suggest"
)

type API struct {
	Q              *repository.Queries
	Limiter        *auth.LoginLimiter
	SecureCookie   bool           // HTTPS-only cookie in production
	Storage        *media.Storage // nil when R2 is not configured: uploads answer 503
	MaxUploadBytes int64
	Providers      map[string]imagegen.Provider // providers with an API key, by name
	Wake           func()                       // nudges the generation worker
	Render         func(context.Context, repository.Generation, []byte) error
	Suggester      suggest.Suggester // nil without an OpenAI key
	Stylist        suggest.Stylist   // nil without an OpenAI key
}

const (
	sessionCookie = "lumen_session"
	csrfHeader    = "X-Lumen-Request"
	accountKey    = "account"
)

// fail writes the API error body: {"error":{"code","message"}}.
func fail(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}

func internal(c *gin.Context, err error) {
	_ = c.Error(err)
	fail(c, http.StatusInternalServerError, "internal", "Lỗi máy chủ, thử lại sau")
}

func notFound(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

// RequireCSRFHeader blocks cross-site writes: browsers cannot attach a custom header
// to a cross-origin request without a CORS preflight, which this API never allows.
func RequireCSRFHeader(c *gin.Context) {
	switch c.Request.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
	default:
		if c.GetHeader(csrfHeader) == "" {
			fail(c, http.StatusForbidden, "csrf", "Thiếu header "+csrfHeader)
		}
	}
}

// RequireAccount loads the session's account into the context or answers 401.
func (a *API) RequireAccount(c *gin.Context) {
	token, err := c.Cookie(sessionCookie)
	if err != nil {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Cần đăng nhập")
		return
	}
	hash, err := auth.HashToken(token)
	if err != nil {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Cần đăng nhập")
		return
	}
	acc, err := a.Q.GetSessionAccount(c.Request.Context(), hash)
	if notFound(err) {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Phiên đăng nhập đã hết hạn")
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	c.Set(accountKey, acc)
}

func RequireAdmin(c *gin.Context) {
	if current(c).Role != "admin" {
		fail(c, http.StatusForbidden, "forbidden", "Chỉ admin được làm thao tác này")
	}
}

func current(c *gin.Context) repository.Account {
	return c.MustGet(accountKey).(repository.Account)
}

type Account struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
	Disabled    bool   `json:"disabled"`
	CreatedAt   string `json:"createdAt"`
}

func iso(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05Z") }

func toAccount(a repository.Account) Account {
	return Account{
		ID: a.ID.String(), Email: a.Email, DisplayName: a.DisplayName, Role: a.Role,
		Disabled: a.Disabled, CreatedAt: iso(a.CreatedAt),
	}
}
