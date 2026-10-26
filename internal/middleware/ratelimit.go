package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/labstack/echo"
)

// Each limiter counts per key inside a window; over the limit the request gets a 429
// with a Retry-After header and never reaches a handler.
var (
	ipLimiter       = utils.NewAttemptLimiter(300, time.Minute) // every route, per IP... This one sef be like wetin too much
	accountLimiter  = utils.NewAttemptLimiter(30, time.Minute)  // /api/account/*, per IP
	registerLimiter = utils.NewAttemptLimiter(3, time.Hour)     // sign ups, per IP... Realy, who signs up more than 3 times an hour from the same IP?
	codeLimiter     = utils.NewAttemptLimiter(15, time.Hour)    // emails with codes, per IP... Sending email cost money and we don't want to waste our free tier now do we?
	userLimiter     = utils.NewAttemptLimiter(600, time.Minute)
	publicLimiter   = utils.NewAttemptLimiter(60, time.Minute)
	webhookLimiter  = utils.NewAttemptLimiter(600, time.Minute) // Hopefully payment gateways work properly
)

func tooMany(c echo.Context, wait time.Duration) error {
	secs := int(wait.Seconds()) + 1
	c.Response().Header().Set("Retry-After", fmt.Sprint(secs))
	return utils.ErrorResponse(c, http.StatusTooManyRequests, "Too many requests. Please try again shortly", http.StatusText(http.StatusTooManyRequests))
}

func limitByIP(l *utils.AttemptLimiter, scope string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if ok, wait := l.Allow(scope + "|" + utils.ClientIP(c)); !ok {
				return tooMany(c, wait)
			}
			return next(c)
		}
	}
}

func GlobalRateLimit() echo.MiddlewareFunc {
	limit := limitByIP(ipLimiter, "all")
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		limited := limit(next)
		return func(c echo.Context) error {
			if c.Path() == "/health" {
				return next(c)
			}
			return limited(c)
		}
	}
}

func AccountRateLimit() echo.MiddlewareFunc  { return limitByIP(accountLimiter, "account") }
func RegisterRateLimit() echo.MiddlewareFunc { return limitByIP(registerLimiter, "register") }
func CodeRateLimit() echo.MiddlewareFunc     { return limitByIP(codeLimiter, "code") }
func PublicRateLimit() echo.MiddlewareFunc   { return limitByIP(publicLimiter, "public") }
func WebhookRateLimit() echo.MiddlewareFunc  { return limitByIP(webhookLimiter, "webhook") }

func UserRateLimit() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			actor, _ := c.Get(utils.ActorIdKey).(string)
			if ok, wait := userLimiter.Allow("user|" + actor); !ok {
				return tooMany(c, wait)
			}
			return next(c)
		}
	}
}
