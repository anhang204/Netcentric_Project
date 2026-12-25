// [LUỒNG DEMO 2, 3, 4 & 6 - LỚP ADAPTER gRPC TỪ BACKEND GỌI SANG CATALOG]
// Được các handler Gin (discovery, library, releases) dùng để gọi tiến trình cmd/catalog qua gRPC.
// Nhiệm vụ: kết nối lười (lazy dial), ép deadline trên từng RPC (mặc định 2s), và chuyển mã lỗi gRPC
// sang lỗi miền contract.Err* để các tầng HTTP/Library không bị phụ thuộc trực tiếp vào grpc-go.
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
	// grpc.NewClient kết nối lười (ở trạng thái IDLE đến RPC đầu tiên nên backend start trước catalog vẫn chạy được).
	// Dùng insecure.NewCredentials() vì Catalog chỉ chạy trên loopback 127.0.0.1:9092 cùng máy backend (tách máy sẽ bật mTLS).
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("connect to catalog: %w", err)
	}
	return &Client{conn: conn, rpc: catalogpb.NewCatalogServiceClient(conn), timeout: timeout}, nil
}

func (c *Client) Close() error { return c.conn.Close() }

// SearchManga gắn timeout (mặc định 2s) vào context để request HTTP không bao giờ treo vô hạn nếu Catalog bị đơ.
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

// GetManga lấy chi tiết truyện hoặc kiểm tra giới hạn chapter với deadline có chặn trên.
func (c *Client) GetManga(ctx context.Context, id string) (contract.Manga, error) {
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	item, err := c.rpc.GetManga(callCtx, &catalogpb.GetMangaRequest{Id: id})
	if err != nil {
		return contract.Manga{}, mapError(err)
	}
	return fromProto(item), nil
}

// UpdateChapters kiểm tra tràn số int32 trước khi ép kiểu Go int (64-bit) sang Protobuf int32.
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

// mapError dịch mã lỗi gRPC sang lỗi miền dùng chung:
//   - InvalidArgument -> ErrInvalidCatalogInput (HTTP 400)
//   - NotFound        -> ErrMangaNotFound       (HTTP 404)
//   - Unavailable / DeadlineExceeded / khác -> ErrCatalogUnavailable (HTTP 503)
// Lưu ý giải thích demo: khi tắt cmd/catalog, OS trả TCP RST ngay (~3ms Unavailable -> fail-fast);
// còn khi cmd/catalog bị treo (hang), context.WithTimeout cắt đúng mốc 2s (DeadlineExceeded).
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
