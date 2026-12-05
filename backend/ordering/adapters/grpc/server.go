package grpcadapter

import (
	"context"

	"musicshop/internal/platform/rpc"
	"musicshop/ordering/core"
	pb "musicshop/proto/ordering/v1"
)

type Server struct {
	pb.UnimplementedOrderingServer
	service core.Orders
}

func New(s core.Orders) *Server { return &Server{service: s} }
func Cart(c core.Cart) *pb.Cart {
	v := &pb.Cart{Version: c.Version, TotalMinor: c.TotalMinor, Currency: c.Currency}
	for _, i := range c.Items {
		v.Items = append(v.Items, &pb.CartItem{ProductId: i.ProductID, Name: i.Name, Quantity: i.Quantity, PriceMinor: i.PriceMinor, Available: i.Available})
	}
	return v
}
func Order(o core.Order) *pb.Order {
	v := &pb.Order{Id: o.ID, UserId: o.UserID, TotalMinor: o.TotalMinor, Currency: o.Currency, Status: o.Status, PaymentId: o.PaymentID, ConfirmationUrl: o.ConfirmationURL, PaymentPhase: o.Phase, CreatedAt: o.CreatedAt.Unix(), PaymentMessage: o.PaymentMessage}
	for _, i := range o.Items {
		v.Items = append(v.Items, &pb.OrderItem{ProductId: i.ProductID, Name: i.Name, Quantity: i.Quantity, PriceMinor: i.PriceMinor})
	}
	return v
}
func user(ctx context.Context) (string, error) { p, err := rpc.User(ctx); return p.ID, err }
func (s *Server) GetCart(ctx context.Context, r *pb.Empty) (*pb.Cart, error) {
	u, err := user(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.service.GetCart(ctx, u)
	return Cart(v), err
}
func (s *Server) ChangeCart(ctx context.Context, r *pb.ChangeCartRequest) (*pb.Cart, error) {
	u, err := user(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.service.ChangeCart(ctx, u, r.ProductId, r.Operation, r.Quantity)
	return Cart(v), err
}
func (s *Server) Checkout(ctx context.Context, r *pb.CheckoutRequest) (*pb.Order, error) {
	u, err := user(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.service.Checkout(ctx, u, r.IdempotencyKey, r.CartVersion)
	return Order(v), err
}
func (s *Server) GetOrder(ctx context.Context, r *pb.OrderID) (*pb.Order, error) {
	u, err := user(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.service.GetOrder(ctx, u, r.Id)
	return Order(v), err
}
func (s *Server) ListOrders(ctx context.Context, r *pb.Empty) (*pb.Orders, error) {
	u, err := user(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.service.ListOrders(ctx, u)
	result := &pb.Orders{}
	for _, o := range v {
		result.Items = append(result.Items, Order(o))
	}
	return result, err
}
func (s *Server) StartPayment(ctx context.Context, r *pb.OrderID) (*pb.Order, error) {
	u, err := user(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.service.StartPayment(ctx, u, r.Id)
	return Order(v), err
}
