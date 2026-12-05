package grpcadapter

import (
	"context"

	"musicshop/payment/core"
	pb "musicshop/proto/payment/v1"
)

type Server struct {
	pb.UnimplementedPaymentsServer
	service core.Payments
}

func New(s core.Payments) *Server { return &Server{service: s} }
func Payment(p core.Operation) *pb.Payment {
	return &pb.Payment{Id: p.ID, OrderId: p.OrderID, AmountMinor: p.AmountMinor, Currency: p.Currency, Status: p.Status, ProviderId: p.ProviderID, ConfirmationUrl: p.ConfirmationURL}
}
func (s *Server) EnsurePayment(ctx context.Context, r *pb.EnsurePaymentRequest) (*pb.Payment, error) {
	p, err := s.service.Ensure(ctx, r.OrderId, r.AmountMinor, r.Currency)
	return Payment(p), err
}
func (s *Server) GetPayment(ctx context.Context, r *pb.PaymentOrderID) (*pb.Payment, error) {
	p, err := s.service.Get(ctx, r.OrderId)
	return Payment(p), err
}
