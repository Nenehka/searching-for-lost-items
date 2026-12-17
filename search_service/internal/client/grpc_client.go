package client

import (
	"context"
	pb "searching-for-lost-items/api/proto"
	"searching-for-lost-items/search_service/internal/domain"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type ClassifiedsClient struct {
	client pb.ClassifiedsServiceClient
}

func NewClassifiedsClient(addr string) (*ClassifiedsClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &ClassifiedsClient{client: pb.NewClassifiedsServiceClient(conn)}, nil
}

// Запрос актуальных данных объявления через gRPC
func (c *ClassifiedsClient) GetAnnouncement(ctx context.Context, id string) (*domain.ItemPayload, error) {
	resp, err := c.client.GetAnnouncement(ctx, &pb.GetAnnouncementRequest{Id: id})
	if err != nil {
		return nil, err
	}

	item := resp.GetAnnouncement()
	return &domain.ItemPayload{
		ID:          item.GetId(),
		Title:       item.GetTitle(),
		Description: item.GetDescription(),
		Category:    item.GetCategory(),
		Type:        item.GetType().String(),
		Location:    item.GetLocation(),
	}, nil
}
