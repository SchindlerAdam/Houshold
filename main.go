package main

import (
	"context"
	"errors"
	"houshold/db"
	"houshold/middleware"
	"houshold/routes"
	"houshold/service"
	"houshold/utils"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Overload(); err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}
	db.InitDB()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mailer := utils.NewMailerFromEnv()

	startTrashSync(ctx)
	go service.StartDailyTrashScheduleCheck(ctx, mailer)
	startServer(ctx, stop)
}

func startServer(ctx context.Context, stop context.CancelFunc) {
	server := gin.Default()
	server.Use(middleware.CorsMiddleware())
	routes.RegisterRoutes(server)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: server,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Server failed: %v", err)
			stop()
		}
	}()

	<-ctx.Done()
	stop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown failed, forcing close: %v", err)
		_ = srv.Close()
	}

	if err := db.DB.Close(); err != nil {
		log.Printf("DB close error: %v", err)
	}
}

func startTrashSync(ctx context.Context) {
	go service.StartTrashScheduleSync(ctx)
}
