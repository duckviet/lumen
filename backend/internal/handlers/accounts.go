package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"lumen/backend/internal/auth"
	repository "lumen/backend/internal/repository/generated"
)

func validRole(r string) bool { return r == "editor" || r == "admin" }

func (a *API) ListAccounts(c *gin.Context) {
	rows, err := a.Q.ListAccounts(c.Request.Context(), current(c).WorkspaceID)
	if err != nil {
		internal(c, err)
		return
	}
	out := make([]Account, len(rows))
	for i, r := range rows {
		out[i] = toAccount(r)
	}
	c.JSON(http.StatusOK, out)
}

func (a *API) CreateAccount(c *gin.Context) {
	var in struct {
		Email       string `json:"email"`
		DisplayName string `json:"displayName"`
		Role        string `json:"role"`
		Password    string `json:"password"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Dữ liệu không hợp lệ")
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	name := strings.TrimSpace(in.DisplayName)
	if !strings.Contains(email, "@") || name == "" || !validRole(in.Role) {
		fail(c, http.StatusBadRequest, "invalid_input", "Cần email hợp lệ, tên hiển thị và role editor hoặc admin")
		return
	}
	if err := auth.ValidatePassword(email, in.Password); err != nil {
		fail(c, http.StatusBadRequest, "password_policy", err.Error())
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		internal(c, err)
		return
	}
	acc, err := a.Q.CreateAccount(c.Request.Context(), repository.CreateAccountParams{
		WorkspaceID: current(c).WorkspaceID, Email: email, DisplayName: name, PasswordHash: hash, Role: in.Role,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		fail(c, http.StatusConflict, "email_taken", "Email này đã có tài khoản")
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusCreated, toAccount(acc))
}

func (a *API) UpdateAccount(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusNotFound, "not_found", "Không tìm thấy tài khoản")
		return
	}
	var in struct {
		DisplayName *string `json:"displayName"`
		Role        *string `json:"role"`
		Disabled    *bool   `json:"disabled"`
		Password    *string `json:"password"`
	}
	if err := c.ShouldBindJSON(&in); err != nil || (in.Role != nil && !validRole(*in.Role)) ||
		(in.DisplayName != nil && strings.TrimSpace(*in.DisplayName) == "") {
		fail(c, http.StatusBadRequest, "invalid_input", "Dữ liệu không hợp lệ")
		return
	}
	ctx := c.Request.Context()
	ws := current(c).WorkspaceID
	acc, err := a.Q.GetAccount(ctx, repository.GetAccountParams{ID: id, WorkspaceID: ws})
	if notFound(err) {
		fail(c, http.StatusNotFound, "not_found", "Không tìm thấy tài khoản")
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	losesAdmin := acc.Role == "admin" && !acc.Disabled &&
		((in.Role != nil && *in.Role != "admin") || (in.Disabled != nil && *in.Disabled))
	// shortcut: count-then-update is not atomic; two simultaneous demotions could leave zero admins.
	// Recover with `cmd/admin create`. Move into one SQL statement if teams grow.
	if losesAdmin {
		n, err := a.Q.CountActiveAdmins(ctx, ws)
		if err != nil {
			internal(c, err)
			return
		}
		if n <= 1 {
			fail(c, http.StatusConflict, "last_admin", "Phải còn ít nhất một admin đang hoạt động")
			return
		}
	}
	if in.Password != nil {
		if err := a.setPassword(c, acc, *in.Password); err != nil {
			return
		}
	}
	if in.DisplayName != nil {
		v := strings.TrimSpace(*in.DisplayName)
		in.DisplayName = &v
	}
	acc, err = a.Q.UpdateAccount(ctx, repository.UpdateAccountParams{
		ID: id, WorkspaceID: ws, DisplayName: in.DisplayName, Role: in.Role, Disabled: in.Disabled,
	})
	if err != nil {
		internal(c, err)
		return
	}
	if acc.Disabled {
		if err := a.Q.DeleteAccountSessions(ctx, acc.ID); err != nil {
			internal(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, toAccount(acc))
}
