package main

import (
	"log"
	"net/http"
	"time"
	"wallet-service-go/internal/config"
	"wallet-service-go/internal/database"
	"wallet-service-go/internal/handler"
	"wallet-service-go/internal/repository"
	"wallet-service-go/internal/service"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.NewDB(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.DB.Close()

	repo := repository.NewWalletRepository(db.DB)
	service := service.NewWalletService(repo)
	handler := handler.NewHandler(service)

	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: handler.Routes(),
		// Ограничиваем общее время чтения HTTP-запроса, включая заголовки и тело (например, JSON в POST).
		// Защищает от Slowloris: клиент не сможет бесконечно удерживать соединение, медленно отправляя заголовки.
		ReadTimeout: 10 * time.Second,
		// Ограничиваем время отправки ответа клиенту.
		// Защищает от клиентов, которые слишком медленно читают ответ.
		WriteTimeout: 15 * time.Second,
		// Ограничиваем время простоя соединения между запросами.
		// Актуально для HTTP Keep-Alive: неиспользуемые соединения не будут бесконечно занимать ресурсы сервера.
		IdleTimeout: 60 * time.Second,
	}

	// TODO: возможно имеет смысл реализовать graceful shutdown,напримери если SIGINT (Ctrl+C) and SIGTERM (Docker stop).

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
