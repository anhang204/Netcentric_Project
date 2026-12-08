package catalogclient

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/anhang204/Netcentric_Project/gen/catalogpb"
	"github.com/anhang204/Netcentric_Project/internal/contract"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeCatalog struct {
	catalogpb.UnimplementedCatalogServiceServer
}

func (fakeCatalog) SearchManga(_ context.Context, _ *catalogpb.SearchMangaRequest) (*catalogpb.SearchMangaResponse, error) {
	return &catalogpb.SearchMangaResponse{Items: []*catalogpb.Manga{{Id: "one-piece", Title: "One Piece", Genres: []string{"Adventure"}, TotalChapters: 100}}}, nil
}

func (fakeCatalog) GetManga(_ context.Context, request *catalogpb.GetMangaRequest) (*catalogpb.Manga, error) {
	if request.Id == "missing" {
		return nil, status.Error(codes.NotFound, "missing")
	}
	return &catalogpb.Manga{Id: request.Id, Title: "One Piece", TotalChapters: 100}, nil
}

func (fakeCatalog) UpdateChapters(_ context.Context, request *catalogpb.UpdateChaptersRequest) (*catalogpb.Manga, error) {
	if request.TotalChapters <= 100 {
		return nil, status.Error(codes.InvalidArgument, "not an increase")
	}
	return &catalogpb.Manga{Id: request.Id, Title: "One Piece", TotalChapters: request.TotalChapters}, nil
}

func startFake(t *testing.T) *Client {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	catalogpb.RegisterCatalogServiceServer(server, fakeCatalog{})
	go server.Serve(listener)
	t.Cleanup(func() { server.Stop(); listener.Close() })
	client, err := New(listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	return client
}

func TestCatalogGRPCClientAndErrorMapping(t *testing.T) {
	client := startFake(t)
	items, err := client.SearchManga(context.Background(), "one")
	if err != nil || len(items) != 1 || items[0].ID != "one-piece" {
		t.Fatalf("search returned %+v, %v", items, err)
	}
	item, err := client.GetManga(context.Background(), "one-piece")
	if err != nil || item.TotalChapters != 100 {
		t.Fatalf("get returned %+v, %v", item, err)
	}
	item, err = client.UpdateChapters(context.Background(), "one-piece", 101)
	if err != nil || item.TotalChapters != 101 {
		t.Fatalf("update returned %+v, %v", item, err)
	}
	if _, err := client.GetManga(context.Background(), "missing"); !errors.Is(err, contract.ErrMangaNotFound) {
		t.Fatalf("missing ID was not mapped: %v", err)
	}
	if _, err := client.UpdateChapters(context.Background(), "one-piece", 99); !errors.Is(err, contract.ErrInvalidCatalogInput) {
		t.Fatalf("invalid release was not mapped: %v", err)
	}
}
