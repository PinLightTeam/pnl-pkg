// Package moderationadmin — клиент ModerationAdminService moderation-service.
// Ходит сюда только admin-service: он оркестрирует запросы панели.
package moderationadmin

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	pb "github.com/PinLightTeam/pnl-proto/pkg/pb/moderationadmin"
)

type Config struct {
	Address string        `yaml:"address" env:"MODERATION_ADMIN_ADDRESS"`
	Timeout time.Duration `yaml:"timeout" env:"MODERATION_ADMIN_TIMEOUT" env-default:"3s"`
}

type Client struct {
	conn    *grpc.ClientConn
	api     pb.ModerationAdminServiceClient
	timeout time.Duration
}

func NewClient(cfg Config) (*Client, error) {
	conn, err := grpc.NewClient(cfg.Address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("could not connect to ModerationAdminService: %w", err)
	}
	return &Client{
		conn:    conn,
		api:     pb.NewModerationAdminServiceClient(conn),
		timeout: cfg.Timeout,
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

var (
	ErrServiceUnavailable = errors.New("moderation-service unavailable")
	ErrCaseNotFound       = errors.New("moderation case not found")
	// Тикет уже закрыт решением: назначать некому и незачем.
	ErrCaseConflict   = errors.New("moderation case state conflict")
	ErrInvalidRequest = errors.New("invalid moderation request")
	ErrForbidden      = errors.New("moderation action forbidden")
)

// Case — тикет модерации для панели. Время — строки RFC 3339.
type Case struct {
	ID         uint
	EntityType string
	EntityID   uint
	AuthorID   uint
	Snapshot   string
	Status     string
	Type       string
	// ModeratorID — 0, если тикет никому не назначен.
	ModeratorID uint
	CreatedAt   string
	UpdatedAt   string
	Verdict     string
}

// ListParams — отбор тикетов. Пустое поле не фильтрует.
type ListParams struct {
	Page       int
	PageSize   int
	Status     string
	EntityType string
}

type Page struct {
	Items    []Case
	Total    int64
	Page     int
	PageSize int
}

type QueueItem struct {
	ID           uint
	EntityType   string
	EntityID     uint
	AuthorID     uint
	Snapshot     string
	ReportsCount int64
	CreatedAt    string
}

type QueuePage struct {
	Items    []QueueItem
	Total    int64
	Page     int
	PageSize int
}

type Report struct {
	ID, ReporterID, ReasonID            uint
	ReasonTitle, Description, CreatedAt string
	Legacy                              bool
}

type ReportPage struct {
	Items          []Report
	Total          int64
	Page, PageSize int
}

type ReportReason struct {
	ID    uint
	Code  string
	Title string
}

func (c *Client) ListReportReasons(ctx context.Context) ([]ReportReason, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	res, err := c.api.ListReportReasons(ctx, &pb.ListReportReasonsRequest{})
	if err != nil {
		return nil, wrapErr(err)
	}
	items := make([]ReportReason, 0, len(res.GetItems()))
	for _, item := range res.GetItems() {
		items = append(items, reportReasonFromProto(item))
	}
	return items, nil
}

func (c *Client) CreateReportReason(ctx context.Context, title string) (ReportReason, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	res, err := c.api.CreateReportReason(ctx, &pb.CreateReportReasonRequest{Title: title})
	if err != nil {
		return ReportReason{}, wrapErr(err)
	}
	return reportReasonFromProto(res), nil
}

func reportReasonFromProto(item *pb.ReportReason) ReportReason {
	return ReportReason{ID: uint(item.GetId()), Code: item.GetCode(), Title: item.GetTitle()}
}

type VerdictTemplate struct {
	ID, CreatedBy          uint
	Title, Text, CreatedAt string
}

type VerdictTemplatePage struct {
	Items          []VerdictTemplate
	Total          int64
	Page, PageSize int
}

func (c *Client) ListReports(ctx context.Context, queueID, caseID uint, page, pageSize int) (ReportPage, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	res, err := c.api.ListReports(ctx, &pb.ListReportsRequest{QueueId: uint32(queueID), CaseId: uint32(caseID), Page: uint32(page), PageSize: uint32(pageSize)})
	if err != nil {
		return ReportPage{}, wrapErr(err)
	}
	items := make([]Report, 0, len(res.GetItems()))
	for _, v := range res.GetItems() {
		items = append(items, Report{ID: uint(v.GetId()), ReporterID: uint(v.GetReporterId()), ReasonID: uint(v.GetReasonId()), ReasonTitle: v.GetReasonTitle(), Description: v.GetDescription(), CreatedAt: v.GetCreatedAt(), Legacy: v.GetLegacy()})
	}
	return ReportPage{Items: items, Total: res.GetTotal(), Page: int(res.GetPage()), PageSize: int(res.GetPageSize())}, nil
}

func (c *Client) ListVerdictTemplates(ctx context.Context, page, pageSize int) (VerdictTemplatePage, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	res, err := c.api.ListVerdictTemplates(ctx, &pb.ListVerdictTemplatesRequest{Page: uint32(page), PageSize: uint32(pageSize)})
	if err != nil {
		return VerdictTemplatePage{}, wrapErr(err)
	}
	items := make([]VerdictTemplate, 0, len(res.GetItems()))
	for _, v := range res.GetItems() {
		items = append(items, verdictTemplateFromProto(v))
	}
	return VerdictTemplatePage{Items: items, Total: res.GetTotal(), Page: int(res.GetPage()), PageSize: int(res.GetPageSize())}, nil
}

func (c *Client) CreateVerdictTemplate(ctx context.Context, title, text string, createdBy uint) (VerdictTemplate, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	res, err := c.api.CreateVerdictTemplate(ctx, &pb.CreateVerdictTemplateRequest{Title: title, Text: text, CreatedBy: uint32(createdBy)})
	if err != nil {
		return VerdictTemplate{}, wrapErr(err)
	}
	return verdictTemplateFromProto(res), nil
}

func verdictTemplateFromProto(v *pb.VerdictTemplate) VerdictTemplate {
	return VerdictTemplate{ID: uint(v.GetId()), Title: v.GetTitle(), Text: v.GetText(), CreatedBy: uint(v.GetCreatedBy()), CreatedAt: v.GetCreatedAt()}
}

func (c *Client) ListQueue(ctx context.Context, params ListParams) (QueuePage, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	res, err := c.api.ListQueue(ctx, &pb.ListCasesRequest{Page: uint32(params.Page), PageSize: uint32(params.PageSize), EntityType: params.EntityType})
	if err != nil {
		return QueuePage{}, wrapErr(err)
	}
	items := make([]QueueItem, 0, len(res.GetItems()))
	for _, item := range res.GetItems() {
		items = append(items, QueueItem{ID: uint(item.GetId()), EntityType: item.GetEntityType(), EntityID: uint(item.GetEntityId()), AuthorID: uint(item.GetAuthorId()), Snapshot: item.GetSnapshot(), ReportsCount: item.GetReportsCount(), CreatedAt: item.GetCreatedAt()})
	}
	return QueuePage{Items: items, Total: res.GetTotal(), Page: int(res.GetPage()), PageSize: int(res.GetPageSize())}, nil
}

func (c *Client) TakeQueue(ctx context.Context, id, moderatorID uint) (Case, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	res, err := c.api.TakeQueue(ctx, &pb.TakeQueueRequest{Id: uint32(id), ModeratorId: uint32(moderatorID)})
	if err != nil {
		return Case{}, wrapErr(err)
	}
	return fromProto(res), nil
}

func (c *Client) ListCases(ctx context.Context, params ListParams) (Page, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.api.ListCases(ctx, &pb.ListCasesRequest{
		Page:       uint32(params.Page),
		PageSize:   uint32(params.PageSize),
		Status:     params.Status,
		EntityType: params.EntityType,
	})
	if err != nil {
		return Page{}, wrapErr(err)
	}

	items := make([]Case, 0, len(res.GetItems()))
	for _, item := range res.GetItems() {
		items = append(items, fromProto(item))
	}
	return Page{
		Items:    items,
		Total:    res.GetTotal(),
		Page:     int(res.GetPage()),
		PageSize: int(res.GetPageSize()),
	}, nil
}

func (c *Client) GetCase(ctx context.Context, id uint) (Case, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.api.GetCase(ctx, &pb.GetCaseRequest{Id: uint32(id)})
	if err != nil {
		return Case{}, wrapErr(err)
	}
	return fromProto(res), nil
}

// AssignCase назначает тикет модератору и отдаёт его в новом состоянии.
func (c *Client) AssignCase(ctx context.Context, id, moderatorID, assignedBy uint) (Case, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.api.AssignCase(ctx, &pb.AssignCaseRequest{
		Id:          uint32(id),
		ModeratorId: uint32(moderatorID),
		AssignedBy:  uint32(assignedBy),
	})
	if err != nil {
		return Case{}, wrapErr(err)
	}

	return fromProto(res), nil
}

func (c *Client) ReviewCase(ctx context.Context, id, moderatorID uint, decision, verdict string) (Case, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	res, err := c.api.ReviewCase(ctx, &pb.ReviewCaseRequest{
		Id: uint32(id), ModeratorId: uint32(moderatorID), Status: decision, Verdict: verdict,
	})
	if err != nil {
		return Case{}, wrapErr(err)
	}
	return fromProto(res), nil
}

func fromProto(src *pb.Case) Case {
	if src == nil {
		return Case{}
	}
	return Case{
		ID:          uint(src.GetId()),
		EntityType:  src.GetEntityType(),
		EntityID:    uint(src.GetEntityId()),
		AuthorID:    uint(src.GetAuthorId()),
		Snapshot:    src.GetSnapshot(),
		Status:      src.GetStatus(),
		Type:        src.GetType(),
		ModeratorID: uint(src.GetModeratorId()),
		CreatedAt:   src.GetCreatedAt(),
		UpdatedAt:   src.GetUpdatedAt(),
		Verdict:     src.GetVerdict(),
	}
}

func wrapErr(err error) error {
	switch status.Code(err) {
	case codes.NotFound:
		return fmt.Errorf("%w: %s", ErrCaseNotFound, status.Convert(err).Message())
	case codes.FailedPrecondition:
		return fmt.Errorf("%w: %s", ErrCaseConflict, status.Convert(err).Message())
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalidRequest, status.Convert(err).Message())
	case codes.PermissionDenied:
		return fmt.Errorf("%w: %s", ErrForbidden, status.Convert(err).Message())
	case codes.Unavailable, codes.DeadlineExceeded:
		return fmt.Errorf("%w: %s", ErrServiceUnavailable, status.Convert(err).Message())
	default:
		return err
	}
}
