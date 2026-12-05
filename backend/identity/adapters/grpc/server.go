package grpcadapter

import (
	"context"

	"musicshop/identity/core"
	pb "musicshop/proto/identity/v1"
)

type Server struct {
	pb.UnimplementedIdentityServer
	service core.Accounts
}

func New(s core.Accounts) *Server { return &Server{service: s} }
func User(u core.User) *pb.User {
	return &pb.User{Id: u.ID, Email: u.Email, Name: u.Name, Role: u.Role}
}
func (s *Server) Register(ctx context.Context, r *pb.RegisterRequest) (*pb.User, error) {
	u, err := s.service.Register(ctx, r.Email, r.Password, r.Name)
	return User(u), err
}
func (s *Server) Login(ctx context.Context, r *pb.LoginRequest) (*pb.Session, error) {
	v, err := s.service.Login(ctx, r.Email, r.Password)
	return &pb.Session{User: User(v.User), Token: v.Token, ExpiresAt: v.ExpiresAt.Unix()}, err
}
func (s *Server) Authenticate(ctx context.Context, r *pb.TokenRequest) (*pb.User, error) {
	u, err := s.service.Authenticate(ctx, r.Token)
	return User(u), err
}
func (s *Server) Logout(ctx context.Context, r *pb.TokenRequest) (*pb.Empty, error) {
	return &pb.Empty{}, s.service.Logout(ctx, r.Token)
}
