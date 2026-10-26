package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/auth"
	"github.com/iv-tunate/bizpapertrail/internal/cache"
	"github.com/iv-tunate/bizpapertrail/internal/models"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/iv-tunate/bizpapertrail/internal/utils/mailer"
	"github.com/labstack/echo"
	"golang.org/x/crypto/bcrypt"
)

type ManagerProfile struct {
	ID                        uuid.UUID `json:"id"`
	Name                      string    `json:"name"`
	Email                     string    `json:"email"`
	Role                      string    `json:"role"`
	IsManager                 bool      `json:"is_manager"`
	OwnerID                   uuid.UUID `json:"owner_id"`
	BusinessName              string    `json:"business_name"`
	IsAdmin                   bool      `json:"is_admin"`
	Verified                  bool      `json:"verified"`
	Blacklisted               bool      `json:"blacklisted"`
	Premium                   bool      `json:"premium"`
	HasActiveSubscription     bool      `json:"has_active_subscription"`
	PlanType                  string    `json:"plan_type"`
	AllowDeleteInvoiceReceipt bool      `json:"allow_delete_invoice_receipt"`
}

func newManagerProfile(id, ownerID uuid.UUID, name, email string) ManagerProfile {
	return ManagerProfile{
		ID: id, Name: name, Email: email, Role: utils.RoleManager, IsManager: true, OwnerID: ownerID,
		Verified: true, Premium: true, HasActiveSubscription: true, PlanType: "premium-pro",
	}
}

func (h *Handler) managerLogin(c echo.Context, email, password, device, limiterKey string) error {
	ctx := c.Request().Context()
	handler := "managerLogin"
	badLogin := func() error {
		utils.LoginLimiter.Fail(limiterKey)
		utils.LoginEmailLimiter.Fail(email)
		return utils.ErrorResponse(c, 400, "Incorrect email or password", http.StatusText(400))
	}

	m, err := h.DB.GetManagerLoginDetails(ctx, email)
	if err != nil {
		return badLogin()
	}
	if bcrypt.CompareHashAndPassword([]byte(m.Passwordhash), []byte(password)) != nil {
		h.Logger.InfoContext(ctx, "Wrong manager password", "Handler", handler, "ManagerID", m.ID)
		return badLogin()
	}
	utils.LoginLimiter.Reset(limiterKey)

	if m.MustResetPassword || !m.Verified {
		return utils.SuccessResponse(c, 200, "You need to set a new password before you continue", map[string]any{
			"requires_password_reset": true,
			"email":                   m.Email,
		}, nil)
	}

	session, err := h.DB.GetManagerSession(ctx, m.ID)
	if err != nil {
		return badLogin()
	}
	if !session.OwnerVerified || session.OwnerBlacklisted {
		return utils.ErrorResponse(c, http.StatusForbidden, "This team account is unavailable", http.StatusText(403))
	}
	if session.OwnerSubType != "premium-pro" {
		return utils.ErrorResponse(c, http.StatusForbidden,
			"Team access is paused because the account owner's Premium Pro plan is not active", "TEAM_ACCESS_SUSPENDED")
	}

	if !strings.EqualFold(m.LastLoginDevice, device) {
		token, err := utils.GenerateRandomToken(6)
		if err != nil {
			return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
		}
		if err := h.Mailer.SendMailWithBrevo(ctx, m.Email, m.Name, "Login Verification", mailer.LoginMail(m.Name, token)); err != nil {
			h.Logger.ErrorContext(ctx, "Failed to send manager login verification mail", "Handler", handler, "Error", err)
			return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
		}
		cache.StringCache.Set(utils.LoginVerificationKey(m.Email), token, 5*time.Minute)
		cache.StringCache.Set(fmt.Sprintf("PendingDevice:%s", m.Email), device, 5*time.Minute)
		return utils.SuccessResponse(c, 200, "Operation Successful", nil, nil)
	}

	_ = h.DB.UpdateManagerLastLoginDevice(ctx, database.UpdateManagerLastLoginDeviceParams{Email: m.Email, LastLoginDevice: strings.ToLower(device)})
	return h.issueManagerSession(c, m.ID, m.OwnerID, m.Name, m.Email)
}

func (h *Handler) verifyManagerLogin(c echo.Context, email, loginCacheKey, deviceCacheKey string) error {
	ctx := c.Request().Context()
	m, err := h.DB.GetManagerLoginDetails(ctx, email)
	if err != nil || !m.Verified || m.MustResetPassword {
		return utils.ErrorResponse(c, 400, "Invalid verification token", http.StatusBadRequest)
	}

	session, err := h.DB.GetManagerSession(ctx, m.ID)
	if err != nil || !session.OwnerVerified || session.OwnerBlacklisted {
		return utils.ErrorResponse(c, http.StatusForbidden, "This team account is unavailable", http.StatusText(403))
	}
	if session.OwnerSubType != "premium-pro" {
		return utils.ErrorResponse(c, http.StatusForbidden,
			"Team access is paused because the account owner's Premium Pro plan is not active", "TEAM_ACCESS_SUSPENDED")
	}

	if dev := cache.StringCache.Get(deviceCacheKey); dev != nil {
		_ = h.DB.UpdateManagerLastLoginDevice(ctx, database.UpdateManagerLastLoginDeviceParams{Email: m.Email, LastLoginDevice: strings.ToLower(dev.Value())})
	}
	cache.StringCache.Delete(loginCacheKey)
	return h.issueManagerSession(c, m.ID, m.OwnerID, m.Name, m.Email)
}

func (h *Handler) issueManagerSession(c echo.Context, id, ownerID uuid.UUID, name, email string) error {
	ctx := c.Request().Context()
	claims := models.UserClaims{
		UserID:   id.String(),
		Email:    email,
		Role:     utils.RoleManager,
		Verified: true,
		OwnerID:  ownerID.String(),
	}

	token, err := auth.GenerateJwtToken(claims)
	if err == nil {
		var refreshToken string
		refreshToken, err = auth.GenerateRefreshToken(claims)
		if err == nil {
			cache.StringCache.Set(utils.RefreshTokenKey(claims.UserID), refreshToken, 7*24*time.Hour)
			h.Logger.InfoContext(ctx, "Manager login successful", "ManagerID", id, "OwnerID", ownerID)
			return utils.SuccessResponse(c, 200, "Login Successful", newManagerProfile(id, ownerID, name, email), map[string]any{
				"access_token":  token,
				"refresh_token": refreshToken,
			})
		}
	}
	h.Logger.ErrorContext(ctx, "Failed to generate manager tokens", "Error", err)
	return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
}

func (h *Handler) managerProfileResponse(c echo.Context) error {
	ctx := c.Request().Context()
	managerID, err := uuid.Parse(c.Get(utils.ActorIdKey).(string))
	if err != nil {
		return utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid or Expired Token", nil)
	}
	session, err := h.DB.GetManagerSession(ctx, managerID)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid or Expired Token", nil)
	}
	profile := newManagerProfile(session.ID, session.OwnerID, session.Name, session.Email)
	if businesses, err := h.DB.GetManagerBusinesses(ctx, managerID); err == nil && len(businesses) > 0 {
		profile.BusinessName = businesses[0].BusinessName
	}
	return utils.SuccessResponse(c, 200, "User Details successfully retrieved", profile, nil)
}
