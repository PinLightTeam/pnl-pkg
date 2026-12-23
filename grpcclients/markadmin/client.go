// Package markadmin — клиент CategoryAdminService mark-service.
// Ходит сюда только admin-service: он оркестрирует запросы панели.
package markadmin

import (
	"context"
	"fmt"
	"time"

	pb "github.com/PinLightTeam/pnl-proto/pkg/pb/markadmin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type Config struct {
	Address string        `yaml:"address" env:"MARK_ADMIN_ADDRESS"`
	Timeout time.Duration `yaml:"timeout" env:"MARK_ADMIN_TIMEOUT" env-default:"3s"`
}

type Client struct {
	conn *grpc.ClientConn
	api  pb.CategoryAdminServiceClient
	// Метки, категории и достопримечательности живут в одном сервисе —
	// одно соединение на всех.
	marks       pb.MarkAdminServiceClient
	attractions pb.AttractionAdminServiceClient
	timeout     time.Duration
}

func NewClient(cfg Config) (*Client, error) {
	conn, err := grpc.NewClient(cfg.Address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("could not connect to CategoryAdminService: %w", err)
	}
	return &Client{
		conn:        conn,
		api:         pb.NewCategoryAdminServiceClient(conn),
		marks:       pb.NewMarkAdminServiceClient(conn),
		attractions: pb.NewAttractionAdminServiceClient(conn),
		timeout:     cfg.Timeout,
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

// ListCategories отдаёт справочник целиком. Для подсказки в выпадающем
// списке есть SearchCategories — он не тянет всё.
func (c *Client) ListCategories(ctx context.Context) ([]Category, error) {
	return c.SearchCategories(ctx, "", 0)
}

// SearchCategories — категории по части названия, не больше limit штук.
// Пустой запрос и limit 0 равнозначны полному списку.
func (c *Client) SearchCategories(ctx context.Context, query string, limit int) ([]Category, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req := &pb.ListCategoriesRequest{}
	if query != "" {
		req.Search = &query
	}
	if limit > 0 {
		size := uint32(limit)
		req.Limit = &size
	}

	res, err := c.api.ListCategories(ctx, req)
	if err != nil {
		return nil, wrapErr(err)
	}

	items := make([]Category, 0, len(res.GetItems()))
	for _, item := range res.GetItems() {
		items = append(items, fromProto(item))
	}
	return items, nil
}

func (c *Client) GetCategory(ctx context.Context, id uint) (Category, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.api.GetCategory(ctx, &pb.GetCategoryRequest{Id: uint32(id)})
	if err != nil {
		return Category{}, wrapErr(err)
	}
	return fromProto(res), nil
}

func (c *Client) CreateCategory(ctx context.Context, name, color, icon string) (Category, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.api.CreateCategory(ctx, &pb.CreateCategoryRequest{
		CategoryName: name,
		Color:        color,
		Icon:         icon,
	})
	if err != nil {
		return Category{}, wrapErr(err)
	}
	return fromProto(res), nil
}

func (c *Client) UpdateCategory(ctx context.Context, id uint, data UpdateCategory) (Category, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.api.UpdateCategory(ctx, &pb.UpdateCategoryRequest{
		Id:           uint32(id),
		CategoryName: data.CategoryName,
		Color:        data.Color,
		Icon:         data.Icon,
		IsActive:     data.IsActive,
	})
	if err != nil {
		return Category{}, wrapErr(err)
	}
	return fromProto(res), nil
}

func (c *Client) DeleteCategory(ctx context.Context, id uint) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	if _, err := c.api.DeleteCategory(ctx, &pb.DeleteCategoryRequest{Id: uint32(id)}); err != nil {
		return wrapErr(err)
	}
	return nil
}

func fromProto(c *pb.Category) Category {
	return Category{
		ID:           uint(c.GetId()),
		CategoryName: c.GetCategoryName(),
		Color:        c.GetColor(),
		Icon:         c.GetIcon(),
		IsActive:     c.GetIsActive(),
	}
}

// wrapErr переводит коды gRPC в ошибки пакета: вызывающий код не должен
// разбирать status, чтобы отличить «не найдено» от «категория занята».
func wrapErr(err error) error {
	switch status.Code(err) {
	case codes.NotFound:
		return fmt.Errorf("%w: %s", ErrNotFound, status.Convert(err).Message())
	case codes.FailedPrecondition:
		return fmt.Errorf("%w: %s", ErrCategoryInUse, status.Convert(err).Message())
	case codes.AlreadyExists:
		return fmt.Errorf("%w: %s", ErrAlreadyExists, status.Convert(err).Message())
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalidRequest, status.Convert(err).Message())
	case codes.Unavailable, codes.DeadlineExceeded:
		return fmt.Errorf("%w: %s", ErrServiceUnavailable, status.Convert(err).Message())
	default:
		return err
	}
}
