package markadmin

import (
	"context"
	"errors"
	"testing"

	pb "github.com/PinLightTeam/pnl-proto/pkg/pb/markadmin"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type categoryAPI struct {
	pb.CategoryAdminServiceClient
	list   *pb.ListCategoriesRequest
	get    *pb.GetCategoryRequest
	create *pb.CreateCategoryRequest
	update *pb.UpdateCategoryRequest
	delete *pb.DeleteCategoryRequest
	page   *pb.ListCategoriesResponse
	item   *pb.Category
	err    error
}

func (f *categoryAPI) ListCategories(_ context.Context, r *pb.ListCategoriesRequest, _ ...grpc.CallOption) (*pb.ListCategoriesResponse, error) {
	f.list = r
	return f.page, f.err
}
func (f *categoryAPI) GetCategory(_ context.Context, r *pb.GetCategoryRequest, _ ...grpc.CallOption) (*pb.Category, error) {
	f.get = r
	return f.item, f.err
}
func (f *categoryAPI) CreateCategory(_ context.Context, r *pb.CreateCategoryRequest, _ ...grpc.CallOption) (*pb.Category, error) {
	f.create = r
	return f.item, f.err
}
func (f *categoryAPI) UpdateCategory(_ context.Context, r *pb.UpdateCategoryRequest, _ ...grpc.CallOption) (*pb.Category, error) {
	f.update = r
	return f.item, f.err
}
func (f *categoryAPI) DeleteCategory(_ context.Context, r *pb.DeleteCategoryRequest, _ ...grpc.CallOption) (*pb.DeleteCategoryResponse, error) {
	f.delete = r
	return &pb.DeleteCategoryResponse{}, f.err
}

type markAPI struct {
	pb.MarkAdminServiceClient
	list    *pb.ListMarksRequest
	get     *pb.GetMarkRequest
	content *pb.UpdateMarkContentRequest
	hidden  *pb.SetMarkHiddenRequest
	delete  *pb.DeleteMarkRequest
	restore *pb.RestoreMarkRequest
	page    *pb.ListMarksResponse
	item    *pb.Mark
	err     error
}

func (f *markAPI) ListMarks(_ context.Context, r *pb.ListMarksRequest, _ ...grpc.CallOption) (*pb.ListMarksResponse, error) {
	f.list = r
	return f.page, f.err
}
func (f *markAPI) GetMark(_ context.Context, r *pb.GetMarkRequest, _ ...grpc.CallOption) (*pb.Mark, error) {
	f.get = r
	return f.item, f.err
}
func (f *markAPI) UpdateMarkContent(_ context.Context, r *pb.UpdateMarkContentRequest, _ ...grpc.CallOption) (*pb.Mark, error) {
	f.content = r
	return f.item, f.err
}
func (f *markAPI) SetMarkHidden(_ context.Context, r *pb.SetMarkHiddenRequest, _ ...grpc.CallOption) (*pb.Mark, error) {
	f.hidden = r
	return f.item, f.err
}
func (f *markAPI) DeleteMark(_ context.Context, r *pb.DeleteMarkRequest, _ ...grpc.CallOption) (*pb.DeleteMarkResponse, error) {
	f.delete = r
	return &pb.DeleteMarkResponse{}, f.err
}
func (f *markAPI) RestoreMark(_ context.Context, r *pb.RestoreMarkRequest, _ ...grpc.CallOption) (*pb.Mark, error) {
	f.restore = r
	return f.item, f.err
}

type attractionAPI struct {
	pb.AttractionAdminServiceClient
	list   *pb.ListAttractionsRequest
	get    *pb.GetAttractionRequest
	create *pb.CreateAttractionRequest
	update *pb.UpdateAttractionRequest
	delete *pb.DeleteAttractionRequest
	page   *pb.ListAttractionsResponse
	item   *pb.AttractionDetail
	err    error
}

func (f *attractionAPI) ListAttractions(_ context.Context, r *pb.ListAttractionsRequest, _ ...grpc.CallOption) (*pb.ListAttractionsResponse, error) {
	f.list = r
	return f.page, f.err
}
func (f *attractionAPI) GetAttraction(_ context.Context, r *pb.GetAttractionRequest, _ ...grpc.CallOption) (*pb.AttractionDetail, error) {
	f.get = r
	return f.item, f.err
}
func (f *attractionAPI) CreateAttraction(_ context.Context, r *pb.CreateAttractionRequest, _ ...grpc.CallOption) (*pb.AttractionDetail, error) {
	f.create = r
	return f.item, f.err
}
func (f *attractionAPI) UpdateAttraction(_ context.Context, r *pb.UpdateAttractionRequest, _ ...grpc.CallOption) (*pb.AttractionDetail, error) {
	f.update = r
	return f.item, f.err
}
func (f *attractionAPI) DeleteAttraction(_ context.Context, r *pb.DeleteAttractionRequest, _ ...grpc.CallOption) (*pb.DeleteAttractionResponse, error) {
	f.delete = r
	return &pb.DeleteAttractionResponse{}, f.err
}

func TestCategoryMethods(t *testing.T) {
	item := &pb.Category{Id: 1, CategoryName: "food", Color: "red", Icon: "fork", IsActive: true}
	api := &categoryAPI{item: item, page: &pb.ListCategoriesResponse{Items: []*pb.Category{item}}}
	c := &Client{api: api}
	ctx := context.Background()
	got, err := c.ListCategories(ctx)
	require.NoError(t, err)
	require.Equal(t, "food", got[0].CategoryName)
	require.Nil(t, api.list.Search)
	got, err = c.SearchCategories(ctx, "foo", 4)
	require.NoError(t, err)
	require.Equal(t, "foo", api.list.GetSearch())
	require.Equal(t, uint32(4), api.list.GetLimit())
	cat, err := c.GetCategory(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, uint32(1), api.get.Id)
	require.Equal(t, true, cat.IsActive)
	cat, err = c.CreateCategory(ctx, "name", "blue", "icon")
	require.NoError(t, err)
	require.Equal(t, &pb.CreateCategoryRequest{CategoryName: "name", Color: "blue", Icon: "icon"}, api.create)
	name, color, icon, active := "next", "green", "new", false
	_, err = c.UpdateCategory(ctx, 1, UpdateCategory{CategoryName: &name, Color: &color, Icon: &icon, IsActive: &active})
	require.NoError(t, err)
	require.Equal(t, &pb.UpdateCategoryRequest{Id: 1, CategoryName: &name, Color: &color, Icon: &icon, IsActive: &active}, api.update)
	require.NoError(t, c.DeleteCategory(ctx, 1))
	require.Equal(t, uint32(1), api.delete.Id)
	for _, tc := range []struct {
		code   codes.Code
		target error
	}{{codes.NotFound, ErrNotFound}, {codes.FailedPrecondition, ErrCategoryInUse}, {codes.AlreadyExists, ErrAlreadyExists}, {codes.InvalidArgument, ErrInvalidRequest}, {codes.Unavailable, ErrServiceUnavailable}, {codes.DeadlineExceeded, ErrServiceUnavailable}} {
		api.item = nil
		api.err = status.Error(tc.code, "bad")
		_, err = c.GetCategory(ctx, 1)
		require.ErrorIs(t, err, tc.target)
		require.ErrorIs(t, c.DeleteCategory(ctx, 1), tc.target)
	}
	api.err = errors.New("plain")
	_, err = c.GetCategory(ctx, 1)
	require.EqualError(t, err, "plain")
}

func TestMarkMethods(t *testing.T) {
	item := &pb.Mark{Id: 1, MarkName: "m", AdditionalInfo: "info", UserId: 2, UserName: "u", CategoryId: 3, CategoryName: "c", CategoryColor: "red", CategoryIcon: "pin", CreatedAt: "c", StartAt: "s", EndAt: "e", IsTemp: true, IsEnded: true, Latitude: 1.5, Longitude: 2.5, LikesCount: 4, SharedCount: 5, PhotosCount: 2, IsHidden: true, IsDeleted: true, Status: "ended", Photos: []*pb.Photo{{Url: "url", Width: 10, Height: 20, MimeType: "image/jpeg"}, nil}}
	api := &markAPI{item: item, page: &pb.ListMarksResponse{Items: []*pb.Mark{item}, Total: 8, Page: 2, PageSize: 4}}
	c := &Client{marks: api}
	ctx := context.Background()
	page, err := c.ListMarks(ctx, ListMarksParams{Page: 2, PageSize: 4, Search: "abc", CategoryID: 3, UserID: 2, IncludeDeleted: true, OnlyDeleted: true, SortBy: "name", SortDesc: true})
	require.NoError(t, err)
	require.Equal(t, "abc", api.list.GetSearch())
	require.Equal(t, uint32(3), api.list.GetCategoryId())
	require.True(t, api.list.IncludeDeleted)
	require.Equal(t, uint(2), page.Items[0].UserID)
	require.Equal(t, []Photo{{URL: "url", Width: 10, Height: 20, MimeType: "image/jpeg"}}, page.Items[0].Photos)
	m, err := c.GetMark(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, uint32(1), api.get.Id)
	require.True(t, m.IsDeleted)
	m, err = c.UpdateMarkContent(ctx, 1, "new", "description")
	require.NoError(t, err)
	require.Equal(t, &pb.UpdateMarkContentRequest{Id: 1, MarkName: "new", AdditionalInfo: "description"}, api.content)
	m, err = c.SetMarkHidden(ctx, 1, false)
	require.NoError(t, err)
	require.Equal(t, &pb.SetMarkHiddenRequest{Id: 1, Hidden: false}, api.hidden)
	require.NoError(t, c.DeleteMark(ctx, 1))
	require.Equal(t, uint32(1), api.delete.Id)
	m, err = c.RestoreMark(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, uint32(1), api.restore.Id)
	require.Equal(t, uint(1), m.ID)
	for _, tc := range []struct {
		code   codes.Code
		target error
	}{{codes.NotFound, ErrMarkNotFound}, {codes.InvalidArgument, ErrInvalidRequest}, {codes.FailedPrecondition, ErrMarkDeleted}, {codes.Unavailable, ErrServiceUnavailable}, {codes.DeadlineExceeded, ErrServiceUnavailable}} {
		api.err = status.Error(tc.code, "bad")
		_, err = c.GetMark(ctx, 1)
		require.ErrorIs(t, err, tc.target)
		require.ErrorIs(t, c.DeleteMark(ctx, 1), tc.target)
	}
	api.err = errors.New("plain")
	_, err = c.GetMark(ctx, 1)
	require.EqualError(t, err, "plain")
}

func TestAttractionMethods(t *testing.T) {
	item := &pb.AttractionDetail{Attraction: &pb.Attraction{Id: "id", Slug: "slug", Name: "name", City: "city", Category: "food", Status: "published", Latitude: 1.5, Longitude: 2.5, SlidesCount: 1, CreatedAt: "c", UpdatedAt: "u"}, Slides: []*pb.Slide{{Id: "slide", Position: 1, DurationMs: 2000, Blocks: []*pb.SlideBlock{{Id: "block", Position: 2, BlockType: "text", Content: "{}"}, nil}}, nil}}
	api := &attractionAPI{item: item, page: &pb.ListAttractionsResponse{Items: []*pb.Attraction{item.Attraction}, Total: 4, Page: 1, PageSize: 2}}
	c := &Client{attractions: api}
	ctx := context.Background()
	page, err := c.ListAttractions(ctx, ListAttractionsParams{Page: 1, PageSize: 2, Search: "x", City: "c", Category: "cat", Status: "draft", SortBy: "name", SortDesc: true})
	require.NoError(t, err)
	require.Equal(t, "x", api.list.GetSearch())
	require.True(t, api.list.GetSortDesc())
	require.Equal(t, "id", page.Items[0].ID)
	detail, err := c.GetAttraction(ctx, "id")
	require.NoError(t, err)
	require.Equal(t, "id", api.get.Id)
	require.Equal(t, SlideBlock{ID: "block", Position: 2, BlockType: "text", Content: "{}"}, detail.Slides[0].Blocks[0])
	input := CreateAttraction{Slug: "slug", Name: "name", City: "city", Category: "food", Publish: true, Latitude: 1.5, Longitude: 2.5, Slides: []SlideInput{{Position: 1, DurationMs: 2000, Blocks: []SlideBlockInput{{Position: 2, BlockType: "text", Content: "{}"}}}}}
	detail, err = c.CreateAttraction(ctx, input)
	require.NoError(t, err)
	require.Equal(t, "slug", api.create.Slug)
	require.Equal(t, uint32(2), api.create.Slides[0].Blocks[0].Position)
	require.Equal(t, "published", detail.Attraction.Status)
	name := "updated"
	lat, lon := 1.0, 2.0
	update := UpdateAttraction{Name: &name, Latitude: &lat, Longitude: &lon, ReplaceSlides: true, Slides: input.Slides}
	_, err = c.UpdateAttraction(ctx, "id", update)
	require.NoError(t, err)
	require.Equal(t, "id", api.update.Id)
	require.Equal(t, &name, api.update.Name)
	require.True(t, api.update.ReplaceSlides)
	require.Equal(t, uint32(2000), api.update.Slides[0].DurationMs)
	require.NoError(t, c.DeleteAttraction(ctx, "id"))
	require.Equal(t, "id", api.delete.Id)
	for _, tc := range []struct {
		code   codes.Code
		target error
	}{{codes.NotFound, ErrAttractionNotFound}, {codes.AlreadyExists, ErrAttractionSlugTaken}, {codes.InvalidArgument, ErrInvalidRequest}, {codes.Unavailable, ErrServiceUnavailable}, {codes.DeadlineExceeded, ErrServiceUnavailable}} {
		api.err = status.Error(tc.code, "bad")
		_, err = c.GetAttraction(ctx, "id")
		require.ErrorIs(t, err, tc.target)
		require.ErrorIs(t, c.DeleteAttraction(ctx, "id"), tc.target)
	}
	api.err = errors.New("plain")
	_, err = c.GetAttraction(ctx, "id")
	require.EqualError(t, err, "plain")
}
func TestMarkAdminNewClientClose(t *testing.T) {
	c, err := NewClient(Config{Address: "passthrough:///unused"})
	require.NoError(t, err)
	require.NoError(t, c.Close())
}
