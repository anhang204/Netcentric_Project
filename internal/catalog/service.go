// [LUỒNG DEMO 2, 3 & 4 - TRIỂN KHAI gRPC SERVER]
// Tiếp nhận các cuộc gọi unary Protobuf từ catalogclient của Gin, gọi xuống catalog.Store (catalog.db),
// rồi dịch lỗi lưu trữ sang mã trạng thái gRPC chuẩn (InvalidArgument, NotFound, Internal).
package catalog

import (
	"context"
	"errors"

	"github.com/anhang204/Netcentric_Project/gen/catalogpb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	catalogpb.UnimplementedCatalogServiceServer
	store *Store
}

func NewService(store *Store) *Service { return &Service{store: store} }

// SearchManga phục vụ tìm kiếm ở màn hình Discover (GET /api/manga?q=...).
func (s *Service) SearchManga(ctx context.Context, request *catalogpb.SearchMangaRequest) (*catalogpb.SearchMangaResponse, error) {
	if request == nil {
		return nil, status.Error(codes.InvalidArgument, "search request is required")
	}
	items, err := s.store.Search(ctx, request.Query)
	if err != nil {
		return nil, status.Error(codes.Internal, "catalog search failed")
	}
	response := &catalogpb.SearchMangaResponse{Items: make([]*catalogpb.Manga, 0, len(items))}
	for _, item := range items {
		response.Items = append(response.Items, toProto(item))
	}
	return response, nil
}

// GetManga phục vụ xem chi tiết truyện (GET /api/manga/:id) và kiểm tra trần chapter của Library.
func (s *Service) GetManga(ctx context.Context, request *catalogpb.GetMangaRequest) (*catalogpb.Manga, error) {
	if request == nil {
		return nil, status.Error(codes.InvalidArgument, "manga ID is required")
	}
	item, err := s.store.Get(ctx, request.Id)
	if err != nil {
		return nil, storeError(err)
	}
	return toProto(item), nil
}

// UpdateChapters xử lý lệnh phát hành chapter mới từ admin trước khi backend phát thông báo UDP.
func (s *Service) UpdateChapters(ctx context.Context, request *catalogpb.UpdateChaptersRequest) (*catalogpb.Manga, error) {
	if request == nil {
		return nil, status.Error(codes.InvalidArgument, "manga ID and chapter total are required")
	}
	item, err := s.store.UpdateChapters(ctx, request.Id, int(request.TotalChapters))
	if err != nil {
		return nil, storeError(err)
	}
	return toProto(item), nil
}

// storeError chuyển lỗi lưu trữ sang mã lỗi gRPC có kiểu rõ ràng để phía backend map sang HTTP status.
func storeError(err error) error {
	switch err {
	case ErrInvalid:
		return status.Error(codes.InvalidArgument, err.Error())
	case ErrNotFound:
		return status.Error(codes.NotFound, err.Error())
	default:
		if errors.Is(err, ErrInvalid) {
			return status.Error(codes.InvalidArgument, err.Error())
		}
		if errors.Is(err, ErrNotFound) {
			return status.Error(codes.NotFound, err.Error())
		}
		return status.Error(codes.Internal, "catalog request failed")
	}
}

func toProto(item Manga) *catalogpb.Manga {
	return &catalogpb.Manga{
		Id: item.ID, Title: item.Title, Author: item.Author, Genres: item.Genres,
		Status: item.Status, TotalChapters: int32(item.TotalChapters), Description: item.Description,
	}
}
