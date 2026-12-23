package markadmin

import (
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/PinLightTeam/pnl-proto/pkg/pb/markadmin"
)

// ListMarks — страница меток по фильтру.
func (c *Client) ListMarks(ctx context.Context, params ListMarksParams) (MarkPage, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req := &pb.ListMarksRequest{
		Page:           uint32(params.Page),
		PageSize:       uint32(params.PageSize),
		IsEnded:        params.IsEnded,
		IsHidden:       params.IsHidden,
		IncludeDeleted: params.IncludeDeleted,
		OnlyDeleted:    params.OnlyDeleted,
		SortDesc:       &params.SortDesc,
	}
	if params.SortBy != "" {
		req.SortBy = &params.SortBy
	}
	// Необязательные поля ставим только непустыми: иначе фильтр по
	// пустой строке отсечёт всё.
	if params.Search != "" {
		req.Search = &params.Search
	}
	if params.CategoryID != 0 {
		id := uint32(params.CategoryID)
		req.CategoryId = &id
	}
	if params.UserID != 0 {
		id := uint32(params.UserID)
		req.UserId = &id
	}

	res, err := c.marks.ListMarks(ctx, req)
	if err != nil {
		return MarkPage{}, wrapMarkErr(err)
	}

	items := make([]Mark, 0, len(res.GetItems()))
	for _, item := range res.GetItems() {
		items = append(items, markFromProto(item))
	}

	return MarkPage{
		Items:    items,
		Total:    res.GetTotal(),
		Page:     int(res.GetPage()),
		PageSize: int(res.GetPageSize()),
	}, nil
}

// GetMark — одна метка.
func (c *Client) GetMark(ctx context.Context, id uint) (Mark, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.marks.GetMark(ctx, &pb.GetMarkRequest{Id: uint32(id)})
	if err != nil {
		return Mark{}, wrapMarkErr(err)
	}
	return markFromProto(res), nil
}

// SetMarkHidden снимает метку с карты или возвращает обратно. Отдаёт
// метку в новом состоянии: вызывающему не нужен второй запрос.
func (c *Client) UpdateMarkContent(ctx context.Context, id uint, name, description string) (Mark, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	res, err := c.marks.UpdateMarkContent(ctx, &pb.UpdateMarkContentRequest{Id: uint32(id), MarkName: name, AdditionalInfo: description})
	if err != nil {
		return Mark{}, wrapMarkErr(err)
	}
	return markFromProto(res), nil
}

func (c *Client) SetMarkHidden(ctx context.Context, id uint, hidden bool) (Mark, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.marks.SetMarkHidden(ctx, &pb.SetMarkHiddenRequest{
		Id:     uint32(id),
		Hidden: hidden,
	})
	if err != nil {
		return Mark{}, wrapMarkErr(err)
	}
	return markFromProto(res), nil
}

// DeleteMark удаляет метку мягко: данные остаются, восстановление
// возможно. Повторный вызов на удалённой метке ошибкой не считается.
func (c *Client) DeleteMark(ctx context.Context, id uint) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	if _, err := c.marks.DeleteMark(ctx, &pb.DeleteMarkRequest{Id: uint32(id)}); err != nil {
		return wrapMarkErr(err)
	}
	return nil
}

// RestoreMark возвращает удалённую метку.
func (c *Client) RestoreMark(ctx context.Context, id uint) (Mark, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.marks.RestoreMark(ctx, &pb.RestoreMarkRequest{Id: uint32(id)})
	if err != nil {
		return Mark{}, wrapMarkErr(err)
	}
	return markFromProto(res), nil
}

func markFromProto(src *pb.Mark) Mark {
	if src == nil {
		return Mark{}
	}
	return Mark{
		ID:             uint(src.GetId()),
		MarkName:       src.GetMarkName(),
		AdditionalInfo: src.GetAdditionalInfo(),

		UserID:   uint(src.GetUserId()),
		UserName: src.GetUserName(),

		CategoryID:    uint(src.GetCategoryId()),
		CategoryName:  src.GetCategoryName(),
		CategoryColor: src.GetCategoryColor(),
		CategoryIcon:  src.GetCategoryIcon(),

		CreatedAt: src.GetCreatedAt(),
		StartAt:   src.GetStartAt(),
		EndAt:     src.GetEndAt(),

		IsTemp:    src.GetIsTemp(),
		IsEnded:   src.GetIsEnded(),
		IsHidden:  src.GetIsHidden(),
		IsDeleted: src.GetIsDeleted(),
		Status:    src.GetStatus(),

		Latitude:  src.GetLatitude(),
		Longitude: src.GetLongitude(),

		LikesCount:  src.GetLikesCount(),
		SharedCount: src.GetSharedCount(),
		PhotosCount: uint(src.GetPhotosCount()),
		Photos:      photosFromProto(src.GetPhotos()),
	}
}

func photosFromProto(src []*pb.Photo) []Photo {
	if len(src) == 0 {
		return nil
	}

	out := make([]Photo, 0, len(src))
	for _, photo := range src {
		if photo == nil {
			continue
		}
		out = append(out, Photo{
			URL:      photo.GetUrl(),
			Width:    uint(photo.GetWidth()),
			Height:   uint(photo.GetHeight()),
			MimeType: photo.GetMimeType(),
		})
	}
	return out
}

// wrapMarkErr — отдельно от wrapErr: там NotFound значит «нет категории»,
// а здесь — «нет метки», и панели нужно показать разное.
func wrapMarkErr(err error) error {
	switch status.Code(err) {
	case codes.NotFound:
		return fmt.Errorf("%w: %s", ErrMarkNotFound, status.Convert(err).Message())
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalidRequest, status.Convert(err).Message())
	case codes.FailedPrecondition:
		return fmt.Errorf("%w: %s", ErrMarkDeleted, status.Convert(err).Message())
	case codes.Unavailable, codes.DeadlineExceeded:
		return fmt.Errorf("%w: %s", ErrServiceUnavailable, status.Convert(err).Message())
	default:
		return err
	}
}
