package user

import (
	"context"
	"errors"
	"testing"

	"github.com/PinLightTeam/pnl-pkg/rbac"
	pb "github.com/PinLightTeam/pnl-proto/pkg/pb/user"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type userAPI struct {
	pb.UserServiceClient
	userReq, accessReq *pb.UserRequest
	permissionsReq     *pb.RegisterPermissionsRequest
	userResp           *pb.UserResponse
	accessResp         *pb.UserAccessResponse
	permissionsResp    *pb.RegisterPermissionsResponse
	err                error
}

func (f *userAPI) GetUserById(_ context.Context, r *pb.UserRequest, _ ...grpc.CallOption) (*pb.UserResponse, error) {
	f.userReq = r
	return f.userResp, f.err
}
func (f *userAPI) RegisterPermissions(_ context.Context, r *pb.RegisterPermissionsRequest, _ ...grpc.CallOption) (*pb.RegisterPermissionsResponse, error) {
	f.permissionsReq = r
	return f.permissionsResp, f.err
}
func (f *userAPI) GetUserAccess(_ context.Context, r *pb.UserRequest, _ ...grpc.CallOption) (*pb.UserAccessResponse, error) {
	f.accessReq = r
	return f.accessResp, f.err
}

func TestUserMethods(t *testing.T) {
	api := &userAPI{userResp: &pb.UserResponse{Id: 7, Username: "a", Email: "a@b.test", IsSuperuser: true}, accessResp: &pb.UserAccessResponse{UserId: 7, IsSuperuser: true, Roles: []string{"admin"}, Permissions: []string{"read"}, Priority: 8}, permissionsResp: &pb.RegisterPermissionsResponse{Registered: 2}}
	c := &Client{api: api}
	u, err := c.GetUserByID(context.Background(), 7)
	require.NoError(t, err)
	require.Equal(t, int64(7), api.userReq.Id)
	require.Equal(t, &User{ID: 7, Username: "a", Email: "a@b.test", IsSuperuser: true}, u)
	count, err := c.RegisterPermissions(context.Background(), "marks", []rbac.Permission{{Code: "read", Description: "Read"}, {Code: "write", Description: "Write"}})
	require.NoError(t, err)
	require.Equal(t, 2, count)
	require.Equal(t, &pb.RegisterPermissionsRequest{Service: "marks", Permissions: []*pb.PermissionDefinition{{Code: "read", Description: "Read"}, {Code: "write", Description: "Write"}}}, api.permissionsReq)
	a, err := c.GetUserAccess(context.Background(), 7)
	require.NoError(t, err)
	require.Equal(t, int64(7), api.accessReq.Id)
	require.Equal(t, &Access{UserID: 7, IsSuperuser: true, Roles: []string{"admin"}, Permissions: []string{"read"}, Priority: 8}, a)
	for _, tc := range []struct {
		code   codes.Code
		target error
	}{{codes.Unavailable, ErrUnavailable}, {codes.DeadlineExceeded, ErrUnavailable}, {codes.NotFound, ErrNotFound}} {
		api.err = status.Error(tc.code, "failed")
		_, err = c.GetUserByID(context.Background(), 7)
		require.ErrorIs(t, err, tc.target)
		_, err = c.GetUserAccess(context.Background(), 7)
		require.ErrorIs(t, err, tc.target)
		_, err = c.RegisterPermissions(context.Background(), "marks", nil)
		require.ErrorIs(t, err, tc.target)
	}
	api.err = errors.New("plain")
	_, err = c.GetUserAccess(context.Background(), 7)
	require.EqualError(t, err, "plain")
}
func TestNewClientAndClose(t *testing.T) {
	c, err := NewClient(&Config{Address: "passthrough:///unused"})
	require.NoError(t, err)
	require.NoError(t, c.Close())
}
