package progress

import (
	"context"
	"errors"
	"testing"

	pb "github.com/PinLightTeam/pnl-proto/pkg/pb/gamification"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type progressAPI struct {
	pb.ProgressServiceClient
	request  *pb.GetUserProgressRequest
	response *pb.UserProgressResponse
	err      error
}

func (f *progressAPI) GetUserProgress(_ context.Context, req *pb.GetUserProgressRequest, _ ...grpc.CallOption) (*pb.UserProgressResponse, error) {
	f.request = req
	return f.response, f.err
}

func TestGetUserProgress(t *testing.T) {
	api := &progressAPI{response: &pb.UserProgressResponse{
		UserId: 7, CurrentLevel: 3, CurrentLevelName: "Explorer", CurrentXp: 250,
		XpForNextLevel: 500, ProgressPercent: 50,
		NextLevel: &pb.LevelInfo{Level: 4, LevelName: "Voyager"},
	}}
	client := &Client{api: api}
	got, err := client.GetUserProgress(context.Background(), 7)
	require.NoError(t, err)
	require.Equal(t, uint64(7), api.request.UserId)
	require.Equal(t, &UserExpProgress{UserID: 7, CurrentLevel: 3, CurrentLevelName: "Explorer", CurrentXP: 250, XPForNextLevel: 500, ProgressPercent: 50, NextLevel: &NextLevel{Level: 4, LevelName: "Voyager"}}, got)

	for _, code := range []codes.Code{codes.Unavailable, codes.DeadlineExceeded} {
		api.err = status.Error(code, "down")
		_, err = client.GetUserProgress(context.Background(), 7)
		require.ErrorIs(t, err, ErrUnavailable)
	}
	api.err = errors.New("ordinary failure")
	_, err = client.GetUserProgress(context.Background(), 7)
	require.EqualError(t, err, "ordinary failure")
}

func TestNewClientAndClose(t *testing.T) {
	client, err := NewClient(&Config{Address: "passthrough:///unused", Timeout: 1})
	require.NoError(t, err)
	require.NoError(t, client.Close())
}
