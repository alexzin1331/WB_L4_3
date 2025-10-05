package main

import (
	_ "WB_L2_17/docs"
	"WB_L2_17/internal/service"
	"WB_L2_17/internal/storage"
	"WB_L2_17/models"
	"context"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	configPath = "config.yaml"
)

// @title Calendar Events API
// @version 1.0
// @description HTTP API для управления событиями календаря с поддержкой уведомлений

// @contact.name API Support
// @contact.url http://localhost:8080/swagger/index.html
// @contact.email support@calendar.com

// @host localhost:8080
// @BasePath /
// @schemes http

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

// @tag.name events
// @tag.description Операции с событиями календаря
// @tag.name health
// @tag.description Проверка состояния сервиса
func main() {
	// set logs
	logFile, err := os.OpenFile("/var/log/calendar/calendar.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()

	// write logs to file and stdout
	log.SetOutput(io.MultiWriter(os.Stdout, logFile))

	// init config
	cfg := models.MustLoad(configPath)

	// init storage
	store, err := storage.NewStorage(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to init storage: %v", err)
	}

	// start periodic cleanup (every 5 minutes, keep 30 days)
	cleanupCtx, cleanupCancel := context.WithCancel(context.Background())
	defer cleanupCancel()
	store.StartCleanup(cleanupCtx, 5*time.Minute, 30)

	// init notifications and start scheduler
	notif := storage.NewNotificationStorage(100)
	notifStop := make(chan struct{})
	defer close(notifStop)
	notif.Start(notifStop)

	// init router
	handler := service.NewRouter(notif, store)

	log.Printf("Starting server on %s", cfg.Host)
	log.Fatal(http.ListenAndServe(cfg.Host, handler))
}