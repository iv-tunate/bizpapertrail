package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/handlers"
	bgworker "github.com/iv-tunate/bizpapertrail/internal/bg_worker"
	"github.com/iv-tunate/bizpapertrail/internal/cache"
	"github.com/iv-tunate/bizpapertrail/internal/utils/mailer"
	"github.com/iv-tunate/bizpapertrail/internal/utils/paddle"
	"github.com/iv-tunate/bizpapertrail/internal/utils/subscription"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/labstack/echo"
)

func main() {
	godotenv.Load(".env")

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	env := os.Getenv("ENV")
	slog.SetDefault(logger)

	port := os.Getenv("PORT")
	if port == "" {
		log.Fatal("[FATAL ERROR] PORT env variable not set")
	}

	db_url := os.Getenv("DB_URL")
	if db_url == "" {
		log.Fatal("[FATAL ERROR] Database url env variable not set")
	}
	ctx := context.Background()
	conn_pool, err := pgxpool.New(ctx, db_url)

	if err != nil {
		log.Fatalf("[FATAL ERROR] Failure to open database connection... ERROR DETAILS: %v", err)
	}
	defer conn_pool.Close()

	db_queries := database.New(conn_pool)

	appMailer, err := mailer.NewMailer()
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize mailer configuration: %v", err)
	}

	subscriptionService, err := subscription.NewPaystackService()
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize Paystack configuration: %v", err)
	}

	paddleService, err := paddle.New()
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize Paddle configuration: %v", err)
	}

	h := handlers.NEW(db_queries, conn_pool, logger, appMailer, subscriptionService, paddleService)

	bgworker.StartBackgroundJob(h, ctx)

	e := echo.New()
	server := &http.Server{
		Handler:      e,
		Addr:         ":" + port,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	cache.InitializeCache()
	defer cache.StopCache()
	registerRoutes(e, h)

	//------------------------------------------------------------------------------------
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-shutdown
		log.Println("Shutdown signal received")

		ctx, cancel := context.WithTimeout(ctx, 7*time.Second)
		defer cancel()

		if err = server.Shutdown(ctx); err != nil {
			log.Fatalf("[FATAL ERROR]: Server forcefully shutdown: %v", err)
		}
	}()
	log.Printf("starting up bizpapertrail server on PORT:%v \n\n", port)
	slog.InfoContext(ctx, "bizpapertrail running", "Environment", env)
	if err = server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("[FATAL ERROR] :Server crashed%v", err)
	}
	log.Println("Gracefully Shutting down bizpapertrail server")
}
