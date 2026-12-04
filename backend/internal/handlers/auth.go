package handlers

import (
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"lumen/backend/internal/auth"
	repository "lumen/backend/internal/repository/generated"
)

func (a *API) Login(c *gin.Context) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Thiếu email hoặc mật khẩu")
		return
	}
	ip, _ := netip.ParseAddr(c.ClientIP())
	if !a.Limiter.Allow(ip, time.Now()) {
		fail(c, http.StatusTooManyRequests, "rate_limited", "Đăng nhập sai quá nhiều lần, thử lại sau 15 phút")
		return
	}
	ctx := c.Request.Context()
	acc, err := a.Q.GetAccountByEmail(ctx, strings.ToLower(strings.TrimSpace(in.Email)))
	if err != nil && !notFound(err) {
		internal(c, err)
		return
	}
	var hash *string
	if err == nil && !acc.Disabled {
		hash = &acc.PasswordHash
	}
	// Unknown email, disabled account and wrong password look identical to the caller.
	if !auth.CheckPasswordOrDummy(hash, in.Password) {
		fail(c, http.StatusUnauthorized, "invalid_credentials", "Email hoặc mật khẩu không đúng")
		return
	}
	token, tokenHash, err := auth.NewToken()
	if err != nil {
		internal(c, err)
		return
	}
	expires := time.Now().Add(auth.SessionLifetime)
	if err := a.Q.CreateSession(ctx, repository.CreateSessionParams{TokenHash: tokenHash, AccountID: acc.ID, ExpiresAt: expires}); err != nil {
		internal(c, err)
		return
	}
	_ = a.Q.DeleteExpiredSessions(ctx) // housekeeping; failure is harmless
	a.setCookie(c, token, int(auth.SessionLifetime.Seconds()))
	c.JSON(http.StatusOK, toAccount(acc))
}

func (a *API) Me(c *gin.Context) { c.JSON(http.StatusOK, toAccount(current(c))) }

func (a *API) Logout(c *gin.Context) {
	if token, err := c.Cookie(sessionCookie); err == nil {
		if hash, err := auth.HashToken(token); err == nil {
			if err := a.Q.DeleteSession(c.Request.Context(), hash); err != nil {
				internal(c, err)
				return
			}
		}
	}
	a.setCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}

func (a *API) ChangePassword(c *gin.Context) {
	var in struct {
		Current string `json:"currentPassword"`
		New     string `json:"newPassword"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Thiếu mật khẩu")
		return
	}
	acc := current(c)
	if !auth.CheckPassword(acc.PasswordHash, in.Current) {
		fail(c, http.StatusBadRequest, "wrong_password", "Mật khẩu hiện tại không đúng")
		return
	}
	if err := a.setPassword(c, acc, in.New); err != nil {
		return
	}
	// Other devices are signed out; this one gets a fresh session.
	token, tokenHash, err := auth.NewToken()
	if err != nil {
		internal(c, err)
		return
	}
	if err := a.Q.CreateSession(c.Request.Context(), repository.CreateSessionParams{TokenHash: tokenHash, AccountID: acc.ID, ExpiresAt: time.Now().Add(auth.SessionLifetime)}); err != nil {
		internal(c, err)
		return
	}
	a.setCookie(c, token, int(auth.SessionLifetime.Seconds()))
	c.Status(http.StatusNoContent)
}

// setPassword validates, stores and revokes every session of the account. It writes the error itself.
func (a *API) setPassword(c *gin.Context, acc repository.Account, password string) error {
	if err := auth.ValidatePassword(acc.Email, password); err != nil {
		fail(c, http.StatusBadRequest, "password_policy", err.Error())
		return err
	}
	hash, err := auth.HashPassword(password)
	if err == nil {
		err = a.Q.SetPassword(c.Request.Context(), repository.SetPasswordParams{ID: acc.ID, PasswordHash: hash})
	}
	if err == nil {
		err = a.Q.DeleteAccountSessions(c.Request.Context(), acc.ID)
	}
	if err != nil {
		internal(c, err)
	}
	return err
}

func (a *API) setCookie(c *gin.Context, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookie, value, maxAge, "/", "", a.SecureCookie, true)
}
