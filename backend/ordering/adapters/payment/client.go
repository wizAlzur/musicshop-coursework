package payment

import (
	"context"

	"google.golang.org/grpc"

	"musicshop/ordering/core"
	pb "musicshop/proto/payment/v1"
)

type Client struct{ rpc pb.PaymentsClient }

func New(conn *grpc.ClientConn) *Client { return &Client{rpc: pb.NewPaymentsClient(conn)} }
func convert(p *pb.Payment) core.Payment {
	return core.Payment{ID: p.Id, Status: p.Status, ConfirmationURL: p.ConfirmationUrl}
}
func (c *Client) Ensure(ctx context.Context, id string, amount int64, currency string) (core.Payment, error) {
	p, err := c.rpc.EnsurePayment(ctx, &pb.EnsurePaymentRequest{OrderId: id, AmountMinor: amount, Currency: currency})
	if err != nil {
		return core.Payment{}, err
	}
	return convert(p), nil
}
func (c *Client) Get(ctx context.Context, id string) (core.Payment, error) {
	p, err := c.rpc.GetPayment(ctx, &pb.PaymentOrderID{OrderId: id})
	if err != nil {
		return core.Payment{}, err
	}
	return convert(p), nil
}
