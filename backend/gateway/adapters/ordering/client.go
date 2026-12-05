package ordering

import (
	"context"
	"time"

	"google.golang.org/grpc"

	"musicshop/gateway/adapters/internal/rpcclient"
	"musicshop/gateway/core"
	pb "musicshop/proto/ordering/v1"
)

type Client struct {
	conn *grpc.ClientConn
	rpc  pb.OrderingClient
}

func New(conn *grpc.ClientConn) *Client          { return &Client{conn: conn, rpc: pb.NewOrderingClient(conn)} }
func (c *Client) Ping(ctx context.Context) error { return rpcclient.Ping(ctx, c.conn) }
func cart(v *pb.Cart) core.Cart {
	c := core.Cart{Version: v.GetVersion(), TotalMinor: v.GetTotalMinor(), Currency: v.GetCurrency(), Items: []core.CartItem{}}
	for _, i := range v.GetItems() {
		c.Items = append(c.Items, core.CartItem{ProductID: i.ProductId, Name: i.Name, Quantity: i.Quantity, PriceMinor: i.PriceMinor, Available: i.Available})
	}
	return c
}
func order(v *pb.Order) core.Order {
	o := core.Order{ID: v.GetId(), UserID: v.GetUserId(), Currency: v.GetCurrency(), Status: v.GetStatus(), PaymentID: v.GetPaymentId(),
		ConfirmationURL: v.GetConfirmationUrl(), PaymentMessage: v.GetPaymentMessage(), TotalMinor: v.GetTotalMinor(), CreatedAt: time.Unix(v.GetCreatedAt(), 0).UTC(), Items: []core.OrderItem{}}
	for _, i := range v.GetItems() {
		o.Items = append(o.Items, core.OrderItem{ProductID: i.ProductId, Name: i.Name, Quantity: i.Quantity, PriceMinor: i.PriceMinor})
	}
	return o
}
func (c *Client) GetCart(ctx context.Context) (core.Cart, error) {
	v, err := c.rpc.GetCart(rpcclient.Context(ctx), &pb.Empty{})
	return cart(v), err
}
func (c *Client) ChangeCart(ctx context.Context, product, operation string, quantity int64) (core.Cart, error) {
	v, err := c.rpc.ChangeCart(rpcclient.Context(ctx), &pb.ChangeCartRequest{ProductId: product, Operation: operation, Quantity: quantity})
	return cart(v), err
}
func (c *Client) Checkout(ctx context.Context, key string, version int64) (core.Order, error) {
	v, err := c.rpc.Checkout(rpcclient.Context(ctx), &pb.CheckoutRequest{IdempotencyKey: key, CartVersion: version})
	return order(v), err
}
func (c *Client) GetOrder(ctx context.Context, id string) (core.Order, error) {
	v, err := c.rpc.GetOrder(rpcclient.Context(ctx), &pb.OrderID{Id: id})
	return order(v), err
}
func (c *Client) ListOrders(ctx context.Context) ([]core.Order, error) {
	v, err := c.rpc.ListOrders(rpcclient.Context(ctx), &pb.Empty{})
	if err != nil {
		return nil, err
	}
	items := []core.Order{}
	for _, o := range v.Items {
		items = append(items, order(o))
	}
	return items, nil
}
func (c *Client) StartPayment(ctx context.Context, id string) (core.Order, error) {
	v, err := c.rpc.StartPayment(rpcclient.Context(ctx), &pb.OrderID{Id: id})
	return order(v), err
}
