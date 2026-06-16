package main

import (
	"github.com/iv-tunate/bizpapertrail/handlers"
	middlewares "github.com/iv-tunate/bizpapertrail/internal/middleware"
	"github.com/labstack/echo"
	 middleware "github.com/labstack/echo/middleware"
)

func registerRoutes(e *echo.Echo, h *handlers.Handler) {
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"http://localhost:3000"},
		AllowHeaders: []string{"Content-Type", "Authorization", "Accept", "ngrok-skip-browser-warning"},
		AllowMethods: []string{"GET", "PUT", "POST", "DELETE", "OPTIONS"},
		AllowCredentials: false,
		MaxAge: 300,
		ExposeHeaders: []string{"Link"},
	}))

	e.Use(middleware.Recover())
	api := e.Group("/api")
	
	
	public := api.Group("/account")
	public.POST("/register", h.RegisterUser)
	public.PUT("/verify", h.VerifyUser)
	public.POST("/login", h.Login)
	public.POST("/verification_token", h.RequestVerificationToken)
	public.POST("/reset_password", h.ResetPassword)
	public.GET("/policies", h.GetAllPolicies)
	public.GET("/policy/:id", h.GetPolicyById)

	protected := api.Group("")
	protected.Use(middlewares.JWTMiddleware)
	
	auth := protected.Group("/auth")
	auth.POST("/refresh", h.RefreshJwtToken)
	auth.POST("/logout", h.Logout)
	
	user := protected.Group("/user")
	user.GET("/:id", h.GetUserDetails)
	user.POST("/policies/:id", h.AddUserPolicies)
	user.GET("/policies/:id", h.GetUserPolicies)
	user.PUT("/policies/:id", h.RemovePolicy)

	admin := protected.Group("/admin")
	admin.Use(middlewares.AdminMiddleWare)
	admin.POST("", h.RegisterAdmin)
	admin.POST("/policies", h.AddPolicies)
	admin.DELETE("/policy/:id", h.DeletePolicy)
	admin.PUT("/policy/:id", h.UpdatePolicy)

}