package mark

import (
	"context"
	"testing"
	"time"

	pb "github.com/PinLightTeam/pnl-proto/pkg/pb/markstat"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type statsAPI struct {
	pb.MarkStatsServiceClient
	countReq       *pb.MarksCountRequest
	monthlyReq     *pb.MarksMonthlyActivityRequest
	heatReq        *pb.MarksHeatMapRequest
	popularReq     *pb.PopularCategoriesRequest
	engagementReq  *pb.UserEngagementRequest
	countResp      *pb.MarksCountResponse
	monthlyResp    *pb.UserMarksActivityResponse
	heatResp       *pb.MarksHeatMapResponse
	popularResp    *pb.PopularCategoriesResponse
	engagementResp *pb.LikesReceivedResponse
	sharesResp     *pb.SharesReceivedResponse
	err            error
}

func (f *statsAPI) GetUserMarksCount(_ context.Context, r *pb.MarksCountRequest, _ ...grpc.CallOption) (*pb.MarksCountResponse, error) {
	f.countReq = r
	return f.countResp, f.err
}
func (f *statsAPI) GetUserMarksMonthlyActivity(_ context.Context, r *pb.MarksMonthlyActivityRequest, _ ...grpc.CallOption) (*pb.UserMarksActivityResponse, error) {
	f.monthlyReq = r
	return f.monthlyResp, f.err
}
func (f *statsAPI) GetUserMarksHeatMap(_ context.Context, r *pb.MarksHeatMapRequest, _ ...grpc.CallOption) (*pb.MarksHeatMapResponse, error) {
	f.heatReq = r
	return f.heatResp, f.err
}
func (f *statsAPI) GetPopularUserCategories(_ context.Context, r *pb.PopularCategoriesRequest, _ ...grpc.CallOption) (*pb.PopularCategoriesResponse, error) {
	f.popularReq = r
	return f.popularResp, f.err
}
func (f *statsAPI) GetUserLikesReceived(_ context.Context, r *pb.UserEngagementRequest, _ ...grpc.CallOption) (*pb.LikesReceivedResponse, error) {
	f.engagementReq = r
	return f.engagementResp, f.err
}
func (f *statsAPI) GetUserSharesReceived(_ context.Context, r *pb.UserEngagementRequest, _ ...grpc.CallOption) (*pb.SharesReceivedResponse, error) {
	f.engagementReq = r
	return f.sharesResp, f.err
}

func TestStatsMethods(t *testing.T) {
	day := time.Date(2025, 2, 3, 0, 0, 0, 0, time.UTC)
	api := &statsAPI{countResp: &pb.MarksCountResponse{Count: 12}, monthlyResp: &pb.UserMarksActivityResponse{Activities: []*pb.MarkMonthResponse{{Month: "2025-02", Count: 4}}}, heatResp: &pb.MarksHeatMapResponse{Activity: []*pb.MarkHeatMapResponse{{Day: timestamppb.New(day), Count: 5}}}, popularResp: &pb.PopularCategoriesResponse{Categories: []*pb.PopularCategoriesItem{{CategoryName: "food", Count: 3, Percent: 75}}}, engagementResp: &pb.LikesReceivedResponse{Count: 17}, sharesResp: &pb.SharesReceivedResponse{Count: 17}}
	c := &Client{api: api}
	ctx := context.Background()
	n, err := c.GetUserMarksCount(ctx, 8)
	require.NoError(t, err)
	require.Equal(t, int64(12), n)
	require.Equal(t, uint64(8), api.countReq.UserId)
	monthly, err := c.GetUserMarksMonthlyActivity(ctx, 8, 2025)
	require.NoError(t, err)
	require.Equal(t, int64(2025), api.monthlyReq.Year)
	require.Equal(t, []*MonthlyActivity{{Month: "2025-02", Count: 4}}, monthly)
	heat, err := c.GetUserMarksHeatMap(ctx, 8, day, day.AddDate(0, 1, 0))
	require.NoError(t, err)
	require.Equal(t, day, api.heatReq.StartDate.AsTime())
	require.Equal(t, []*HeatMapItem{{Day: day, Count: 5}}, heat)
	popular, err := c.GetPopularUserCategories(ctx, 8, 4)
	require.NoError(t, err)
	require.Equal(t, int64(4), api.popularReq.TopN)
	require.Equal(t, []*PopularCategory{{CategoryName: "food", Count: 3, Percent: 75}}, popular)
	likes, err := c.GetUserLikesReceived(ctx, 8)
	require.NoError(t, err)
	require.Equal(t, int64(17), likes)
	shares, err := c.GetUserSharesReceived(ctx, 9)
	require.NoError(t, err)
	require.Equal(t, int64(17), shares)
	require.Equal(t, uint64(9), api.engagementReq.UserId)
	api.err = status.Error(codes.Unavailable, "down")
	_, err = c.GetUserMarksCount(ctx, 8)
	require.ErrorIs(t, err, ErrServiceUnavailable)
	api.err = status.Error(codes.DeadlineExceeded, "late")
	_, err = c.GetUserMarksMonthlyActivity(ctx, 8, 2025)
	require.ErrorIs(t, err, ErrServiceUnavailable)
	api.err = status.Error(codes.NotFound, "missing")
	_, err = c.GetUserLikesReceived(ctx, 8)
	require.EqualError(t, err, "rpc error: code = NotFound desc = missing")
}
func TestNewClientAndClose(t *testing.T) {
	c, err := NewClient(Config{Address: "passthrough:///unused"})
	require.NoError(t, err)
	require.NoError(t, c.Close())
}

func TestStatsNilAndEmptyResponses(t *testing.T) {
	require.Nil(t, toHeatMapResponse(nil))
	require.Empty(t, toMonthlyActivityResponse(&pb.UserMarksActivityResponse{}))
	require.Empty(t, toPopularCategoriesResponse(&pb.PopularCategoriesResponse{}))
}
