package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	pb "searching-for-lost-items/api/proto"
	"searching-for-lost-items/classifieds_service/internal/config"
	"searching-for-lost-items/classifieds_service/internal/outbox"
	"searching-for-lost-items/classifieds_service/internal/repository"
	"searching-for-lost-items/classifieds_service/internal/service"
	grpcTransport "searching-for-lost-items/classifieds_service/internal/transport/grpc"
	httpTransport "searching-for-lost-items/classifieds_service/internal/transport/http"

	"google.golang.org/grpc"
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

	// Бизнес-логика
	classifiedsSvc := service.NewClassifiedsService(pgRepo, redisRepo)

	// Запуск Outbox воркера для отправки в Kafka
	outboxWorker := outbox.NewOutboxWorker(pgRepo, cfg.KafkaBrokers)
	go outboxWorker.Start(ctx)

	// Запуск gRPC сервера
	go func() {
		lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
		if err != nil {
			log.Fatalf("Не удалось запустить gRPC порт: %v", err)
		}
		grpcServer := grpc.NewServer()
		pb.RegisterClassifiedsServiceServer(grpcServer, grpcTransport.NewClassifiedsGRPCServer(classifiedsSvc))
		log.Printf("gRPC сервер classifieds запущен на порту %s", cfg.GRPCPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("gRPC error: %v", err)
		}
	}()

	// Запуск REST HTTP сервера
	mux := http.NewServeMux()
	httpHandler := httpTransport.NewHTTPHandler(classifiedsSvc)
	httpHandler.RegisterRoutes(mux)

	server := &http.Server{Addr: ":" + cfg.HTTPPort, Handler: mux}
	go func() {
		log.Printf("HTTP REST сервер classifieds запущен на порту %s", cfg.HTTPPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Остановка сервиса classifieds...")
	_ = server.Shutdown(context.Background())
}
