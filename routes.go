package main

import (
	"github.com/iv-tunate/bizpapertrail/handlers"
	middlewares "github.com/iv-tunate/bizpapertrail/internal/middleware"
	"github.com/labstack/echo"
	middleware "github.com/labstack/echo/middleware"
)

func registerRoutes(e *echo.Echo, h *handlers.Handler) {
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"http://localhost:3000", "https://bizpapertrail.netlify.app"},
		AllowHeaders:     []string{"Content-Type", "Authorization", "Accept", "ngrok-skip-browser-warning"},
		AllowMethods:     []string{"GET", "PUT", "POST", "DELETE", "OPTIONS"},
		AllowCredentials: false,
		MaxAge:           300,
		ExposeHeaders:    []string{"Link"},
	}))

	e.Use(middlewares.RecoverMiddleware)
	e.GET("/health", h.CheckServerStatus)
	e.GET("/public/invoice/:id", h.GetInvoiceByIdPublic)
	e.GET("/subscription-plans", h.GetPlans)

	api := e.Group("/api")
	public := api.Group("/account")
	public.POST("/register", h.RegisterUser)
	public.PUT("/verify", h.VerifyUser)
	public.POST("/login", h.Login)
	public.POST("/verification_token", h.RequestVerificationToken)
	public.POST("/reset_password", h.ResetPassword)
	public.GET("/policies", h.GetAllPolicies)
	public.GET("/policy/:id", h.GetPolicyById)

	wehooks := e.Group("/webhooks")
	wehooks.POST("/paystack", h.PaystackSubscriptionWebhookHandler)

	protected := api.Group("")
	protected.Use(middlewares.JWTMiddleware)

	auth := protected.Group("/auth")
	auth.POST("/refresh", h.RefreshJwtToken)
	auth.POST("/logout", h.Logout)

	user := protected.Group("/user")
	user.POST("/policies/:id", h.AddUserPolicies)
	user.GET("/policies/:id", h.GetUserPolicies)
	user.PUT("/policies/:id", h.RemovePolicy)
	user.PUT("/profile", h.UpdateProfile)
	user.DELETE("/account", h.DeleteAccount)
	user.PUT("/logo", h.AddLogoUrl)
	user.PUT("/logo/:business_id", h.AddLogoUrl)
	user.POST("/logo", h.AddLogoUrl)
	user.POST("/logo/:business_id", h.AddLogoUrl)
	user.DELETE("/logo", h.RemoveLogoUrl)
	user.DELETE("/logo/:business_id", h.RemoveLogoUrl)
	user.GET("/logo", h.GetLogoUrl)
	user.GET("/logo/:business_id", h.GetLogoUrl)
	user.GET("/payment-details", h.GetUserPaymentDetails)
	user.GET("/payment-detail/:id", h.GetPaymentDetailsById)
	user.GET("/subscription", h.GetUserSubscription)
	user.GET("/active-subscription", h.GetActiveSubscription)
	user.GET("/:id", h.GetUserDetails)

	invoice := protected.Group("/invoice")
	invoice.POST("", h.CreateInvoice)
	invoice.PUT("/:id", h.UpdateInvoice)
	invoice.GET("", h.GetUserInvoices)
	invoice.GET("/:id", h.GetInvoiceById)
	invoice.GET("/archived", h.GetArchivedUserInvoices)
	invoice.PUT("/status/:id", h.UpdateInvoiceStatus)
	invoice.PUT("/archive/:id", h.ArchiveInvoice)
	invoice.PUT("/unarchive/:id", h.UnArchiveInvoice)
	invoice.DELETE("/:id", h.DeleteInvoice)
	invoice.POST("/send-due-date-reminder/:id", h.SendDueDateReminder)

	receipt := protected.Group("/receipt")
	receipt.POST("", h.GenerateReceipt)
	receipt.PUT("/:id", h.UpdateReceipt)
	receipt.GET("/archived", h.GetArchivedUserReceipts)
	receipt.GET("", h.GetUserReceipts)
	receipt.GET("/:id", h.GetReceiptById)
	receipt.DELETE("/:id", h.DeleteReceipt)
	receipt.PUT("/archive/:id", h.ArchiveReceipt)
	receipt.PUT("/unarchive/:id", h.UnArchiveReceipt)

	subscription := protected.Group("/subscription")
	subscription.POST("/initiate", h.InitiateSubscriptionOnPaystack)

	business := protected.Group("/business")
	business.GET("/accounts", h.GetUserBusinesses)
	business.GET("/account/:business_id", h.GetBusinessAccount)
	business.GET("/custom-policies/:business_id", h.GetCustomPolicies)
	business.GET("/inventory/:business_id", h.GetInventoryItems)

	premiumBusiness := business.Group("")
	premiumBusiness.Use(middlewares.PremiumMiddleware(h))
	premiumBusiness.POST("", h.AddBusinessAccount)
	premiumBusiness.PUT("/:business_id", h.UpdateBusinessAccount)
	premiumBusiness.DELETE("/:business_id", h.DeleteBusinessAccount)

	inventory := premiumBusiness.Group("/inventory")
	inventory.POST("/:business_id", h.AddItemToInventory)
	inventory.GET("/:business_id/:item_id", h.GetInventoryItemById)
	inventory.PUT("/:business_id", h.UpdateInventoryItem)
	inventory.DELETE("/:business_id", h.RemoveInventoryItem)

	customPolicies := premiumBusiness.Group("/custom-policies")
	customPolicies.POST("/:business_id", h.AddCustomPolicy)
	customPolicies.GET("/:business_id/:id", h.GetCustomPolicyById)
	customPolicies.PUT("/:business_id/:id", h.UpdateCustomPolicy)
	customPolicies.DELETE("/:business_id/:id", h.DeleteCustomPolicy)

	admin := protected.Group("/admin")
	admin.Use(middlewares.AdminMiddleWare)
	admin.POST("", h.RegisterAdmin)
	admin.GET("/users", h.GetAllUsers)
	admin.PUT("/users/:id/blacklist", h.BlacklistUser)
	admin.PUT("/users/:id/unblacklist", h.UnblacklistUser)
	admin.PUT("/users/:id/remove-admin", h.RemoveAdmin)
	admin.POST("/policies", h.AddPolicies)
	admin.DELETE("/policy/:id", h.DeletePolicy)
	admin.PUT("/policy/:id", h.UpdatePolicy)
	admin.GET("/users/:id/subscription", h.AdminGetUserSubscription)
	admin.GET("/users/:id/payment-details", h.AdminGetUserPaymentDetails)
	admin.POST("/payments/:reference/verify", h.AdminVerifyPaystackPayment)

}
