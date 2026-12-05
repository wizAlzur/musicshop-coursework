package grpcadapter

import (
	"context"

	"musicshop/catalog/core"
	"musicshop/internal/platform/rpc"
	pb "musicshop/proto/catalog/v1"
)

type Server struct {
	pb.UnimplementedCatalogServer
	service core.Products
}

func New(s core.Products) *Server { return &Server{service: s} }
func Product(p core.Product) *pb.Product {
	return &pb.Product{Id: p.ID, Name: p.Name, Description: p.Description, ImageUrl: p.ImageURL, PriceMinor: p.PriceMinor, Currency: p.Currency, Stock: p.Stock, Reserved: p.Reserved, Available: p.Available, Version: p.Version}
}
func domain(p *pb.Product) core.Product {
	if p == nil {
		return core.Product{}
	}
	return core.Product{ID: p.Id, Name: p.Name, Description: p.Description, ImageURL: p.ImageUrl, PriceMinor: p.PriceMinor, Currency: p.Currency, Stock: p.Stock}
}
func (s *Server) ListProducts(ctx context.Context, r *pb.ListProductsRequest) (*pb.Products, error) {
	p, err := s.service.List(ctx, r.Query, int(r.Limit), int(r.Offset))
	result := &pb.Products{Total: p.Total}
	for _, i := range p.Items {
		result.Items = append(result.Items, Product(i))
	}
	return result, err
}
func (s *Server) GetProduct(ctx context.Context, r *pb.ProductID) (*pb.Product, error) {
	p, err := s.service.Get(ctx, r.Id)
	return Product(p), err
}
func (s *Server) GetProducts(ctx context.Context, r *pb.ProductIDs) (*pb.Products, error) {
	p, err := s.service.GetMany(ctx, r.Ids)
	result := &pb.Products{}
	for _, i := range p {
		result.Items = append(result.Items, Product(i))
	}
	return result, err
}
func (s *Server) CreateProduct(ctx context.Context, r *pb.Product) (*pb.Product, error) {
	if err := rpc.RequireCaller(ctx, "gateway"); err != nil {
		return nil, err
	}
	p, err := s.service.Create(ctx, rpc.Actor(ctx).Role, domain(r))
	return Product(p), err
}
func (s *Server) UpdateProduct(ctx context.Context, r *pb.UpdateProductRequest) (*pb.Product, error) {
	if err := rpc.RequireCaller(ctx, "gateway"); err != nil {
		return nil, err
	}
	p, err := s.service.Update(ctx, rpc.Actor(ctx).Role, domain(r.Product), r.ExpectedVersion)
	return Product(p), err
}
func (s *Server) Reserve(ctx context.Context, r *pb.ReserveRequest) (*pb.Reservation, error) {
	if err := rpc.RequireCaller(ctx, "ordering"); err != nil {
		return nil, err
	}
	items := []core.Item{}
	for _, i := range r.Items {
		items = append(items, core.Item{ProductID: i.ProductId, Quantity: i.Quantity})
	}
	v, err := s.service.Reserve(ctx, r.OrderId, items)
	return &pb.Reservation{OrderId: v.OrderID, Status: v.Status}, err
}
func (s *Server) Confirm(ctx context.Context, r *pb.ReservationID) (*pb.Reservation, error) {
	return s.finalize(ctx, r, "confirmed")
}
func (s *Server) Release(ctx context.Context, r *pb.ReservationID) (*pb.Reservation, error) {
	return s.finalize(ctx, r, "released")
}
func (s *Server) finalize(ctx context.Context, r *pb.ReservationID, target string) (*pb.Reservation, error) {
	if err := rpc.RequireCaller(ctx, "ordering"); err != nil {
		return nil, err
	}
	v, err := s.service.Finalize(ctx, r.OrderId, target)
	return &pb.Reservation{OrderId: v.OrderID, Status: v.Status}, err
}
