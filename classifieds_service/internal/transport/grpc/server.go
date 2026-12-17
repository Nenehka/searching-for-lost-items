package grpc

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "searching-for-lost-items/api/proto"
	"searching-for-lost-items/classifieds_service/internal/domain"
	"searching-for-lost-items/classifieds_service/internal/service"
)

type ClassifiedsGRPCServer struct {
	pb.UnimplementedClassifiedsServiceServer
	service *service.ClassifiedsService
}

func NewClassifiedsGRPCServer(svc *service.ClassifiedsService) *ClassifiedsGRPCServer {
	return &ClassifiedsGRPCServer{service: svc}
}

func (s *ClassifiedsGRPCServer) GetAnnouncement(ctx context.Context, req *pb.GetAnnouncementRequest) (*pb.GetAnnouncementResponse, error) {
	if req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	item, err := s.service.GetAnnouncement(ctx, req.GetId())
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "announcement not found")
		}
		return nil, status.Error(codes.Internal, "internal server error")
	}

	return &pb.GetAnnouncementResponse{
		Announcement: &pb.Announcement{
			Id:          item.ID,
			Title:       item.Title,
			Description: item.Description,
			Category:    item.Category,
			Type:        mapAnnouncementType(item.Type),
			Location:    item.Location,
			Status:      item.Status,
			CreatedAt:   timestamppb.New(item.CreatedAt),
		},
	}, nil
}

func mapAnnouncementType(t string) pb.AnnouncementType {
	switch t {
	case "lost":
		return pb.AnnouncementType_ANNOUNCEMENT_TYPE_LOST
	case "found":
		return pb.AnnouncementType_ANNOUNCEMENT_TYPE_FOUND
	default:
		return pb.AnnouncementType_ANNOUNCEMENT_TYPE_UNSPECIFIED
	}
}
