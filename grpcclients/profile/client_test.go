package profile

import (
	"context"
	"errors"
	"testing"

	pb "github.com/PinLightTeam/pnl-proto/pkg/pb/profile"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type profileAPI struct {
	pb.ProfileServiceClient
	one          *pb.ProfileRequest
	many         *pb.MultipleProfileRequest
	update       *pb.AdminUpdateProfileRequest
	response     *pb.ProfileResponse
	manyResponse *pb.MultipleProfileResponse
	err          error
}

func (f *profileAPI) GetUserProfileByID(_ context.Context, r *pb.ProfileRequest, _ ...grpc.CallOption) (*pb.ProfileResponse, error) {
	f.one = r
	return f.response, f.err
}
func (f *profileAPI) GetUserProfileByIDs(_ context.Context, r *pb.MultipleProfileRequest, _ ...grpc.CallOption) (*pb.MultipleProfileResponse, error) {
	f.many = r
	return f.manyResponse, f.err
}
func (f *profileAPI) UpdateUserProfile(_ context.Context, r *pb.AdminUpdateProfileRequest, _ ...grpc.CallOption) (*pb.ProfileResponse, error) {
	f.update = r
	return f.response, f.err
}

func TestProfileMethods(t *testing.T) {
	api := &profileAPI{response: &pb.ProfileResponse{Id: 9, Username: "alice", Tag: "tag", Avatar: "url", IsAdmin: true}, manyResponse: &pb.MultipleProfileResponse{Profiles: []*pb.ProfileResponse{{Id: 9, Username: "alice"}, {Id: 10, Username: "bob"}}}}
	c := &Client{api: api}
	got, err := c.GetUserProfileByID(context.Background(), 9)
	require.NoError(t, err)
	require.Equal(t, uint64(9), api.one.Id)
	require.Equal(t, &UserProfile{ID: 9, Username: "alice", Tag: "tag", Avatar: "url", IsAdmin: true}, got)
	many, err := c.GetUserProfileByIDs(context.Background(), []uint{9, 10})
	require.NoError(t, err)
	require.Equal(t, []*pb.ProfileRequest{{Id: 9}, {Id: 10}}, api.many.Ids)
	require.Equal(t, []*UserProfile{{ID: 9, Username: "alice"}, {ID: 10, Username: "bob"}}, many)
	got, err = c.UpdateUserProfile(context.Background(), 11, "new", "#new")
	require.NoError(t, err)
	require.Equal(t, &pb.AdminUpdateProfileRequest{Id: 11, Username: "new", Tag: "#new"}, api.update)
	require.NotNil(t, got)
	for _, tc := range []struct {
		code   codes.Code
		target error
	}{{codes.Unavailable, ErrUnavailable}, {codes.DeadlineExceeded, ErrUnavailable}, {codes.NotFound, ErrNotFound}} {
		api.err = status.Error(tc.code, "rpc failed")
		_, err = c.GetUserProfileByID(context.Background(), 9)
		require.ErrorIs(t, err, tc.target)
	}
	api.err = errors.New("plain")
	_, err = c.GetUserProfileByIDs(context.Background(), nil)
	require.EqualError(t, err, "plain")
}
func TestNewClientAndClose(t *testing.T) {
	c, err := NewClient(&Config{Address: "passthrough:///unused"})
	require.NoError(t, err)
	require.NoError(t, c.Close())
}
