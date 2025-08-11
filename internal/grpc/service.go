package grpc

import (
	"context"

	"github.com/chenpinjung/go-grpc-rest-bench/api/proto"
	"github.com/chenpinjung/go-grpc-rest-bench/internal/app"
)

type Service struct {
	bench.UnimplementedBenchServiceServer
	pingService *app.PingService
	echoService *app.EchoService
	itemService *app.ItemService
	bulkService *app.BulkService
}

func NewService(pingService *app.PingService, echoService *app.EchoService, itemService *app.ItemService, bulkService *app.BulkService) *Service {
	return &Service{
		pingService: pingService,
		echoService: echoService,
		itemService: itemService,
		bulkService: bulkService,
	}
}

func (s *Service) Ping(ctx context.Context, req *bench.PingRequest) (*bench.PingResponse, error) {
	timestamp, message, err := s.pingService.Ping(ctx, req.Timestamp)
	if err != nil {
		return nil, err
	}

	return &bench.PingResponse{
		Timestamp: timestamp,
		Message:   message,
	}, nil
}

func (s *Service) Echo(ctx context.Context, req *bench.EchoRequest) (*bench.EchoResponse, error) {
	echoData := app.EchoData{
		Message: req.Message,
		Number:  req.Number,
		Items:   req.Items,
	}

	result, err := s.echoService.Echo(ctx, echoData)
	if err != nil {
		return nil, err
	}

	return &bench.EchoResponse{
		Message: result.Message,
		Number:  result.Number,
		Items:   result.Items,
	}, nil
}

func (s *Service) CreateItem(ctx context.Context, req *bench.CreateItemRequest) (*bench.Item, error) {
	item, err := s.itemService.CreateItem(ctx, req.Name, req.Description, req.Price)
	if err != nil {
		return nil, err
	}

	return &bench.Item{
		Id:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		Price:       item.Price,
		CreatedAt:   item.CreatedAt.Unix(),
		UpdatedAt:   item.UpdatedAt.Unix(),
	}, nil
}

func (s *Service) GetItem(ctx context.Context, req *bench.GetItemRequest) (*bench.Item, error) {
	item, err := s.itemService.GetItem(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &bench.Item{
		Id:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		Price:       item.Price,
		CreatedAt:   item.CreatedAt.Unix(),
		UpdatedAt:   item.UpdatedAt.Unix(),
	}, nil
}

func (s *Service) UpdateItem(ctx context.Context, req *bench.UpdateItemRequest) (*bench.Item, error) {
	item, err := s.itemService.UpdateItem(ctx, req.Id, req.Name, req.Description, req.Price)
	if err != nil {
		return nil, err
	}

	return &bench.Item{
		Id:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		Price:       item.Price,
		CreatedAt:   item.CreatedAt.Unix(),
		UpdatedAt:   item.UpdatedAt.Unix(),
	}, nil
}

func (s *Service) DeleteItem(ctx context.Context, req *bench.DeleteItemRequest) (*bench.Empty, error) {
	err := s.itemService.DeleteItem(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &bench.Empty{}, nil
}

func (s *Service) ListItems(ctx context.Context, req *bench.ListItemsRequest) (*bench.ListItemsResponse, error) {
	items, totalCount, err := s.itemService.ListItems(ctx, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, err
	}

	protoItems := make([]*bench.Item, len(items))
	for i, item := range items {
		protoItems[i] = &bench.Item{
			Id:          item.ID,
			Name:        item.Name,
			Description: item.Description,
			Price:       item.Price,
			CreatedAt:   item.CreatedAt.Unix(),
			UpdatedAt:   item.UpdatedAt.Unix(),
		}
	}

	return &bench.ListItemsResponse{
		Items:      protoItems,
		TotalCount: int32(totalCount),
		Page:       req.Page,
		PageSize:   req.PageSize,
	}, nil
}

func (s *Service) ProcessBulk(ctx context.Context, req *bench.BulkRequest) (*bench.BulkResponse, error) {
	// Convert gRPC request to app request
	appReq := app.BulkRequest{
		Data:      req.Data,
		Count:     req.Count,
		Operation: req.Operation,
	}

	result, err := s.bulkService.ProcessBulk(ctx, appReq)
	if err != nil {
		return nil, err
	}

	return &bench.BulkResponse{
		Processed:      result.Processed,
		Size:           result.Size,
		Checksum:       result.Checksum,
		ProcessingTimeMs: result.ProcessingTime,
	}, nil
}