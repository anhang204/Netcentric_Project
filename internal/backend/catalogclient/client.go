package catalogclient

import (
	"context"
	"fmt"
	"time"

	"github.com/anhang204/Netcentric_Project/gen/catalogpb"
	"github.com/anhang204/Netcentric_Project/internal/contract"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type Client struct {
	conn    *grpc.ClientConn
	rpc     catalogpb.CatalogServiceClient
	timeout time.Duration
}

func New(address string, timeout time.Duration) (*Client, error) {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("connect to catalog: %w", err)
	}
	return &Client{conn: conn, rpc: catalogpb.NewCatalogServiceClient(conn), timeout: timeout}, nil
}

func (c *Client) Close() error { return c.conn.Close() }

func (c *Client) SearchManga(ctx context.Context, query string) ([]contract.Manga, error) {
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	response, err := c.rpc.SearchManga(callCtx, &catalogpb.SearchMangaRequest{Query: query})
	if err != nil {
		return nil, mapError(err)
	}
	items := make([]contract.Manga, 0, len(response.Items))
	for _, item := range response.Items {
		items = append(items, fromProto(item))
	}
	return items, nil
}

func (c *Client) GetManga(ctx context.Context, id string) (contract.Manga, error) {
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	item, err := c.rpc.GetManga(callCtx, &catalogpb.GetMangaRequest{Id: id})
	if err != nil {
		return contract.Manga{}, mapError(err)
	}
	return fromProto(item), nil
}

func (c *Client) UpdateChapters(ctx context.Context, id string, total int) (contract.Manga, error) {
	if total < 0 || int64(total) > int64(^uint32(0)>>1) {
		return contract.Manga{}, contract.ErrInvalidCatalogInput
	}
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	item, err := c.rpc.UpdateChapters(callCtx, &catalogpb.UpdateChaptersRequest{Id: id, TotalChapters: int32(total)})
	if err != nil {
		return contract.Manga{}, mapError(err)
	}
	return fromProto(item), nil
}

func fromProto(item *catalogpb.Manga) contract.Manga {
	if item == nil {
		return contract.Manga{}
	}
	return contract.Manga{
		ID: item.Id, Title: item.Title, Author: item.Author, Genres: item.Genres,
		Status: item.Status, TotalChapters: int(item.TotalChapters), Description: item.Description,
	}
}

func mapError(err error) error {
	switch status.Code(err) {
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", contract.ErrInvalidCatalogInput, status.Convert(err).Message())
	case codes.NotFound:
		return fmt.Errorf("%w: %s", contract.ErrMangaNotFound, status.Convert(err).Message())
	default:
		return fmt.Errorf("%w: %v", contract.ErrCatalogUnavailable, err)
	}
}
