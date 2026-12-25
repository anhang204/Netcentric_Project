// [DEMO FLOW 2, 3 & 4 - gRPC SERVER IMPLEMENTATION]
// Receives unary Protobuf RPCs from Gin's catalogclient, delegates to catalog.Store (catalog.db),
// and translates store errors into standard gRPC status codes (InvalidArgument, NotFound, Internal).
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

// SearchManga handles Discover searches (GET /api/manga?q=...).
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

// GetManga handles Discover details (GET /api/manga/:id) and Library add/chapter-limit checks.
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

// UpdateChapters handles admin chapter releases before the backend broadcasts UDP alerts.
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

// storeError maps domain storage errors into typed gRPC status codes for the backend adapter.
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
