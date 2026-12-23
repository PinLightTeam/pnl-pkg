// Package commentadmin — клиент CommentAdminService comment-service.
// Ходит сюда только admin-service: он оркестрирует запросы панели.
package commentadmin

import (
	"context"
	"errors"
	"fmt"
	"time"

	pb "github.com/PinLightTeam/pnl-proto/pkg/pb/commentadmin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type Config struct {
	Address string        `yaml:"address" env:"COMMENT_ADMIN_ADDRESS"`
	Timeout time.Duration `yaml:"timeout" env:"COMMENT_ADMIN_TIMEOUT" env-default:"3s"`
}

type Client struct {
	conn    *grpc.ClientConn
	api     pb.CommentAdminServiceClient
	timeout time.Duration
}

func NewClient(cfg Config) (*Client, error) {
	conn, err := grpc.NewClient(cfg.Address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("could not connect to CommentAdminService: %w", err)
	}
	return &Client{
		conn:    conn,
		api:     pb.NewCommentAdminServiceClient(conn),
		timeout: cfg.Timeout,
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

var (
	ErrServiceUnavailable = errors.New("comment-service unavailable")
	ErrCommentNotFound    = errors.New("comment not found")
	// Комментарий уже снят, либо восстанавливать нечего: исходный текст
	// не сохранён. И то, и другое — состояние, а не плохой запрос.
	ErrCommentConflict = errors.New("comment state conflict")
	ErrInvalidRequest  = errors.New("invalid comment request")
)

// Author — автор комментария в представлении панели.
type Author struct {
	ID       uint
	Username string
	Tag      string
	Avatar   string
	IsAdmin  bool
}

// Comment — комментарий для панели.
//
// Время приходит строками RFC 3339: разбирать их — забота того, кто
// показывает. Пустая строка означает «нет значения».
type Comment struct {
	EntityType string
	EntityID   uint
	ID         uint
	Content    string
	Author     Author

	// ParentID — ответ на другой комментарий; 0 у корневого.
	ParentID uint
	Depth    uint

	// Status: active | deleted | removed_by_moderator.
	Status string
	// IsDeleted — убран кем угодно, IsRemovedByModerator — именно
	// администрацией.
	IsDeleted            bool
	IsRemovedByModerator bool

	// OriginalContent — текст до удаления: по нему решают, возвращать
	// комментарий или нет. Пусто у живого.
	OriginalContent string
	RemovedByUserID uint
	RemovedAt       string

	LikesCount   int64
	RepliesCount int64

	CreatedAt string
	UpdatedAt string
}

// ListParams — отбор комментариев. Пустое поле не фильтрует.
type ListParams struct {
	Page     int
	PageSize int

	Entity   string
	EntityID uint

	Status string
	// OnlyRemoved — только снятые модератором. Сильнее Status.
	OnlyRemoved bool
}

// Page — страница комментариев вместе со сводкой по сущности.
type Page struct {
	Items    []Comment
	Total    int64
	Page     int
	PageSize int

	// Считаются по всей сущности, без учёта фильтра.
	TotalForEntity   int64
	RemovedForEntity int64
}

func (c *Client) ListComments(ctx context.Context, params ListParams) (Page, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	req := &pb.ListCommentsRequest{
		Page:        uint32(params.Page),
		PageSize:    uint32(params.PageSize),
		Entity:      params.Entity,
		EntityId:    uint32(params.EntityID),
		OnlyRemoved: params.OnlyRemoved,
	}
	// Необязательное поле ставим только непустым: иначе фильтр по пустой
	// строке отсечёт всё.
	if params.Status != "" {
		req.Status = &params.Status
	}

	res, err := c.api.ListComments(ctx, req)
	if err != nil {
		return Page{}, wrapErr(err)
	}

	items := make([]Comment, 0, len(res.GetItems()))
	for _, item := range res.GetItems() {
		items = append(items, fromProto(item))
	}

	return Page{
		Items:            items,
		Total:            res.GetTotal(),
		Page:             int(res.GetPage()),
		PageSize:         int(res.GetPageSize()),
		TotalForEntity:   res.GetTotalForEntity(),
		RemovedForEntity: res.GetRemovedForEntity(),
	}, nil
}

func (c *Client) GetComment(ctx context.Context, id uint) (Comment, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	res, err := c.api.GetComment(ctx, &pb.GetCommentRequest{Id: uint32(id)})
	if err != nil {
		return Comment{}, wrapErr(err)
	}
	return fromProto(res), nil
}

// RemoveComment снимает комментарий и отдаёт его в новом состоянии.
func (c *Client) RemoveComment(ctx context.Context, id, moderatorID uint) (Comment, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.api.RemoveComment(ctx, &pb.RemoveCommentRequest{
		Id:          uint32(id),
		ModeratorId: uint32(moderatorID),
	})
	if err != nil {
		return Comment{}, wrapErr(err)
	}
	return fromProto(res), nil
}

func (c *Client) RestoreComment(ctx context.Context, id uint) (Comment, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.api.RestoreComment(ctx, &pb.RestoreCommentRequest{Id: uint32(id)})
	if err != nil {
		return Comment{}, wrapErr(err)
	}
	return fromProto(res), nil
}

func fromProto(src *pb.Comment) Comment {
	if src == nil {
		return Comment{}
	}

	res := Comment{
		EntityType: src.GetEntityType(),
		EntityID:   uint(src.GetEntityId()),
		ID:         uint(src.GetId()),
		Content:    src.GetContent(),

		ParentID: uint(src.GetParentId()),
		Depth:    uint(src.GetDepth()),

		Status:               src.GetStatus(),
		IsDeleted:            src.GetIsDeleted(),
		IsRemovedByModerator: src.GetIsRemovedByModerator(),

		OriginalContent: src.GetOriginalContent(),
		RemovedByUserID: uint(src.GetRemovedByUserId()),
		RemovedAt:       src.GetRemovedAt(),

		LikesCount:   src.GetLikesCount(),
		RepliesCount: src.GetRepliesCount(),

		CreatedAt: src.GetCreatedAt(),
		UpdatedAt: src.GetUpdatedAt(),
	}

	if a := src.GetAuthor(); a != nil {
		res.Author = Author{
			ID:       uint(a.GetId()),
			Username: a.GetUsername(),
			Tag:      a.GetTag(),
			Avatar:   a.GetAvatar(),
			IsAdmin:  a.GetIsAdmin(),
		}
	}

	return res
}

// wrapErr переводит коды gRPC в ошибки пакета: вызывающий код не должен
// разбирать status, чтобы отличить «не найдено» от «уже снят».
func wrapErr(err error) error {
	switch status.Code(err) {
	case codes.NotFound:
		return fmt.Errorf("%w: %s", ErrCommentNotFound, status.Convert(err).Message())
	case codes.FailedPrecondition:
		return fmt.Errorf("%w: %s", ErrCommentConflict, status.Convert(err).Message())
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalidRequest, status.Convert(err).Message())
	case codes.Unavailable, codes.DeadlineExceeded:
		return fmt.Errorf("%w: %s", ErrServiceUnavailable, status.Convert(err).Message())
	default:
		return err
	}
}
