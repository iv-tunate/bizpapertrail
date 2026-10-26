package handlers

import (
	"errors"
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
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jellydator/ttlcache/v3"
	"github.com/labstack/echo"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type RegisterParam struct {
	Name         *string `json:"name"          validate:"required"`
	Email        *string `json:"email"          validate:"required,email_regex"`
	Password     *string `json:"password"       validate:"required,min=8,password"`
	BusinessName *string `json:"business_name"  validate:"required"`
	PhoneNumber  *string `json:"phone_number"   validate:"required,phone_regex"`
}

func (h *Handler) RegisterAdmin(c echo.Context) error {
	var params RegisterParam
	ctx := c.Request().Context()

	if err := BindAndValidate(c, &params); err != nil {
		h.Logger.ErrorContext(ctx, "bind failed", "error", err, "Handler:", "Adminr")
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid json body param", http.StatusBadRequest)
	}

	if validationErrors := utils.ValidateParams(params); validationErrors != nil {
		h.Logger.InfoContext(ctx, "Validation of registation parameter failed", "Details", map[string]any{
			"Handler":  "RegisterAdmin",
			"Error(s)": validationErrors,
			"Email":    *params.Email,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "validation failed", validationErrors)
	}

	hashedPassWord, err := bcrypt.GenerateFromPassword([]byte(*params.Password), bcrypt.DefaultCost)
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occured while generating password hash",
			"Details", map[string]any{
				"Handler":     "RegisterAdmin",
				"Error(s)":    err,
				"Email":       *params.Email,
				"status_code": 500,
			})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	tx, err := h.Pool.Begin(ctx)
	defer tx.Rollback(ctx)

	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR] An error occured",
			"Error Details", map[string]any{
				"Handler":                             "RegisterAdmin",
				"Error":                               err,
				"Email_Attempting Register Operation": *params.Email,
			},
		)
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	qtx := h.DB.WithTx(tx)

	password := string(hashedPassWord)
	caser := cases.Title(language.English, cases.NoLower)

	userRow, err := qtx.CreateUser(ctx, database.CreateUserParams{
		Name:        caser.String(*params.Name),
		Email:       strings.ToLower(*params.Email),
		PhoneNumber: *params.PhoneNumber,
		IsAdmin:     true,
		Password:    password,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occured:", "err", err.Error(), "db_error", msg, "email_attempted", *params.Email, "step", "CreateUser")
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	err = qtx.AddBusinessAccount(ctx, database.AddBusinessAccountParams{
		UserID:       userRow.ID,
		BusinessName: strings.ToUpper(*params.BusinessName),
		LogoUrl:      "none",
	})
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occured:", "db_error", err.Error(), "email_attempted", *params.Email, "step", "AddBusinessAccount")
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	token, err := utils.GenerateRandomToken(6)
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR] An error occured",
			"Error Details", map[string]any{
				"Handler": "RegisterUser",
				"Error":   err,
				"Email":   userRow.Email,
			},
		)
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	mailContent := mailer.VerifyRegistrationMail(*params.Name, token)
	err = h.Mailer.SendMailWithBrevo(ctx, userRow.Email, userRow.Name, "Verify Email Address", mailContent)
	if err != nil {
		h.Logger.ErrorContext(ctx, "An error occured while sending verification mail",
			"Error Details", map[string]any{
				"Handler": "RegisterUser",
				"Error":   err,
				"Email":   userRow.Email,
			},
		)
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	expirationTime := time.Now().Add(5 * time.Minute)

	cache.StringCache.Set(utils.EmailVerificationKey(*params.Email), token, 5*time.Minute)
	h.Logger.InfoContext(ctx, "Verification Token successsfully generated and cached",
		"Details", map[string]any{
			"Email":      *params.Email,
			"Token":      token,
			"Expiration": expirationTime,
		})

	if err := tx.Commit(ctx); err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR] An error occured while commiting the transaction",
			"Error Details", map[string]any{
				"Handler":                             "RegisterUser",
				"Error":                               err,
				"context":                             ctx,
				"Email_Attempting register operation": *params.Email,
			})

		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}
	h.Logger.InfoContext(ctx, "[SUCCESS] RegisterUser: User profile created... An verification token sent successfully", "user_data", userRow)
	return utils.SuccessResponse(c, 200, "Operation Successful... Please check your email to verify you account", userRow, nil)
}

func (h *Handler) RegisterUser(c echo.Context) error {
	var params RegisterParam
	ctx := c.Request().Context()

	if err := BindAndValidate(c, &params); err != nil {
		h.Logger.ErrorContext(ctx, "bind failed", "error", err, "Handler:", "RegisterUser")
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid json body param", http.StatusBadRequest)
	}

	if validationErrors := utils.ValidateParams(params); validationErrors != nil {
		h.Logger.InfoContext(ctx, "Validation of registation parameter failed", "Details", map[string]any{
			"Handler":  "RegisterAdmin",
			"Error(s)": validationErrors,
			"Email":    *params.Email,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "validation failed", validationErrors)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(*params.Password), bcrypt.DefaultCost)
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occured while generating password hash",
			"error", err, "status_code", 500, "Details", map[string]any{
				"Handler":  "RegisterUser",
				"Error(s)": err,
				"Email":    *params.Email,
			})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	tx, err := h.Pool.Begin(ctx)
	defer tx.Rollback(ctx)

	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR] An error occured",
			"Error Details", map[string]any{
				"Handler":                             "RegisterUser",
				"Error":                               err,
				"Email_Attempting Register Operation": *params.Email,
			},
		)
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	qtx := h.DB.WithTx(tx)

	password := string(hashedPassword)
	caser := cases.Title(language.English, cases.NoLower)
	userRow, err := qtx.CreateUser(ctx, database.CreateUserParams{
		Name:        caser.String(*params.Name),
		Email:       strings.ToLower(*params.Email),
		PhoneNumber: *params.PhoneNumber,
		IsAdmin:     false,
		Password:    password,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occured:", "db_error", msg, "email_attempted", *params.Email, "Handler", "Register User")
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	err = qtx.AddBusinessAccount(ctx, database.AddBusinessAccountParams{
		UserID:       userRow.ID,
		BusinessName: strings.ToUpper(*params.BusinessName),
		LogoUrl:      "none",
	})
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occured:", "db_error", msg, "email_attempted", *params.Email)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	if _, err := qtx.ClaimTrial(ctx, database.ClaimTrialParams{Email: utils.CanonicalEmail(*params.Email), UserID: userRow.ID}); err == nil {
		if err := qtx.CreateTrialSubscription(ctx, userRow.ID); err != nil {
			statusCode, msg := utils.ParseDbError(err)
			h.Logger.ErrorContext(ctx, "[ERROR]: Failed to start the free trial", "db_error", msg, "Handler", "RegisterUser")
			return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
		}
		if err := qtx.RecomputeUserPremium(ctx, userRow.ID); err != nil {
			statusCode, msg := utils.ParseDbError(err)
			h.Logger.ErrorContext(ctx, "[ERROR]: Failed to switch premium on for the free trial", "db_error", msg, "Handler", "RegisterUser")
			return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
		}
		userRow.Premium = true
	} else if !errors.Is(err, pgx.ErrNoRows) {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to claim the free trial", "db_error", msg, "Handler", "RegisterUser")
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	token, err := utils.GenerateRandomToken(6)
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR] An error occured",
			"Error Details", map[string]any{
				"Handler": "Register User",
				"Error":   err,
				"Email":   *params.Email,
			},
		)
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	mailContent := mailer.VerifyRegistrationMail(*params.Name, token)
	err = h.Mailer.SendMailWithBrevo(ctx, userRow.Email, userRow.Name, "Verify Email Address", mailContent)
	if err != nil {
		h.Logger.ErrorContext(ctx, "An error occured while sending verification mail",
			"Error Details", map[string]any{
				"Handler": "RegisterUser",
				"Error":   err,
				"Email":   userRow.Email,
			},
		)
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	expirationTime := time.Now().Add(5 * time.Minute)

	cache.StringCache.Set(utils.EmailVerificationKey(*params.Email), token, 5*time.Minute)
	h.Logger.InfoContext(ctx, "Verification Token successsfully generated and cached",
		"Details", map[string]any{
			"Expiration": expirationTime,
		})

	if err := tx.Commit(ctx); err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR] An error occured while commiting the transaction",
			"Error Details", map[string]any{
				"Handler":                             "Register User",
				"Error":                               err,
				"context":                             ctx,
				"Email_Attempting register operation": *params.Email,
			})

		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}
	h.Logger.InfoContext(ctx, "[SUCCESS] RegisterUser: User profile created... An verification token sent successfully", "user_data", userRow)
	return utils.SuccessResponse(c, 200, "Operation Successful... Please check your email to verify you account", userRow, nil)
}

func (h *Handler) VerifyUser(c echo.Context) error {

	type jsonBody struct {
		Email            *string `json:"email" validate:"required,email"`
		Token            *string `json:"token" validate:"required"`
		VerificationType *string `json:"verification_type" validate:"required"`
	}

	params := jsonBody{}

	ctx := c.Request().Context()
	if err := c.Bind(&params); err != nil {
		h.Logger.ErrorContext(ctx, "binding failed", "error", err, "Handler:", "RequestVerificationToken")
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Json Body", http.StatusText(400))
	}

	if errs := utils.ValidateParams(params); errs != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid email, token or verification type", errs)
	}

	verifyKey := strings.ToLower(*params.Email)
	if utils.VerifyLimiter.Blocked(verifyKey) {
		return utils.ErrorResponse(c, http.StatusTooManyRequests, "Too many wrong codes. Please wait 15 minutes and request a new code", http.StatusText(http.StatusTooManyRequests))
	}

	cacheKey := utils.Tenary(*params.VerificationType == "Email", utils.EmailVerificationKey(*params.Email), utils.LoginVerificationKey(*params.Email))

	var item *ttlcache.Item[string, string]

	if *params.VerificationType == "resetpassword" {
		cacheKey = fmt.Sprintf("VerifyPassword:%s", *params.Email)
		item = cache.StringCache.Get(cacheKey)
		if item == nil || item.Value() != *params.Token {
			utils.VerifyLimiter.Fail(verifyKey)
			h.Logger.ErrorContext(ctx, "Missing or invalid cache item", "Details",
				map[string]any{
					"Handler":   "VerifyUser",
					"UserEmail": *params.Email,
				},
			)
			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid or expired verification token", "Bad Request")
		}
		cache.StringCache.Delete(cacheKey)

		cacheKey = fmt.Sprintf("AuthorizedReset:%s", *params.Email)
		resetAuthorizationToken, _ := utils.GenerateRandomToken(32)

		cache.StringCache.Set(cacheKey, resetAuthorizationToken, 10*time.Minute)

		h.Logger.InfoContext(ctx, "Token verification for password reset successful", "email:", *params.Email)
		return utils.SuccessResponse(c, 200, "Verification Successful", nil, map[string]any{
			"reset_token": resetAuthorizationToken,
		})
	}

	item = cache.StringCache.Get(cacheKey)
	deviceCacheKey := fmt.Sprintf("PendingDevice:%s", strings.ToLower(*params.Email))
	if item == nil {
		utils.VerifyLimiter.Fail(verifyKey)
		h.Logger.ErrorContext(ctx, "Missing cache item", "Details",
			map[string]any{
				"Handler":   "VerifyUser",
				"UserEmail": *params.Email,
				"CacheKey":  cacheKey,
			},
		)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid or expired verification token", "Bad Request")
	}

	tx, err := h.Pool.Begin(ctx)
	defer tx.Rollback(ctx)

	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR] An error occured",
			"Error Details", map[string]any{
				"Handler":   "VerifyUser",
				"Error":     err,
				"UserEmail": *params.Email,
			},
		)
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	qtx := h.DB.WithTx(tx)

	if item.Value() != *params.Token {
		utils.VerifyLimiter.Fail(verifyKey)
		h.Logger.InfoContext(ctx, "Invalid Verification Token",
			"Details:", map[string]any{
				"Handler":    "Verify User",
				"User Email": *params.Email,
			})
		return utils.ErrorResponse(c, 400, "Invalid verification token", http.StatusBadRequest)
	}

	var userid, email, role string
	var verified, blacklisted bool
	var userDetail any
	if *params.VerificationType == "Email" {

		userRow, err := qtx.VerifyUserEmail(ctx, strings.ToLower(*params.Email))
		if err != nil {
			statusCode, msg := utils.ParseDbError(err)
			h.Logger.ErrorContext(ctx, "[ERROR]: An error occured:", "db_error", msg, "email_attempted", *params.Email)
			return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
		}
		userid = userRow.ID.String()
		email = userRow.Email
		role = utils.Tenary(userRow.IsAdmin, "Admin", "User")
		verified = userRow.Verified
		blacklisted = userRow.Blacklisted

		userDetail = userRow
	} else {
		userRow, err := qtx.GetUserDetailsViaEmail(ctx, strings.ToLower(*params.Email))
		if errors.Is(err, pgx.ErrNoRows) {
			return h.verifyManagerLogin(c, strings.ToLower(*params.Email), cacheKey, deviceCacheKey)
		}
		if err != nil {
			statusCode, msg := utils.ParseDbError(err)
			h.Logger.ErrorContext(ctx, "[ERROR]: An error occured:", "db_error", msg, "email_attempted", *params.Email)
			return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
		}

		deviceItem := cache.StringCache.Get(deviceCacheKey)
		if deviceItem != nil {
			err = qtx.UpdateLastLoginDevice(ctx, database.UpdateLastLoginDeviceParams{
				Email:           strings.ToLower(userRow.Email),
				LastLoginDevice: strings.ToLower(deviceItem.Value()),
			})
			if err != nil {
				h.Logger.ErrorContext(ctx, "An error occured while updating last login device",
					"Error Details", map[string]any{
						"Handler":   "VerifyUser",
						"Error":     err,
						"UserEmail": userRow.Email,
					},
				)
				return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
			}
		}
		userid = userRow.ID.String()
		email = userRow.Email
		role = utils.Tenary(userRow.IsAdmin, "Admin", "User")
		verified = userRow.Verified
		blacklisted = userRow.Blacklisted

		userDetail = userRow
	}

	claims := models.UserClaims{
		UserID:      userid,
		Email:       email,
		Role:        role,
		Verified:    verified,
		Blacklisted: blacklisted,
	}

	token, err := auth.GenerateJwtToken(claims)
	refreshToken, err := auth.GenerateRefreshToken(claims)
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR] An error occured while generating jwt token",
			"Error Details", map[string]any{
				"Handler":   "VerifyUser",
				"Error":     err,
				"context":   ctx,
				"UserEmail": *params.Email,
			})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}
	cache.StringCache.Set(utils.RefreshTokenKey(claims.UserID), refreshToken, 7*24*time.Hour)

	if err := tx.Commit(ctx); err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR] An error occured while commiting the transaction",
			"Error Details", map[string]any{
				"Handler":   "VerifyUser",
				"Error":     err,
				"context":   ctx,
				"UserEmail": *params.Email,
			})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	cache.StringCache.Delete(cacheKey)

	h.Logger.InfoContext(ctx, "Verification Successful", "claims:", claims)
	return utils.SuccessResponse(c, 200, "Verification Successful", userDetail, map[string]any{
		"access_token":  token,
		"refresh_token": refreshToken,
	})
}

func (h *Handler) GetUserDetails(c echo.Context) error {
	user_id := c.Param("id")
	ctx := c.Request().Context()
	if user_id == "" {
		h.Logger.InfoContext(ctx, "Empty or invalid user id param", "Details", map[string]any{
			"Location": "GetUserDetails",
		})
		return utils.ErrorResponse(c, 400, "Empty or invalid user id param", nil)
	}

	role, _ := c.Get(utils.UserRoleKey).(string)
	actor, _ := c.Get(utils.ActorIdKey).(string)
	if role != utils.RoleAdmin && !strings.EqualFold(user_id, actor) {
		return utils.ErrorResponse(c, http.StatusForbidden, "You can only view your own details", http.StatusText(http.StatusForbidden))
	}
	if role == utils.RoleManager {
		return h.managerProfileResponse(c)
	}

	cacheKey := utils.UserDetailkey(user_id)
	item := cache.UserDetailsCache.Get(cacheKey)

	if item != nil {
		cached := item.Value()
		if !cached.PlanEndsAt.Valid || time.Now().Before(cached.PlanEndsAt.Time) {
			return utils.SuccessResponse(c, 200, "User Details successfully retrieved", cached, nil)
		}
		cache.UserDetailsCache.Delete(cacheKey)
	}

	id, err := uuid.Parse(user_id)
	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid user id", "Details", map[string]any{
			"Location": "GetUserDetails",
			"UserId":   user_id,
		})
	}

	userRow, err := h.DB.GetUserDetails(ctx, id)

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occured:", "db_error", msg, "UserId", id)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}
	cache.UserDetailsCache.Set(cacheKey, userRow, ttlcache.DefaultTTL)
	return utils.SuccessResponse(c, 200, "User Details successfully retrieved", userRow, nil)
}

func (h *Handler) GetAllUsers(c echo.Context) error {
	ctx := c.Request().Context()

	users, err := h.DB.GetAllUsers(ctx)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to get all users", "db_error", msg)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	return utils.SuccessResponse(c, 200, "Users successfully retrieved", users, nil)
}

func (h *Handler) BlacklistUser(c echo.Context) error {
	ctx := c.Request().Context()
	userId := c.Param("id")
	if userId == "" {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", nil)
	}

	id, err := uuid.Parse(userId)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
	}

	user, err := h.DB.BlacklistUser(ctx, id)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to blacklist user", "db_error", msg, "user_id", id)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	cacheKey := utils.UserDetailkey(userId)
	cache.UserDetailsCache.Delete(cacheKey)

	h.Logger.InfoContext(ctx, "User successfully blacklisted", "user_id", id)
	return utils.SuccessResponse(c, 200, "User successfully blacklisted", user, nil)
}

func (h *Handler) UnblacklistUser(c echo.Context) error {
	ctx := c.Request().Context()
	userId := c.Param("id")
	if userId == "" {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", nil)
	}

	id, err := uuid.Parse(userId)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
	}

	user, err := h.DB.UnblacklistUser(ctx, id)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to unblacklist user", "db_error", msg, "user_id", id)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	cacheKey := utils.UserDetailkey(userId)
	cache.UserDetailsCache.Delete(cacheKey)

	h.Logger.InfoContext(ctx, "User successfully unblacklisted", "user_id", id)
	return utils.SuccessResponse(c, 200, "User successfully unblacklisted", user, nil)
}

func (h *Handler) RemoveAdmin(c echo.Context) error {
	ctx := c.Request().Context()
	userId := c.Param("id")
	if userId == "" {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", nil)
	}

	id, err := uuid.Parse(userId)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
	}

	adminClaims, ok := c.Get("user").(*auth.Claims)
	if !ok || (adminClaims.Email != "bizpapertrail@gmail.com" && adminClaims.Email != "fortunateomonuwa@outlook.com") {
		return utils.ErrorResponse(c, http.StatusForbidden, "Only super admins can remove admin privileges", nil)
	}

	user, err := h.DB.SetAdminStatus(ctx, database.SetAdminStatusParams{
		ID:      id,
		IsAdmin: false,
	})
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to remove admin status", "db_error", msg, "user_id", id)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	cacheKey := utils.UserDetailkey(userId)
	cache.UserDetailsCache.Delete(cacheKey)

	h.Logger.InfoContext(ctx, "Admin status successfully removed", "user_id", id)
	return utils.SuccessResponse(c, 200, "Admin status successfully removed", user, nil)
}

type UpdateProfileParam struct {
	Name                      *string `json:"name"`
	BusinessName              *string `json:"business_name"`
	PhoneNumber               *string `json:"phone_number"`
	AllowDeleteInvoiceReceipt *bool   `json:"allow_delete_invoice_receipt"`
}

func (h *Handler) UpdateProfile(c echo.Context) error {
	ctx := c.Request().Context()
	userIdStr, ok := c.Get(utils.UserIdKey).(string)
	if !ok || userIdStr == "" {
		return utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", nil)
	}

	userId, err := uuid.Parse(userIdStr)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
	}

	var params UpdateProfileParam
	if err := c.Bind(&params); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid json body param", nil)
	}

	arg := database.UpdateUserParams{
		ID: userId,
	}
	if params.Name != nil {
		arg.Name = *params.Name
	}
	if params.PhoneNumber != nil {
		arg.PhoneNumber = *params.PhoneNumber
	}
	if params.AllowDeleteInvoiceReceipt != nil {
		arg.AllowDeleteInvoiceReceipt = pgtype.Bool{Bool: *params.AllowDeleteInvoiceReceipt, Valid: true}
	}

	user, err := h.DB.UpdateUser(ctx, arg)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to update user profile", "db_error", msg, "user_id", userId)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	cacheKey := utils.UserDetailkey(userId.String())
	cache.UserDetailsCache.Delete(cacheKey)

	businessCacheKey := fmt.Sprintf("User::%v::business_name", userId.String())
	cache.StringCache.Delete(businessCacheKey)

	return utils.SuccessResponse(c, 200, "Profile updated successfully", user, nil)
}

func (h *Handler) DeleteAccount(c echo.Context) error {
	ctx := c.Request().Context()
	userIdStr, ok := c.Get(utils.UserIdKey).(string)
	if !ok || userIdStr == "" {
		return utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", nil)
	}

	userId, err := uuid.Parse(userIdStr)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
	}

	err = h.DB.DeleteUser(ctx, userId)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to delete user account", "db_error", msg, "user_id", userId)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	cacheKey := utils.UserDetailkey(userId.String())
	cache.UserDetailsCache.Delete(cacheKey)

	h.Logger.InfoContext(ctx, "Account deleted successfully", "user_id", userId)
	return utils.SuccessResponse(c, 200, "Account deleted successfully", nil, nil)
}

func (h *Handler) AddLogoUrl(c echo.Context) error {
	ctx := c.Request().Context()
	handler := "AddLogoUrl"
	userIdStr, ok := c.Get(utils.UserIdKey).(string)
	if !ok || userIdStr == "" {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to get user id", "handler", handler)
		return utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", nil)
	}

	userId, err := uuid.Parse(userIdStr)
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to parse user id", "handler", handler, "error", err)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
	}

	var params struct {
		LogoUrl string `json:"logo_url"`
	}

	if err := c.Bind(&params); err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to parse json body param", "handler", handler, "error", err)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid json body param", nil)
	}

	premium, err := h.DB.CheckPremiumStatus(ctx, userId)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to check premium status", "db_error", msg, "user_id", userId)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	if !premium {
		h.Logger.WarnContext(ctx, "[WARN]: Attempt to upload logo by non premium user", "user_id", userId)
		return utils.ErrorResponse(c, http.StatusForbidden, "This is a premium feature meant for only pro users, kindly upgrade to premium", nil)
	}

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to parse business id", "handler", handler, "error", err)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid business ID format", nil)
	}

	url, err := h.DB.AddLogoUrl(ctx, database.AddLogoUrlParams{
		ID:      business_id,
		UserID:  userId,
		LogoUrl: params.LogoUrl,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to add logo URL", "db_error", msg, "user_id", userId)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	cacheKey := utils.UserDetailkey(userId.String())
	cache.UserDetailsCache.Delete(cacheKey)

	h.Logger.InfoContext(ctx, "Logo URL added successfully", "user_id", userId)
	return utils.SuccessResponse(c, 200, "Logo URL added successfully", url, nil)
}

func (h *Handler) RemoveLogoUrl(c echo.Context) error {
	ctx := c.Request().Context()
	handler := "RemoveLogoUrl"
	userIdStr, ok := c.Get(utils.UserIdKey).(string)
	if !ok || userIdStr == "" {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to get user id", "handler", handler)
		return utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", nil)
	}

	userId, err := uuid.Parse(userIdStr)
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to parse user id", "handler", handler, "error", err)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
	}

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to parse business id", "handler", handler, "error", err)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid business ID format", nil)
	}
	err = h.DB.RemoveLogoUrl(ctx, database.RemoveLogoUrlParams{
		UserID: userId,
		ID:     business_id,
	})
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to remove logo URL", "db_error", msg, "user_id", userId)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	cacheKey := utils.UserDetailkey(userId.String())
	cache.UserDetailsCache.Delete(cacheKey)

	return utils.SuccessResponse(c, 200, "Logo URL removed successfully", nil, nil)
}

func (h *Handler) GetLogoUrl(c echo.Context) error {
	ctx := c.Request().Context()
	handler := "GetLogoUrl"
	userIdStr, ok := c.Get(utils.UserIdKey).(string)
	if !ok || userIdStr == "" {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to get user id", "handler", handler)
		return utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", nil)
	}

	userId, err := uuid.Parse(userIdStr)
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to parse user id", "handler", handler, "error", err)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
	}

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to parse business id", "handler", handler, "error", err)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid business ID format", nil)
	}
	url, err := h.DB.GetLogoUrl(ctx, database.GetLogoUrlParams{
		ID:     business_id,
		UserID: userId,
	})
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to get logo URL", "db_error", msg, "user_id", userId)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	h.Logger.InfoContext(ctx, "Logo URL retrieved successfully", "user_id", userId)
	return utils.SuccessResponse(c, 200, "Logo URL retrieved successfully", url, nil)
}
