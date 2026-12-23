package markadmin

import (
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/PinLightTeam/pnl-proto/pkg/pb/markadmin"
)

// Attraction — достопримечательность в представлении админ-панели.
//
// Идентификатор строкой: в базе это uuid, но разбирать его клиенту незачем —
// он только передаёт значение дальше. Время приходит в RFC 3339, пустая
// строка означает «нет значения».
type Attraction struct {
	ID       string
	Slug     string
	Name     string
	City     string
	Category string
	// draft | published | archived.
	Status string

	Latitude  float64
	Longitude float64

	SlidesCount uint

	CreatedAt string
	UpdatedAt string
}

// SlideBlock — блок слайда. Content остаётся строкой с JSON: его
// устройство зависит от типа блока и решается на стороне приложения.
type SlideBlock struct {
	ID        string
	Position  uint
	BlockType string
	Content   string
}

type Slide struct {
	ID         string
	Position   uint
	DurationMs uint
	Blocks     []SlideBlock
}

// AttractionDetail — карточка вместе со слайдами.
type AttractionDetail struct {
	Attraction Attraction
	Slides     []Slide
}

// SlideBlockInput — блок слайда на запись: id присваивает сервис.
type SlideBlockInput struct {
	Position  uint
	BlockType string
	Content   string
}

type SlideInput struct {
	Position   uint
	DurationMs uint
	Blocks     []SlideBlockInput
}

// CreateAttraction — новый объект. Статусом управляет Publish: отдельной
// строки со статусом здесь нет, чтобы не плодить место, где они
// перечислены.
type CreateAttraction struct {
	Slug     string
	Name     string
	City     string
	Category string
	Publish  bool

	Latitude  float64
	Longitude float64

	Slides []SlideInput
}

// UpdateAttraction — правка: nil означает «не трогать поле». Иначе смена
// одного статуса затирала бы имя и город пустыми строками.
type UpdateAttraction struct {
	Slug     *string
	Name     *string
	City     *string
	Category *string
	Status   *string

	// Координаты меняются только парой: широта без долготы смысла не имеет.
	Latitude  *float64
	Longitude *float64

	// ReplaceSlides отделяет «слайды не трогать» от «удалить все слайды»:
	// по пустому срезу это не различить.
	ReplaceSlides bool
	Slides        []SlideInput
}

// ListAttractionsParams — отбор объектов. Пустое поле не фильтрует.
type ListAttractionsParams struct {
	Page     int
	PageSize int

	Search   string
	City     string
	Category string
	// Пустая строка — все статусы.
	Status string

	// Пустое поле — порядок по умолчанию (новые сверху).
	SortBy   string
	SortDesc bool
}

// AttractionPage — страница объектов вместе с общим числом по фильтру.
type AttractionPage struct {
	Items    []Attraction
	Total    int64
	Page     int
	PageSize int
}

// ListAttractions — страница справочника по фильтру.
func (c *Client) ListAttractions(ctx context.Context, params ListAttractionsParams) (AttractionPage, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req := &pb.ListAttractionsRequest{
		Page:     uint32(params.Page),
		PageSize: uint32(params.PageSize),
		SortDesc: &params.SortDesc,
	}
	// Необязательные поля ставим только непустыми: иначе фильтр по
	// пустой строке отсечёт всё.
	if params.SortBy != "" {
		req.SortBy = &params.SortBy
	}
	if params.Search != "" {
		req.Search = &params.Search
	}
	if params.City != "" {
		req.City = &params.City
	}
	if params.Category != "" {
		req.Category = &params.Category
	}
	if params.Status != "" {
		req.Status = &params.Status
	}

	res, err := c.attractions.ListAttractions(ctx, req)
	if err != nil {
		return AttractionPage{}, wrapAttractionErr(err)
	}

	items := make([]Attraction, 0, len(res.GetItems()))
	for _, item := range res.GetItems() {
		items = append(items, attractionFromProto(item))
	}

	return AttractionPage{
		Items:    items,
		Total:    res.GetTotal(),
		Page:     int(res.GetPage()),
		PageSize: int(res.GetPageSize()),
	}, nil
}

// GetAttraction — один объект в любом статусе, включая черновик,
// вместе со слайдами.
func (c *Client) GetAttraction(ctx context.Context, id string) (AttractionDetail, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.attractions.GetAttraction(ctx, &pb.GetAttractionRequest{Id: id})
	if err != nil {
		return AttractionDetail{}, wrapAttractionErr(err)
	}
	return detailFromProto(res), nil
}

// CreateAttraction создаёт объект. Слайды пишутся в одной транзакции
// с ним — на той стороне это делает доменный сервис.
func (c *Client) CreateAttraction(ctx context.Context, data CreateAttraction) (AttractionDetail, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.attractions.CreateAttraction(ctx, &pb.CreateAttractionRequest{
		Slug:      data.Slug,
		Name:      data.Name,
		City:      data.City,
		Category:  data.Category,
		Publish:   data.Publish,
		Latitude:  data.Latitude,
		Longitude: data.Longitude,
		Slides:    slidesToProto(data.Slides),
	})
	if err != nil {
		return AttractionDetail{}, wrapAttractionErr(err)
	}
	return detailFromProto(res), nil
}

// UpdateAttraction меняет только присланные поля.
func (c *Client) UpdateAttraction(ctx context.Context, id string, data UpdateAttraction) (AttractionDetail, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.attractions.UpdateAttraction(ctx, &pb.UpdateAttractionRequest{
		Id:       id,
		Slug:     data.Slug,
		Name:     data.Name,
		City:     data.City,
		Category: data.Category,
		Status:   data.Status,

		Latitude:  data.Latitude,
		Longitude: data.Longitude,

		ReplaceSlides: data.ReplaceSlides,
		Slides:        slidesToProto(data.Slides),
	})
	if err != nil {
		return AttractionDetail{}, wrapAttractionErr(err)
	}
	return detailFromProto(res), nil
}

func (c *Client) DeleteAttraction(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	if _, err := c.attractions.DeleteAttraction(ctx, &pb.DeleteAttractionRequest{Id: id}); err != nil {
		return wrapAttractionErr(err)
	}
	return nil
}

func detailFromProto(src *pb.AttractionDetail) AttractionDetail {
	if src == nil {
		return AttractionDetail{}
	}

	slides := make([]Slide, 0, len(src.GetSlides()))
	for _, slide := range src.GetSlides() {
		if slide == nil {
			continue
		}
		blocks := make([]SlideBlock, 0, len(slide.GetBlocks()))
		for _, block := range slide.GetBlocks() {
			if block == nil {
				continue
			}
			blocks = append(blocks, SlideBlock{
				ID:        block.GetId(),
				Position:  uint(block.GetPosition()),
				BlockType: block.GetBlockType(),
				Content:   block.GetContent(),
			})
		}
		slides = append(slides, Slide{
			ID:         slide.GetId(),
			Position:   uint(slide.GetPosition()),
			DurationMs: uint(slide.GetDurationMs()),
			Blocks:     blocks,
		})
	}

	return AttractionDetail{
		Attraction: attractionFromProto(src.GetAttraction()),
		Slides:     slides,
	}
}

func slidesToProto(slides []SlideInput) []*pb.SlideInput {
	out := make([]*pb.SlideInput, 0, len(slides))
	for _, slide := range slides {
		blocks := make([]*pb.SlideBlockInput, 0, len(slide.Blocks))
		for _, block := range slide.Blocks {
			blocks = append(blocks, &pb.SlideBlockInput{
				Position:  uint32(block.Position),
				BlockType: block.BlockType,
				Content:   block.Content,
			})
		}
		out = append(out, &pb.SlideInput{
			Position:   uint32(slide.Position),
			DurationMs: uint32(slide.DurationMs),
			Blocks:     blocks,
		})
	}
	return out
}

func attractionFromProto(src *pb.Attraction) Attraction {
	if src == nil {
		return Attraction{}
	}
	return Attraction{
		ID:       src.GetId(),
		Slug:     src.GetSlug(),
		Name:     src.GetName(),
		City:     src.GetCity(),
		Category: src.GetCategory(),
		Status:   src.GetStatus(),

		Latitude:  src.GetLatitude(),
		Longitude: src.GetLongitude(),

		SlidesCount: uint(src.GetSlidesCount()),

		CreatedAt: src.GetCreatedAt(),
		UpdatedAt: src.GetUpdatedAt(),
	}
}

// wrapAttractionErr переводит коды gRPC в ошибки пакета: вызывающий код
// не должен разбирать status, чтобы отличить «не найдено» от сбоя.
func wrapAttractionErr(err error) error {
	switch status.Code(err) {
	case codes.NotFound:
		return fmt.Errorf("%w: %s", ErrAttractionNotFound, status.Convert(err).Message())
	case codes.AlreadyExists:
		return fmt.Errorf("%w: %s", ErrAttractionSlugTaken, status.Convert(err).Message())
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalidRequest, status.Convert(err).Message())
	case codes.Unavailable, codes.DeadlineExceeded:
		return fmt.Errorf("%w: %s", ErrServiceUnavailable, status.Convert(err).Message())
	default:
		return err
	}
}
