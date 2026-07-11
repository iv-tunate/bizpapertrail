package handlers

import (
	"net/http"

	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/cache"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/jellydator/ttlcache/v3"
	"github.com/labstack/echo"
)

func (h *Handler) GetPlans(e echo.Context) error {
    handler := "GetPlans"
    ctx := e.Request().Context()

    var plans []database.SubscriptionPlan 

    plansCache := cache.PlansCache.Get("subscription_plans")
    if plansCache != nil {
        plans = plansCache.Value()
    }

    if len(plans) == 0 {
        var err error
        plans, err = h.DB.GetPlans(ctx)
        if err != nil {
            statusCode, _ := utils.ParseDbError(err)
            h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while trying to fetch pricing plans:", "Error:", err, "Location:", handler)
            return utils.ErrorResponse(e, statusCode, "An error occured while trying to fetch pricing plans", http.StatusText(statusCode))
        }
        
        cache.PlansCache.Set("subscription_plans", plans, ttlcache.DefaultTTL)
    }

    return utils.SuccessResponse(e, http.StatusOK, "Operation Successful", plans, nil)
}