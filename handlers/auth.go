package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/auth"
	"github.com/iv-tunate/bizpapertrail/internal/cache"
	"github.com/iv-tunate/bizpapertrail/internal/models"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/iv-tunate/bizpapertrail/internal/utils/mailer"
	"github.com/jackc/pgx/v5"
	"github.com/jellydator/ttlcache/v3"
	"github.com/labstack/echo"
	"golang.org/x/crypto/bcrypt"
)

func (h *Handler) RefreshJwtToken(c echo.Context) error {
	handler := "RefreshJwtToken"
	type body struct {
		RefreshToken *string `json:"refresh_token"  validate:"required"`
	}

	param := &body{}
	ctx := c.Request().Context()

	user_id := c.Get(utils.ActorIdKey).(string)
	if user_id == "" {
		h.Logger.InfoContext(ctx, "Missing user id", "Details", map[string]any{
			"handler": handler,
		})
		return utils.ErrorResponse(c, 400, "An error occured", "Bad Request")
	}

	if err := c.Bind(param); err != nil {
		return utils.ErrorResponse(c, 400, "invalid request body", err)
	}

	item := cache.StringCache.Get(utils.RefreshTokenKey(user_id))
	if item == nil {
		h.Logger.ErrorContext(ctx, "Missing cache item", "Details",
			map[string]any{
				"Handler": handler,
				"UserId":  user_id,
			},
		)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid or expired verification token", "Bad Request")
	}

	claims, err := auth.ValidateRefreshToken(item.Value())
	if err != nil {
		return utils.ErrorResponse(c, 401, "invalid refresh token", err)
	}

	cache.StringCache.Delete(utils.RefreshTokenKey(user_id))

	userClaims := models.UserClaims{
		UserID:      claims.UserID,
		Email:       claims.Email,
		Role:        claims.Role,
		Verified:    claims.Verified,
		Blacklisted: claims.Blacklisted,
		OwnerID:     claims.OwnerID,
	}
	accessToken, err := auth.GenerateJwtToken(userClaims)

	if err != nil {
		h.Logger.InfoContext(ctx, "An error occured while generating JWT token", "Details", map[string]any{
			"Handler": handler,
			"claims":  claims,
		})
		return utils.ErrorResponse(c, 500, "failed to generate token", err)
	}

	refreshToken, err := auth.GenerateRefreshToken(userClaims)
	if err != nil {
		h.Logger.InfoContext(ctx, "An error occured while generating JWT token", "Details", map[string]any{
			"Handler": handler,
			"claims":  claims,
		})
		return utils.ErrorResponse(c, 500, "failed to generate token", err)
	}
	cache.StringCache.Set(utils.RefreshTokenKey(claims.UserID), refreshToken, 7*24*time.Hour)

	h.Logger.InfoContext(ctx, "Jwt Token generated successfully", "Details", map[string]any{
		"Handler": handler,
		"claims":  claims,
	})
	return utils.SuccessResponse(c, 200, "Operation Successful", map[string]any{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	}, nil)
}

func (h *Handler) RequestVerificationToken(c echo.Context) error {
	handler := "RequestVerificationToken"
	type jsonBody struct {
		Email            *string `json:"email" validate:"required,email"`
		VerificationType *string `json:"verification_type" validate:"required"`
	}

	params := &jsonBody{}
	ctx := c.Request().Context()

	if err := c.Bind(params); err != nil {
		h.Logger.ErrorContext(ctx, "bind failed", "error", err, "Handler:", handler)
		return utils.ErrorResponse(c, http.StatusBadRequest, "An Error occured", http.StatusBadRequest)
	}

	limiterKey := strings.ToLower(*params.Email) + "|" + utils.ClientIP(c)
	if utils.CodeLimiter.Blocked(limiterKey) {
		return utils.ErrorResponse(c, http.StatusTooManyRequests, "Too many requests. Please wait a few minutes and try again", http.StatusText(http.StatusTooManyRequests))
	}
	utils.CodeLimiter.Fail(limiterKey)

	userExists, err := h.DB.CheckUserExistsViaEmail2(ctx, strings.ToLower(*params.Email))
	if errors.Is(err, pgx.ErrNoRows) {
		if mgr, mErr := h.DB.CheckManagerExistsViaEmail(ctx, strings.ToLower(*params.Email)); mErr == nil {
			userExists.Name, userExists.Exists, err = mgr.Name, true, nil
		}
	}
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "An error occured:", "db_error", msg, "email_attempted", *params.Email, "Handler", handler)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	if !userExists.Exists {
		h.Logger.InfoContext(ctx, "Attempt to request a verification token by nonexistent email", "Details", map[string]any{
			"Handler": handler,
			"Email":   *params.Email,
		})

		return utils.ErrorResponse(c, 400, "user email does not exist", "Bad Request")
	}

	token, err := utils.GenerateRandomToken(6)
	if err != nil {
		h.Logger.ErrorContext(ctx, "An error occured",
			"Error Details", map[string]any{
				"Handler": handler,
				"Error":   err,
				"Email":   *params.Email,
			},
		)
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal server error occured...Please try again", "Internal Server Error")
	}

	if *params.VerificationType == "Login" {
		emailContent := mailer.LoginMail("", token)
		err = h.Mailer.SendMailWithBrevo(ctx, *params.Email, userExists.Name, "Login Verification", emailContent)
	} else if *params.VerificationType == "Email" {
		emailContent := mailer.VerifyRegistrationMail("", token)
		err = h.Mailer.SendMailWithBrevo(ctx, *params.Email, "friend", "Verify Email Address", emailContent)
	} else {
		emailContent := mailer.ResetPasswordMail(" ", token)
		err = h.Mailer.SendMailWithBrevo(ctx, *params.Email, userExists.Name, "Verify Email Address", emailContent)
	}
	if err != nil {
		h.Logger.ErrorContext(ctx, "An error occured while sending verification mail",
			"Error Details", map[string]any{
				"Handler": "RequestVerificationToken",
				"Error":   err,
				"Email":   *params.Email,
			},
		)
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	expirationTime := time.Now().Add(5 * time.Minute)
	cacheKey := utils.Tenary(*params.VerificationType == "Email", utils.EmailVerificationKey(*params.Email), utils.LoginVerificationKey(*params.Email))
	if *params.VerificationType == "resetpassword" {
		cacheKey = fmt.Sprintf("VerifyPassword:%s", *params.Email)
	}
	cache.StringCache.Set(cacheKey, token, ttlcache.DefaultTTL)

	h.Logger.InfoContext(ctx, "Verification Token successsfully generated and cached",
		"Details", map[string]any{
			"Email":            *params.Email,
			"Token":            token,
			"Expiration":       expirationTime,
			"VerificationType": *params.VerificationType,
		})
	return utils.SuccessResponse(c, 200, "Verification Code has been sent", nil, nil)
}

func (h *Handler) Login(c echo.Context) error {
	type body struct {
		Email       *string `json:"email" validate:"required,email"`
		Password    *string `json:"password" validate:"required"`
		LoginDevice *string `json:"login_device" validate:"required"`
	}

	param := &body{}
	ctx := c.Request().Context()

	if err := c.Bind(param); err != nil {
		h.Logger.ErrorContext(ctx, "bind failed", "error", err, "Handler:", "Login")
		return utils.ErrorResponse(c, http.StatusBadRequest, "An Error occured", http.StatusBadRequest)
	}

	if err := utils.ValidateParams(*param); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Incorrect email or password", http.StatusText(400))
	}

	loginEmail := strings.ToLower(*param.Email)
	limiterKey := loginEmail + "|" + utils.ClientIP(c)
	if utils.LoginLimiter.Blocked(limiterKey) || utils.LoginEmailLimiter.Blocked(loginEmail) {
		return utils.ErrorResponse(c, http.StatusTooManyRequests, "Too many failed attempts. Please wait 15 minutes and try again", http.StatusText(http.StatusTooManyRequests))
	}

	userRow, err := h.DB.GetUserLoginDetails(ctx, loginEmail)
	if errors.Is(err, pgx.ErrNoRows) {
		return h.managerLogin(c, loginEmail, *param.Password, *param.LoginDevice, limiterKey)
	}
	if err != nil {
		_, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "An error occured:", "db_error", msg, "email_attempted", *param.Email, "Handler", "Login")
		return utils.ErrorResponse(c, 400, "Incorrect email or password", http.StatusText(400))
	}

	err = bcrypt.CompareHashAndPassword([]byte(userRow.Password), []byte(*param.Password))
	if err != nil {
		h.Logger.ErrorContext(ctx, "Wrong password", "email_attempted", *param.Email, "Handler", "Login", "err:", err)
		utils.LoginLimiter.Fail(limiterKey)
		utils.LoginEmailLimiter.Fail(loginEmail)
		return utils.ErrorResponse(c, 400, "Incorrect email or password", http.StatusText(400))
	}
	utils.LoginLimiter.Reset(limiterKey)

	if !strings.EqualFold(userRow.LastLoginDevice, *param.LoginDevice) {

		token, err := utils.GenerateRandomToken(6)
		if err != nil {
			h.Logger.ErrorContext(ctx, "[ERROR] An error occured",
				"Error Details", map[string]any{
					"Handler": "Login",
					"Error":   err,
					"Email":   *param.Email,
				},
			)
			return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
		}

		emailContent := mailer.LoginMail(userRow.Name, token)
		err = h.Mailer.SendMailWithBrevo(ctx, userRow.Email, userRow.Name, "Login Verification", emailContent)

		if err != nil {
			h.Logger.ErrorContext(ctx, "An error occured while sending verification mail",
				"Error Details", map[string]any{
					"Handler": "Login",
					"Error":   err,
					"Email":   userRow.Email,
				},
			)
			return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
		}

		cache.StringCache.Set(utils.LoginVerificationKey(*param.Email), token, 5*time.Minute)

		deviceCacheKey := fmt.Sprintf("PendingDevice:%s", strings.ToLower(*param.Email))
		cache.StringCache.Set(deviceCacheKey, *param.LoginDevice, 5*time.Minute)

		h.Logger.InfoContext(ctx, "Operation Successful", "Details", map[string]any{
			"Handler": "Login",
			"Message": "User credentials were valid for login",
			"Email":   userRow.Email,
		})

		return utils.SuccessResponse(c, 200, "Operation Successful", nil, nil)
	} else {
		err = h.DB.UpdateLastLoginDevice(ctx, database.UpdateLastLoginDeviceParams{
			Email:           strings.ToLower(userRow.Email),
			LastLoginDevice: strings.ToLower(*param.LoginDevice),
		})
		if err != nil {
			h.Logger.ErrorContext(ctx, "An error occured while updating last login device",
				"Error Details", map[string]any{
					"Handler": "Login",
					"Error":   err,
					"Email":   userRow.Email,
				},
			)
			return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
		}
		claims := models.UserClaims{
			UserID:      userRow.ID.String(),
			Email:       userRow.Email,
			Role:        utils.Tenary(userRow.IsAdmin, "Admin", "User"),
			Verified:    userRow.Verified,
			Blacklisted: userRow.Blacklisted,
		}

		token, err := auth.GenerateJwtToken(claims)
		refreshToken, err := auth.GenerateRefreshToken(claims)
		if err != nil {
			h.Logger.ErrorContext(ctx, "[ERROR] An error occured while generating jwt token",
				"Error Details", map[string]any{
					"Handler":   "VerifyUser",
					"Error":     err,
					"context":   ctx,
					"UserEmail": userRow.Email,
				})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
		}

		cache.StringCache.Set(utils.RefreshTokenKey(claims.UserID), refreshToken, 7*24*time.Hour)

		h.Logger.InfoContext(ctx, "Login Successful", "claims:", claims)
		userRow.Password = ""
		return utils.SuccessResponse(c, 200, "Login Successful", userRow, map[string]any{
			"access_token":  token,
			"refresh_token": refreshToken,
		})
	}
}

func (h *Handler) Logout(c echo.Context) error {
	user_id := c.Get(utils.UserIdKey).(string)

	token, err := utils.ExtractJwtFromHeader(c)
	ctx := c.Request().Context()
	if err != nil {
		h.Logger.InfoContext(ctx, "Empty or missing header or header value", "Details", map[string]any{
			"Location": "JWTMiddleware",
		})
		return utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid or Expired Token", http.StatusText(http.StatusUnauthorized))
	}

	claims := &auth.Claims{}

	claims, jwtToken, err := auth.ValidateToken(token)
	if err != nil {
		h.Logger.ErrorContext(ctx, "Invalid Jwt token used for logout", "Error Details", map[string]any{
			"Location": "Logout",
			"UserId":   user_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid authorization token", http.StatusBadRequest)
	}

	timeLeft := time.Until(claims.ExpiresAt.Time)

	if timeLeft > 0 {
		cacheKey := fmt.Sprintf("Blacklist:%s", jwtToken.Signature)
		cache.BlacklistedTokensCache.Set(cacheKey, true, timeLeft)
	}

	h.Logger.InfoContext(ctx, "User successfully logged out and token blacklisted", "Details", map[string]any{
		"Handler": "Logout",
		"UserId":  user_id,
	})

	return utils.SuccessResponse(c, 201, "Logout Successful", nil, nil)
}

func (h *Handler) ResetPassword(c echo.Context) error {
	type jsonBody struct {
		Email           *string `json:"email" validate:"required,email"`
		ResetToken      *string `json:"reset_token" validate:"required"`
		NewPassword     *string `json:"new_password" validate:"required,min=8,password"`
		ConfirmPassword *string `json:"confirm_password" validate:"required"`
	}

	ctx := c.Request().Context()

	params := &jsonBody{}
	if err := c.Bind(params); err != nil {
		h.Logger.ErrorContext(ctx, "bind failed", "error", err, "Handler:", "Login")
		return utils.ErrorResponse(c, http.StatusBadRequest, "An Error occured", http.StatusBadRequest)
	}

	if errMap := utils.ValidateParams(*params); errMap != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid email, reset token or password", errMap)
	}

	if *params.NewPassword != *params.ConfirmPassword {
		h.Logger.ErrorContext(ctx, "Password and confirm password do not match", "Details", map[string]any{
			"Handler": "ResetPassword",
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Password and confirm password do not match", http.StatusBadRequest)
	}

	resetCacheKey := fmt.Sprintf("AuthorizedReset:%s", *params.Email)
	cachedTokenItem := cache.StringCache.Get(resetCacheKey)

	if cachedTokenItem == nil || cachedTokenItem.Value() != *params.ResetToken {
		h.Logger.WarnContext(ctx, "Unauthorized password reset attempt", "Email", *params.Email)
		return utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized or expired password reset session", "Unauthorized")
	}

	hashPassword, err := bcrypt.GenerateFromPassword([]byte(*params.NewPassword), bcrypt.DefaultCost)

	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occured while generating password hash",
			"error", err, "status_code", 500, "Details", map[string]any{
				"Handler":  "ResetPassword",
				"Error(s)": err,
				"Email":    *params.Email,
			})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	password := string(hashPassword)

	if _, mgrErr := h.DB.CheckManagerExistsViaEmail(ctx, strings.ToLower(*params.Email)); mgrErr == nil {
		err = h.DB.ChangeManagerPassword(ctx, database.ChangeManagerPasswordParams{
			Passwordhash: password,
			Email:        strings.ToLower(*params.Email),
		})
	} else {
		err = h.DB.ChangePassword(ctx, database.ChangePasswordParams{
			Password: password,
			Email:    strings.ToLower(*params.Email),
		})
	}

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occured:", "db_error", msg, "email_attempted", *params.Email, "Handler", "Reset Password")
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	cache.StringCache.Delete(resetCacheKey)
	h.Logger.InfoContext(ctx, "Password reset successful", "email:", *params.Email)
	return utils.SuccessResponse(c, 200, "Password reset successful", nil, nil)
}
