package outbox

import (
	"context"
	"log"
	"time"

	"searching-for-lost-items/classifieds_service/internal/repository"

	"github.com/segmentio/kafka-go"
)

type OutboxWorker struct {
	repo   *repository.PostgresRepository
	writer *kafka.Writer
}

func NewOutboxWorker(repo *repository.PostgresRepository, brokers []string) *OutboxWorker {
	writer := &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Topic:                  "announcements_topic",
		Balancer:               &kafka.LeastBytes{},
		AllowAutoTopicCreation: true, // создавать топик автоматически
	}
	return &OutboxWorker{repo: repo, writer: writer}
}

func (w *OutboxWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.writer.Close()
			return
		case <-ticker.C:
			events, err := w.repo.GetPendingEvents(ctx)
			if err != nil {
				log.Printf("[Outbox] Ошибка выборки: %v", err)
				continue
			}

			for _, e := range events {
				err := w.writer.WriteMessages(ctx, kafka.Message{
					Key:   []byte(e.ID),
					Value: []byte(e.Payload),
				})
				if err != nil {
					log.Printf("[Outbox] Ошибка отправки в Kafka: %v", err)
					continue
				}

				if err := w.repo.MarkEventProcessed(ctx, e.ID); err != nil {
					log.Printf("[Outbox] Ошибка обновления статуса: %v", err)
				} else {
					log.Printf("[Outbox] Событие %s успешно отправлено в Kafka", e.ID)
				}
			}
		}
	}
}
