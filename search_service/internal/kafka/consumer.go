package kafka

import (
	"context"
	"encoding/json"
	"log"

	"searching-for-lost-items/search_service/internal/client"
	"searching-for-lost-items/search_service/internal/domain"
	"searching-for-lost-items/search_service/internal/service"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader     *kafka.Reader
	grpcClient *client.ClassifiedsClient
	matcher    *service.MatcherService
}

func NewConsumer(brokers []string, grpcClient *client.ClassifiedsClient, matcher *service.MatcherService) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    "announcements_topic",
		GroupID:  "search_group",
		MinBytes: 1,    // 10KB (10e3)
		MaxBytes: 10e6, // 10MB
	})
	return &Consumer{reader: reader, grpcClient: grpcClient, matcher: matcher}
}

func (c *Consumer) Start(ctx context.Context) {
	defer c.reader.Close()
	log.Println("[Kafka] Consumer запущен и ожидает событий...")

	for {
		select {
		case <-ctx.Done():
			return
		default:
			msg, err := c.reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Printf("[Kafka] Ошибка чтения сообщения: %v", err)
				continue
			}

			var event domain.ItemPayload
			if err := json.Unmarshal(msg.Value, &event); err != nil {
				log.Printf("[Kafka] Ошибка десериализации payload: %v", err)
				continue
			}

			log.Printf("[Kafka] Получено событие об объявлении id: %s. Запрос актуальных данных по gRPC...", event.ID)

			// Согласно схеме: Synchronous gRPC запрос за актуальными данными
			actualItem, err := c.grpcClient.GetAnnouncement(ctx, event.ID)
			if err != nil {
				log.Printf("[gRPC Client] Ошибка вызова GetAnnouncement: %v", err)
				continue
			}

			// Запуск алгоритма поиска совпадений
			matches, err := c.matcher.ProcessNewItem(ctx, actualItem)
			if err != nil {
				log.Printf("[Matcher] Ошибка поиска совпадений: %v", err)
				continue
			}

			log.Printf("[Matcher] Обработано объявление %s. Найдено совпадений: %d", actualItem.ID, len(matches))
		}
	}
}
