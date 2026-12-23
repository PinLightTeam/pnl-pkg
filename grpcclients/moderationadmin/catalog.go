package moderationadmin

import (
	"context"

	pb "github.com/PinLightTeam/pnl-proto/pkg/pb/moderationadmin"
)

func (c *Client) GetReportReason(ctx context.Context, id uint) (ReportReason, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	item, err := c.api.GetReportReason(ctx, &pb.CatalogItemRequest{Id: uint32(id)})
	if err != nil {
		return ReportReason{}, wrapErr(err)
	}
	return reportReasonFromProto(item), nil
}

func (c *Client) UpdateReportReason(ctx context.Context, id uint, title string) (ReportReason, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	item, err := c.api.UpdateReportReason(ctx, &pb.UpdateReportReasonRequest{Id: uint32(id), Title: title})
	if err != nil {
		return ReportReason{}, wrapErr(err)
	}
	return reportReasonFromProto(item), nil
}

func (c *Client) DeleteReportReason(ctx context.Context, id uint) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	_, err := c.api.DeleteReportReason(ctx, &pb.CatalogItemRequest{Id: uint32(id)})
	if err != nil {
		return wrapErr(err)
	}
	return nil
}

func (c *Client) GetVerdictTemplate(ctx context.Context, id uint) (VerdictTemplate, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	item, err := c.api.GetVerdictTemplate(ctx, &pb.CatalogItemRequest{Id: uint32(id)})
	if err != nil {
		return VerdictTemplate{}, wrapErr(err)
	}
	return verdictTemplateFromProto(item), nil
}

func (c *Client) UpdateVerdictTemplate(ctx context.Context, id uint, title, text string) (VerdictTemplate, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	item, err := c.api.UpdateVerdictTemplate(ctx, &pb.UpdateVerdictTemplateRequest{Id: uint32(id), Title: title, Text: text})
	if err != nil {
		return VerdictTemplate{}, wrapErr(err)
	}
	return verdictTemplateFromProto(item), nil
}

func (c *Client) DeleteVerdictTemplate(ctx context.Context, id uint) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	_, err := c.api.DeleteVerdictTemplate(ctx, &pb.CatalogItemRequest{Id: uint32(id)})
	if err != nil {
		return wrapErr(err)
	}
	return nil
}
