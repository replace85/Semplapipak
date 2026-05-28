package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"semplapipak/backend/internal/config"
	"semplapipak/backend/internal/services"
	"semplapipak/backend/internal/validators"
)

type AuthHandler struct {
	auth *services.AuthService
	cfg  config.Config
}

func NewAuthHandler(auth *services.AuthService, cfg config.Config) *AuthHandler {
	return &AuthHandler{auth: auth, cfg: cfg}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req validators.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	user, err := h.auth.Register(req.Email, req.Name, req.Password)
	if err != nil {
		Fail(c, http.StatusBadRequest, "REGISTRATION_FAILED", "Unable to register with the provided details")
		return
	}
	Respond(c, http.StatusCreated, services.PublicUser(user), "Success")
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req validators.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	user, token, err := h.auth.Login(req.Email, req.Password)
	if err != nil {
		Fail(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("session", token, int(h.cfg.JWTTTL.Seconds()), "/", h.cfg.CookieDomain, h.cfg.CookieSecure, true)
	Respond(c, http.StatusOK, services.PublicUser(user), "Success")
}

func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("session", "", -1, "/", h.cfg.CookieDomain, h.cfg.CookieSecure, true)
	Respond(c, http.StatusOK, gin.H{}, "Success")
}

func (h *AuthHandler) Me(c *gin.Context) {
	id, _ := c.Get("userID")
	user, err := h.auth.CurrentUser(id.(string))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", nil)
			return
		}
		Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", nil)
		return
	}
	Respond(c, http.StatusOK, services.PublicUser(user), "Success")
}
