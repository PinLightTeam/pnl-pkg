package notificationadmin

import (
	"context"
	"errors"
	"testing"

	pb "github.com/PinLightTeam/pnl-proto/pkg/pb/notificationadmin"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type notificationAPI struct {
	pb.NotificationAdminServiceClient
	send          *pb.SendToUserRequest
	broadcast     *pb.BroadcastRequest
	sendResp      *pb.SendResult
	broadcastResp *pb.BroadcastAccepted
	err           error
}

func (f *notificationAPI) SendToUser(_ context.Context, r *pb.SendToUserRequest, _ ...grpc.CallOption) (*pb.SendResult, error) {
	f.send = r
	return f.sendResp, f.err
}
func (f *notificationAPI) Broadcast(_ context.Context, r *pb.BroadcastRequest, _ ...grpc.CallOption) (*pb.BroadcastAccepted, error) {
	f.broadcast = r
	return f.broadcastResp, f.err
}

func TestNotificationMethods(t *testing.T) {
	api := &notificationAPI{sendResp: &pb.SendResult{Devices: 8, Sent: 5, Failed: 2, Skipped: 1}, broadcastResp: &pb.BroadcastAccepted{Devices: 42}}
	c := &Client{api: api}
	push := Push{Title: "hello", Body: "body", Data: map[string]string{"k": "v"}}
	got, err := c.SendToUser(context.Background(), 3, push)
	require.NoError(t, err)
	require.Equal(t, SendResult{Devices: 8, Sent: 5, Failed: 2, Skipped: 1}, got)
	require.Equal(t, uint32(3), api.send.UserId)
	require.Equal(t, push.Title, api.send.Push.Title)
	require.Equal(t, push.Data, api.send.Push.Data)
	n, err := c.Broadcast(context.Background(), push)
	require.NoError(t, err)
	require.Equal(t, 42, n)
	require.Equal(t, push.Body, api.broadcast.Push.Body)
	for _, tc := range []struct {
		code   codes.Code
		target error
	}{{codes.NotFound, ErrNoDevices}, {codes.FailedPrecondition, ErrBroadcastInProgress}, {codes.InvalidArgument, ErrInvalidRequest}, {codes.Unavailable, ErrServiceUnavailable}, {codes.DeadlineExceeded, ErrServiceUnavailable}} {
		api.err = status.Error(tc.code, "failed")
		_, err = c.SendToUser(context.Background(), 3, push)
		require.ErrorIs(t, err, tc.target)
		_, err = c.Broadcast(context.Background(), push)
		require.ErrorIs(t, err, tc.target)
	}
	api.err = errors.New("plain")
	_, err = c.Broadcast(context.Background(), push)
	require.EqualError(t, err, "plain")
}
func TestNewClientAndClose(t *testing.T) {
	c, err := NewClient(Config{Address: "passthrough:///unused"})
	require.NoError(t, err)
	require.NoError(t, c.Close())
}
