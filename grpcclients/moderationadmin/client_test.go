package moderationadmin

import (
	"context"
	"errors"
	"testing"

	pb "github.com/PinLightTeam/pnl-proto/pkg/pb/moderationadmin"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type moderationAPI struct {
	pb.ModerationAdminServiceClient
	listReasons    *pb.ListReportReasonsRequest
	createReason   *pb.CreateReportReasonRequest
	getReason      *pb.CatalogItemRequest
	updateReason   *pb.UpdateReportReasonRequest
	deleteReason   *pb.CatalogItemRequest
	listReports    *pb.ListReportsRequest
	listTemplates  *pb.ListVerdictTemplatesRequest
	createTemplate *pb.CreateVerdictTemplateRequest
	getTemplate    *pb.CatalogItemRequest
	updateTemplate *pb.UpdateVerdictTemplateRequest
	deleteTemplate *pb.CatalogItemRequest
	queue          *pb.ListCasesRequest
	take           *pb.TakeQueueRequest
	cases          *pb.ListCasesRequest
	getCase        *pb.GetCaseRequest
	assign         *pb.AssignCaseRequest
	review         *pb.ReviewCaseRequest
	reason         *pb.ReportReason
	reasons        *pb.ListReportReasonsResponse
	reports        *pb.ListReportsResponse
	templates      *pb.ListVerdictTemplatesResponse
	template       *pb.VerdictTemplate
	queuePage      *pb.ListQueueResponse
	casePage       *pb.ListCasesResponse
	item           *pb.Case
	err            error
}

func (f *moderationAPI) ListReportReasons(_ context.Context, r *pb.ListReportReasonsRequest, _ ...grpc.CallOption) (*pb.ListReportReasonsResponse, error) {
	f.listReasons = r
	return f.reasons, f.err
}
func (f *moderationAPI) CreateReportReason(_ context.Context, r *pb.CreateReportReasonRequest, _ ...grpc.CallOption) (*pb.ReportReason, error) {
	f.createReason = r
	return f.reason, f.err
}
func (f *moderationAPI) GetReportReason(_ context.Context, r *pb.CatalogItemRequest, _ ...grpc.CallOption) (*pb.ReportReason, error) {
	f.getReason = r
	return f.reason, f.err
}
func (f *moderationAPI) UpdateReportReason(_ context.Context, r *pb.UpdateReportReasonRequest, _ ...grpc.CallOption) (*pb.ReportReason, error) {
	f.updateReason = r
	return f.reason, f.err
}
func (f *moderationAPI) DeleteReportReason(_ context.Context, r *pb.CatalogItemRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	f.deleteReason = r
	return &emptypb.Empty{}, f.err
}
func (f *moderationAPI) ListReports(_ context.Context, r *pb.ListReportsRequest, _ ...grpc.CallOption) (*pb.ListReportsResponse, error) {
	f.listReports = r
	return f.reports, f.err
}
func (f *moderationAPI) ListVerdictTemplates(_ context.Context, r *pb.ListVerdictTemplatesRequest, _ ...grpc.CallOption) (*pb.ListVerdictTemplatesResponse, error) {
	f.listTemplates = r
	return f.templates, f.err
}
func (f *moderationAPI) CreateVerdictTemplate(_ context.Context, r *pb.CreateVerdictTemplateRequest, _ ...grpc.CallOption) (*pb.VerdictTemplate, error) {
	f.createTemplate = r
	return f.template, f.err
}
func (f *moderationAPI) GetVerdictTemplate(_ context.Context, r *pb.CatalogItemRequest, _ ...grpc.CallOption) (*pb.VerdictTemplate, error) {
	f.getTemplate = r
	return f.template, f.err
}
func (f *moderationAPI) UpdateVerdictTemplate(_ context.Context, r *pb.UpdateVerdictTemplateRequest, _ ...grpc.CallOption) (*pb.VerdictTemplate, error) {
	f.updateTemplate = r
	return f.template, f.err
}
func (f *moderationAPI) DeleteVerdictTemplate(_ context.Context, r *pb.CatalogItemRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	f.deleteTemplate = r
	return &emptypb.Empty{}, f.err
}
func (f *moderationAPI) ListQueue(_ context.Context, r *pb.ListCasesRequest, _ ...grpc.CallOption) (*pb.ListQueueResponse, error) {
	f.queue = r
	return f.queuePage, f.err
}
func (f *moderationAPI) TakeQueue(_ context.Context, r *pb.TakeQueueRequest, _ ...grpc.CallOption) (*pb.Case, error) {
	f.take = r
	return f.item, f.err
}
func (f *moderationAPI) ListCases(_ context.Context, r *pb.ListCasesRequest, _ ...grpc.CallOption) (*pb.ListCasesResponse, error) {
	f.cases = r
	return f.casePage, f.err
}
func (f *moderationAPI) GetCase(_ context.Context, r *pb.GetCaseRequest, _ ...grpc.CallOption) (*pb.Case, error) {
	f.getCase = r
	return f.item, f.err
}
func (f *moderationAPI) AssignCase(_ context.Context, r *pb.AssignCaseRequest, _ ...grpc.CallOption) (*pb.Case, error) {
	f.assign = r
	return f.item, f.err
}
func (f *moderationAPI) ReviewCase(_ context.Context, r *pb.ReviewCaseRequest, _ ...grpc.CallOption) (*pb.Case, error) {
	f.review = r
	return f.item, f.err
}

func TestModerationMethods(t *testing.T) {
	api := &moderationAPI{reason: &pb.ReportReason{Id: 1, Code: "spam", Title: "Spam"}, reasons: &pb.ListReportReasonsResponse{Items: []*pb.ReportReason{{Id: 1, Code: "spam", Title: "Spam"}}}, reports: &pb.ListReportsResponse{Items: []*pb.Report{{Id: 2, ReporterId: 3, ReasonId: 1, ReasonTitle: "Spam", Description: "desc", CreatedAt: "now", Legacy: true}}, Total: 9, Page: 2, PageSize: 4}, template: &pb.VerdictTemplate{Id: 5, Title: "Reject", Text: "text", CreatedBy: 6, CreatedAt: "now"}, templates: &pb.ListVerdictTemplatesResponse{Items: []*pb.VerdictTemplate{{Id: 5, Title: "Reject", Text: "text", CreatedBy: 6, CreatedAt: "now"}}, Total: 3, Page: 1, PageSize: 2}, queuePage: &pb.ListQueueResponse{Items: []*pb.QueueItem{{Id: 7, EntityType: "mark", EntityId: 8, AuthorId: 9, Snapshot: "{}", ReportsCount: 4, CreatedAt: "now"}}, Total: 10, Page: 1, PageSize: 5}, item: &pb.Case{Id: 11, EntityType: "mark", EntityId: 12, AuthorId: 13, Snapshot: "snap", Status: "new", Type: "system", ModeratorId: 14, CreatedAt: "c", UpdatedAt: "u", Verdict: "v"}, casePage: &pb.ListCasesResponse{Items: []*pb.Case{{Id: 11, EntityType: "mark", EntityId: 12, AuthorId: 13, Snapshot: "snap", Status: "new", Type: "system", ModeratorId: 14, CreatedAt: "c", UpdatedAt: "u", Verdict: "v"}}, Total: 20, Page: 2, PageSize: 10}}
	c := &Client{api: api}
	ctx := context.Background()
	reasons, err := c.ListReportReasons(ctx)
	require.NoError(t, err)
	require.Equal(t, []ReportReason{{ID: 1, Code: "spam", Title: "Spam"}}, reasons)
	r, err := c.CreateReportReason(ctx, "Spam")
	require.NoError(t, err)
	require.Equal(t, "Spam", api.createReason.Title)
	require.Equal(t, uint(1), r.ID)
	r, err = c.GetReportReason(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, uint32(1), api.getReason.Id)
	r, err = c.UpdateReportReason(ctx, 1, "Other")
	require.NoError(t, err)
	require.Equal(t, &pb.UpdateReportReasonRequest{Id: 1, Title: "Other"}, api.updateReason)
	require.NoError(t, c.DeleteReportReason(ctx, 1))
	require.Equal(t, uint32(1), api.deleteReason.Id)
	reports, err := c.ListReports(ctx, 4, 5, 2, 6)
	require.NoError(t, err)
	require.Equal(t, &pb.ListReportsRequest{QueueId: 4, CaseId: 5, Page: 2, PageSize: 6}, api.listReports)
	require.Equal(t, int64(9), reports.Total)
	require.Equal(t, true, reports.Items[0].Legacy)
	templates, err := c.ListVerdictTemplates(ctx, 1, 2)
	require.NoError(t, err)
	require.Equal(t, int64(3), templates.Total)
	require.Equal(t, "text", templates.Items[0].Text)
	v, err := c.CreateVerdictTemplate(ctx, "Reject", "text", 6)
	require.NoError(t, err)
	require.Equal(t, &pb.CreateVerdictTemplateRequest{Title: "Reject", Text: "text", CreatedBy: 6}, api.createTemplate)
	require.Equal(t, uint(6), v.CreatedBy)
	v, err = c.GetVerdictTemplate(ctx, 5)
	require.NoError(t, err)
	require.Equal(t, uint32(5), api.getTemplate.Id)
	v, err = c.UpdateVerdictTemplate(ctx, 5, "R", "T")
	require.NoError(t, err)
	require.Equal(t, &pb.UpdateVerdictTemplateRequest{Id: 5, Title: "R", Text: "T"}, api.updateTemplate)
	require.NoError(t, c.DeleteVerdictTemplate(ctx, 5))
	require.Equal(t, uint32(5), api.deleteTemplate.Id)
	q, err := c.ListQueue(ctx, ListParams{Page: 1, PageSize: 5, EntityType: "mark"})
	require.NoError(t, err)
	require.Equal(t, &pb.ListCasesRequest{Page: 1, PageSize: 5, EntityType: "mark"}, api.queue)
	require.Equal(t, int64(4), q.Items[0].ReportsCount)
	item, err := c.TakeQueue(ctx, 7, 8)
	require.NoError(t, err)
	require.Equal(t, &pb.TakeQueueRequest{Id: 7, ModeratorId: 8}, api.take)
	require.Equal(t, "v", item.Verdict)
	cases, err := c.ListCases(ctx, ListParams{Page: 2, PageSize: 10, Status: "new", EntityType: "mark"})
	require.NoError(t, err)
	require.Equal(t, int64(20), cases.Total)
	require.Equal(t, "new", api.cases.Status)
	item, err = c.GetCase(ctx, 11)
	require.NoError(t, err)
	require.Equal(t, uint32(11), api.getCase.Id)
	item, err = c.AssignCase(ctx, 11, 14, 15)
	require.NoError(t, err)
	require.Equal(t, &pb.AssignCaseRequest{Id: 11, ModeratorId: 14, AssignedBy: 15}, api.assign)
	item, err = c.ReviewCase(ctx, 11, 14, "rejected", "no")
	require.NoError(t, err)
	require.Equal(t, &pb.ReviewCaseRequest{Id: 11, ModeratorId: 14, Status: "rejected", Verdict: "no"}, api.review)
	for _, tc := range []struct {
		code   codes.Code
		target error
	}{{codes.NotFound, ErrCaseNotFound}, {codes.FailedPrecondition, ErrCaseConflict}, {codes.InvalidArgument, ErrInvalidRequest}, {codes.PermissionDenied, ErrForbidden}, {codes.Unavailable, ErrServiceUnavailable}, {codes.DeadlineExceeded, ErrServiceUnavailable}} {
		api.err = status.Error(tc.code, "failed")
		_, err = c.GetCase(ctx, 11)
		require.ErrorIs(t, err, tc.target)
		_, err = c.ListCases(ctx, ListParams{})
		require.ErrorIs(t, err, tc.target)
		_, err = c.ListReportReasons(ctx)
		require.ErrorIs(t, err, tc.target)
		require.ErrorIs(t, c.DeleteVerdictTemplate(ctx, 1), tc.target)
	}
	api.err = errors.New("plain")
	_, err = c.GetCase(ctx, 1)
	require.EqualError(t, err, "plain")
}
func TestModerationNewClientClose(t *testing.T) {
	c, err := NewClient(Config{Address: "passthrough:///unused"})
	require.NoError(t, err)
	require.NoError(t, c.Close())
}
