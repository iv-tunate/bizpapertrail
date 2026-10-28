package handlers

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/cache"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/iv-tunate/bizpapertrail/internal/utils/mailer"
	"github.com/labstack/echo"
	"golang.org/x/crypto/bcrypt"
)

const maxTeamPerBusiness = 3

type teamMemberResponse struct {
	ID          uuid.UUID   `json:"id"`
	Name        string      `json:"name"`
	Email       string      `json:"email"`
	Status      string      `json:"status"` // "invited" until they set their own password, then "active"
	BusinessIDs []uuid.UUID `json:"business_ids"`
	LastLoginAt *time.Time  `json:"last_login_at"`
	CreatedAt   time.Time   `json:"created_at"`
}

func (h *Handler) ownerID(c echo.Context) (uuid.UUID, error) {
	return uuid.Parse(c.Get(utils.UserIdKey).(string))
}

func (h *Handler) GetTeam(c echo.Context) error {
	handler := "GetTeam"
	ctx := c.Request().Context()

	owner, err := h.ownerID(c)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user id", err.Error())
	}

	rows, err := h.DB.ListTeamMembers(ctx, owner)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "Failed to list team members", "Handler", handler, "Error", err, "user_id", owner)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	var onlyBusiness uuid.UUID
	if raw := c.QueryParam("business_id"); raw != "" {
		if onlyBusiness, err = uuid.Parse(raw); err != nil {
			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid business id", nil)
		}
	}

	members := make([]teamMemberResponse, 0, len(rows))
	for _, r := range rows {
		if onlyBusiness != uuid.Nil && !containsID(r.BusinessIds, onlyBusiness) {
			continue
		}
		m := teamMemberResponse{
			ID: r.ID, Name: r.Name, Email: r.Email, BusinessIDs: r.BusinessIds,
			Status: utils.Tenary(r.MustResetPassword || !r.Verified, "invited", "active"),
		}
		if r.CreatedAt.Valid {
			m.CreatedAt = r.CreatedAt.Time
		}
		if r.LastLoginAt.Valid {
			t := r.LastLoginAt.Time
			m.LastLoginAt = &t
		}
		members = append(members, m)
	}

	return utils.SuccessResponse(c, 200, "Team retrieved successfully", members, map[string]any{
		"max_per_business": maxTeamPerBusiness,
	})
}

type teamCreateRequest struct {
	Name        string      `json:"name" validate:"required,min=2,max=80"`
	Email       string      `json:"email" validate:"required,email"`
	Password    string      `json:"password" validate:"required,min=8,password"`
	BusinessIDs []uuid.UUID `json:"business_ids" validate:"required,min=1,max=10,dive,required"`
}

func (h *Handler) AddTeamMember(c echo.Context) error {
	handler := "AddTeamMember"
	ctx := c.Request().Context()

	owner, err := h.ownerID(c)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user id", err.Error())
	}

	req := &teamCreateRequest{}
	if err := BindAndValidate(c, req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, utils.ValidationErrorMessage(err, "Invalid or missing team member details. Check and try again"), err)
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	businessIDs := uniqueIDs(req.BusinessIDs)

	businessNames, status, msg := h.checkTeamBusinesses(c, owner, businessIDs, uuid.Nil)
	if status != 0 {
		return utils.ErrorResponse(c, status, msg, http.StatusText(status))
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		h.Logger.ErrorContext(ctx, "Failed to hash team member password", "Handler", handler, "Error", err)
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}
	defer tx.Rollback(ctx)
	qtx := h.DB.WithTx(tx)

	member, err := qtx.CreateBusinessManager(ctx, database.CreateBusinessManagerParams{
		Name:         strings.TrimSpace(req.Name),
		Email:        email,
		Passwordhash: string(hash),
		OwnerID:      owner,
	})
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "Failed to create team member", "Handler", handler, "db_error", msg, "Error", err)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	for _, id := range businessIDs {
		if err := qtx.AttachManagerToBusiness(ctx, database.AttachManagerToBusinessParams{BusinessID: id, BusinessManagerID: member.ID}); err != nil {
			statusCode, msg := utils.ParseDbError(err)
			h.Logger.ErrorContext(ctx, "Failed to add team member to business", "Handler", handler, "Error", err, "business_id", id)
			return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	// the invitation is a courtesy: if the mail fails the member is still created
	ownerName := "Your employer"
	if row, err := h.DB.GetUserDetails(ctx, owner); err == nil && row.Name != "" {
		ownerName = row.Name
	}
	loginURL := strings.TrimRight(os.Getenv(os.Getenv("ENV")+"_FE_URL"), "/") + "/login"
	if err := h.Mailer.SendMailWithBrevo(ctx, member.Email, member.Name, "You've been added to a team on BizPaperTrail",
		mailer.TeamInviteMail(member.Name, ownerName, businessNames, loginURL)); err != nil {
		h.Logger.WarnContext(ctx, "Team invitation mail failed", "Handler", handler, "Error", err, "member_id", member.ID)
	}

	h.Logger.InfoContext(ctx, "Team member added", "Handler", handler, "user_id", owner, "member_id", member.ID, "businesses", len(businessIDs))
	return utils.SuccessResponse(c, http.StatusCreated, "Team member added", teamMemberResponse{
		ID: member.ID, Name: member.Name, Email: member.Email, Status: "invited",
		BusinessIDs: businessIDs, CreatedAt: member.CreatedAt.Time,
	}, nil)
}

type teamUpdateRequest struct {
	Name        *string      `json:"name" validate:"omitempty,min=2,max=80"`
	Password    *string      `json:"password" validate:"omitempty,min=8,password"`
	BusinessIDs *[]uuid.UUID `json:"business_ids" validate:"omitempty,min=1,max=10,dive,required"`
}

func (h *Handler) UpdateTeamMember(c echo.Context) error {
	handler := "UpdateTeamMember"
	ctx := c.Request().Context()

	owner, err := h.ownerID(c)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user id", err.Error())
	}
	memberID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid team member id", nil)
	}

	req := &teamUpdateRequest{}
	if err := BindAndValidate(c, req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, utils.ValidationErrorMessage(err, "Invalid team member details. Check and try again"), err)
	}

	member, err := h.DB.GetTeamMember(ctx, database.GetTeamMemberParams{ID: memberID, OwnerID: owner})
	if err != nil {
		return utils.ErrorResponse(c, http.StatusNotFound, "Team member not found", http.StatusText(http.StatusNotFound))
	}

	var newIDs []uuid.UUID
	var toAdd, toRemove []uuid.UUID
	if req.BusinessIDs != nil {
		newIDs = uniqueIDs(*req.BusinessIDs)
		current, err := h.DB.GetTeamMemberBusinessIDs(ctx, memberID)
		if err != nil {
			statusCode, msg := utils.ParseDbError(err)
			return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
		}
		for _, id := range newIDs {
			if !containsID(current, id) {
				toAdd = append(toAdd, id)
			}
		}
		for _, id := range current {
			if !containsID(newIDs, id) {
				toRemove = append(toRemove, id)
			}
		}
		if _, status, msg := h.checkTeamBusinesses(c, owner, toAdd, memberID); status != 0 {
			return utils.ErrorResponse(c, status, msg, http.StatusText(status))
		}
	}

	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}
	defer tx.Rollback(ctx)
	qtx := h.DB.WithTx(tx)

	if req.Name != nil {
		if err := qtx.UpdateTeamMemberName(ctx, database.UpdateTeamMemberNameParams{ID: memberID, OwnerID: owner, Name: strings.TrimSpace(*req.Name)}); err != nil {
			statusCode, msg := utils.ParseDbError(err)
			return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
		}
	}
	for _, id := range toRemove {
		if err := qtx.DetachManagerFromBusiness(ctx, database.DetachManagerFromBusinessParams{BusinessManagerID: memberID, BusinessID: id}); err != nil {
			statusCode, msg := utils.ParseDbError(err)
			return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
		}
	}
	for _, id := range toAdd {
		if err := qtx.AttachManagerToBusiness(ctx, database.AttachManagerToBusinessParams{BusinessID: id, BusinessManagerID: memberID}); err != nil {
			statusCode, msg := utils.ParseDbError(err)
			return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
		}
	}
	passwordChanged := false
	if req.Password != nil {
		hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
		}
		if err := qtx.ResetTeamMemberPassword(ctx, database.ResetTeamMemberPasswordParams{ID: memberID, OwnerID: owner, Passwordhash: string(hash)}); err != nil {
			statusCode, msg := utils.ParseDbError(err)
			return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
		}
		passwordChanged = true
	}

	if err := tx.Commit(ctx); err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	if passwordChanged {
		cache.StringCache.Delete(utils.RefreshTokenKey(memberID.String()))
	}

	h.Logger.InfoContext(ctx, "Team member updated", "Handler", handler, "user_id", owner, "member_id", member.ID)
	return utils.SuccessResponse(c, 200, "Team member updated", nil, nil)
}

func (h *Handler) RemoveTeamMember(c echo.Context) error {
	ctx := c.Request().Context()

	owner, err := h.ownerID(c)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user id", err.Error())
	}
	memberID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid team member id", nil)
	}

	if _, err := h.DB.GetTeamMember(ctx, database.GetTeamMemberParams{ID: memberID, OwnerID: owner}); err != nil {
		return utils.ErrorResponse(c, http.StatusNotFound, "Team member not found", http.StatusText(http.StatusNotFound))
	}

	if err := h.DB.DeleteTeamMember(ctx, database.DeleteTeamMemberParams{ID: memberID, OwnerID: owner}); err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "Failed to remove team member", "Handler", "RemoveTeamMember", "Error", err)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	cache.StringCache.Delete(utils.RefreshTokenKey(memberID.String()))
	h.Logger.InfoContext(ctx, "Team member removed", "Handler", "RemoveTeamMember", "user_id", owner, "member_id", memberID)
	return utils.SuccessResponse(c, 200, "Team member removed", nil, nil)
}

func (h *Handler) checkTeamBusinesses(c echo.Context, owner uuid.UUID, ids []uuid.UUID, skipMember uuid.UUID) ([]string, int, string) {
	ctx := c.Request().Context()
	names := make([]string, 0, len(ids))

	for _, id := range ids {
		business, err := h.DB.GetBusinessDetail(ctx, database.GetBusinessDetailParams{ID: id, UserID: owner})
		if err != nil {
			return nil, http.StatusNotFound, "One of the selected businesses was not found"
		}
		count, err := h.DB.CountBusinessTeam(ctx, id)
		if err != nil {
			return nil, http.StatusInternalServerError, "An internal Server Error occued...Please try again"
		}
		if count >= maxTeamPerBusiness {
			return nil, http.StatusConflict, business.BusinessName + " already has 3 team members. Remove one first"
		}
		names = append(names, business.BusinessName)
	}
	return names, 0, ""
}

func containsID(list []uuid.UUID, id uuid.UUID) bool {
	for _, v := range list {
		if v == id {
			return true
		}
	}
	return false
}

func uniqueIDs(in []uuid.UUID) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(in))
	for _, id := range in {
		if !containsID(out, id) {
			out = append(out, id)
		}
	}
	return out
}
