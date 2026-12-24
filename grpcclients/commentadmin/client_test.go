package commentadmin

import (
	"context"
	"errors"
	"testing"

	pb "github.com/PinLightTeam/pnl-proto/pkg/pb/commentadmin"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type commentAPI struct {
	pb.CommentAdminServiceClient
	list    *pb.ListCommentsRequest
	get     *pb.GetCommentRequest
	remove  *pb.RemoveCommentRequest
	restore *pb.RestoreCommentRequest
	page    *pb.ListCommentsResponse
	item    *pb.Comment
	err     error
}

func (f *commentAPI) ListComments(_ context.Context, r *pb.ListCommentsRequest, _ ...grpc.CallOption) (*pb.ListCommentsResponse, error) {
	f.list = r
	return f.page, f.err
}
func (f *commentAPI) GetComment(_ context.Context, r *pb.GetCommentRequest, _ ...grpc.CallOption) (*pb.Comment, error) {
	f.get = r
	return f.item, f.err
}
func (f *commentAPI) RemoveComment(_ context.Context, r *pb.RemoveCommentRequest, _ ...grpc.CallOption) (*pb.Comment, error) {
	f.remove = r
	return f.item, f.err
}
func (f *commentAPI) RestoreComment(_ context.Context, r *pb.RestoreCommentRequest, _ ...grpc.CallOption) (*pb.Comment, error) {
	f.restore = r
	return f.item, f.err
}

func TestCommentMethods(t *testing.T) {
	protoComment := &pb.Comment{EntityType: "mark", EntityId: 5, Id: 9, Content: "hello", Author: &pb.Author{Id: 2, Username: "u", Tag: "tag", Avatar: "a", IsAdmin: true}, ParentId: 3, Depth: 2, Status: "removed_by_moderator", IsDeleted: true, IsRemovedByModerator: true, OriginalContent: "old", RemovedByUserId: 4, RemovedAt: "removed", LikesCount: 6, RepliesCount: 7, CreatedAt: "created", UpdatedAt: "updated"}
	api := &commentAPI{item: protoComment, page: &pb.ListCommentsResponse{Items: []*pb.Comment{protoComment}, Total: 10, Page: 2, PageSize: 5, TotalForEntity: 20, RemovedForEntity: 3}}
	c := &Client{api: api}
	ctx := context.Background()
	params := ListParams{Page: 2, PageSize: 5, Entity: "mark", EntityID: 5, Status: "removed", OnlyRemoved: true}
	page, err := c.ListComments(ctx, params)
	require.NoError(t, err)
	require.Equal(t, uint32(2), api.list.Page)
	require.Equal(t, uint32(5), api.list.EntityId)
	require.Equal(t, "removed", api.list.GetStatus())
	require.True(t, api.list.OnlyRemoved)
	require.Equal(t, int64(20), page.TotalForEntity)
	require.Equal(t, "old", page.Items[0].OriginalContent)
	require.Equal(t, Author{ID: 2, Username: "u", Tag: "tag", Avatar: "a", IsAdmin: true}, page.Items[0].Author)
	_, err = c.ListComments(ctx, ListParams{})
	require.NoError(t, err)
	require.Nil(t, api.list.Status)
	got, err := c.GetComment(ctx, 9)
	require.NoError(t, err)
	require.Equal(t, uint32(9), api.get.Id)
	require.Equal(t, uint(9), got.ID)
	require.Equal(t, true, got.IsRemovedByModerator)
	got, err = c.RemoveComment(ctx, 9, 8)
	require.NoError(t, err)
	require.Equal(t, &pb.RemoveCommentRequest{Id: 9, ModeratorId: 8}, api.remove)
	require.Equal(t, uint(4), got.RemovedByUserID)
	got, err = c.RestoreComment(ctx, 9)
	require.NoError(t, err)
	require.Equal(t, uint32(9), api.restore.Id)
	require.Equal(t, "removed_by_moderator", got.Status)
	for _, tc := range []struct {
		code   codes.Code
		target error
	}{{codes.NotFound, ErrCommentNotFound}, {codes.FailedPrecondition, ErrCommentConflict}, {codes.InvalidArgument, ErrInvalidRequest}, {codes.Unavailable, ErrServiceUnavailable}, {codes.DeadlineExceeded, ErrServiceUnavailable}} {
		api.err = status.Error(tc.code, "failed")
		_, err = c.GetComment(ctx, 9)
		require.ErrorIs(t, err, tc.target)
		_, err = c.ListComments(ctx, params)
		require.ErrorIs(t, err, tc.target)
		_, err = c.RemoveComment(ctx, 9, 8)
		require.ErrorIs(t, err, tc.target)
		_, err = c.RestoreComment(ctx, 9)
		require.ErrorIs(t, err, tc.target)
	}
	api.err = errors.New("plain")
	_, err = c.GetComment(ctx, 9)
	require.EqualError(t, err, "plain")
}
func TestCommentFromProtoNilAndNewClientClose(t *testing.T) {
	require.Equal(t, Comment{}, fromProto(nil))
	c, err := NewClient(Config{Address: "passthrough:///unused"})
	require.NoError(t, err)
	require.NoError(t, c.Close())
}
