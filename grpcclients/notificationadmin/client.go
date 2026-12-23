// Package notificationadmin — клиент NotificationAdminService
// notification-service. Ходит сюда только admin-service.
package notificationadmin

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	pb "github.com/PinLightTeam/pnl-proto/pkg/pb/notificationadmin"
)

type Config struct {
	Address string        `yaml:"address" env:"NOTIFICATION_ADMIN_ADDRESS"`
	Timeout time.Duration `yaml:"timeout" env:"NOTIFICATION_ADMIN_TIMEOUT" env-default:"10s"`
}

type Client struct {
	conn    *grpc.ClientConn
	api     pb.NotificationAdminServiceClient
	timeout time.Duration
}

func NewClient(cfg Config) (*Client, error) {
	conn, err := grpc.NewClient(cfg.Address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("could not connect to NotificationAdminService: %w", err)
	}
	return &Client{
		conn:    conn,
		api:     pb.NewNotificationAdminServiceClient(conn),
		timeout: cfg.Timeout,
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

var (
	ErrServiceUnavailable = errors.New("notification-service unavailable")
	// ErrNoDevices — у пользователя нет зарегистрированных устройств.
	ErrNoDevices = errors.New("user has no devices")
	// ErrBroadcastInProgress — предыдущая рассылка ещё идёт.
	ErrBroadcastInProgress = errors.New("broadcast in progress")
	ErrInvalidRequest      = errors.New("invalid push request")
)

type Push struct {
	Title string
	Body  string
	Data  map[string]string
}

type SendResult struct {
	Devices int
	Sent    int
	Failed  int
	Skipped int
}

func (c *Client) SendToUser(ctx context.Context, userID uint, p Push) (SendResult, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.api.SendToUser(ctx, &pb.SendToUserRequest{
		UserId: uint32(userID),
		Push:   toProto(p),
	})
	if err != nil {
		return SendResult{}, wrapErr(err)
	}

	return SendResult{
		Devices: int(res.GetDevices()),
		Sent:    int(res.GetSent()),
		Failed:  int(res.GetFailed()),
		Skipped: int(res.GetSkipped()),
	}, nil
}

// Broadcast запускает рассылку всем и возвращает число устройств
// с включёнными уведомлениями. Доставка идёт в фоне.
func (c *Client) Broadcast(ctx context.Context, p Push) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.api.Broadcast(ctx, &pb.BroadcastRequest{Push: toProto(p)})
	if err != nil {
		return 0, wrapErr(err)
	}
	return int(res.GetDevices()), nil
}

func toProto(p Push) *pb.Push {
	return &pb.Push{Title: p.Title, Body: p.Body, Data: p.Data}
}

func wrapErr(err error) error {
	switch status.Code(err) {
	case codes.NotFound:
		return fmt.Errorf("%w: %s", ErrNoDevices, status.Convert(err).Message())
	case codes.FailedPrecondition:
		return fmt.Errorf("%w: %s", ErrBroadcastInProgress, status.Convert(err).Message())
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalidRequest, status.Convert(err).Message())
	case codes.Unavailable, codes.DeadlineExceeded:
		return fmt.Errorf("%w: %s", ErrServiceUnavailable, status.Convert(err).Message())
	default:
		return err
	}
}
