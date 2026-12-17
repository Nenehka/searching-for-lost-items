package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"searching-for-lost-items/search_service/internal/client"
	"searching-for-lost-items/search_service/internal/config"
	"searching-for-lost-items/search_service/internal/kafka"
	"searching-for-lost-items/search_service/internal/repository"
	"searching-for-lost-items/search_service/internal/service"
	httpTransport "searching-for-lost-items/search_service/internal/transport/http"
)

func main() {
	cfg := config.LoadConfig()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Репозитории
	pgRepo, err := repository.NewPostgresRepository(cfg.PostgresURL)
	if err != nil {
		log.Fatalf("Ошибка подключения к Postgres: %v", err)
	}
	redisRepo := repository.NewRedisRepository(cfg.RedisAddr)

	// gRPC клиент к первому микросервису
	grpcClient, err := client.NewClassifiedsClient(cfg.ClassifiedsGRPC)
	if err != nil {
		log.Fatalf("Ошибка gRPC подключения: %v", err)
	}

	// Сервис матчинга
	matcherSvc := service.NewMatcherService(pgRepo, redisRepo)

	// Запуск Kafka Consumer
	consumer := kafka.NewConsumer(cfg.KafkaBrokers, grpcClient, matcherSvc)
	go consumer.Start(ctx)

	// REST API сервер
	mux := http.NewServeMux()
	httpHandler := httpTransport.NewHTTPHandler(matcherSvc)
	httpHandler.RegisterRoutes(mux)

	server := &http.Server{Addr: ":" + cfg.HTTPPort, Handler: mux}
	go func() {
		log.Printf("HTTP REST сервер search_service запущен на порту %s", cfg.HTTPPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Остановка сервиса search_service...")
	_ = server.Shutdown(context.Background())
}
