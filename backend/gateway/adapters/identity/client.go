package identity

import (
	"context"
	"time"

	"google.golang.org/grpc"

	"musicshop/gateway/adapters/internal/rpcclient"
	"musicshop/gateway/core"
	pb "musicshop/proto/identity/v1"
)

type Client struct {
	conn *grpc.ClientConn
	rpc  pb.IdentityClient
}

func New(conn *grpc.ClientConn) *Client          { return &Client{conn: conn, rpc: pb.NewIdentityClient(conn)} }
func (c *Client) Ping(ctx context.Context) error { return rpcclient.Ping(ctx, c.conn) }
func user(u *pb.User) core.User {
	return core.User{ID: u.GetId(), Email: u.GetEmail(), Name: u.GetName(), Role: u.GetRole()}
}
func (c *Client) Register(ctx context.Context, email, password, name string) (core.User, error) {
	v, err := c.rpc.Register(ctx, &pb.RegisterRequest{Email: email, Password: password, Name: name})
	return user(v), err
}
func (c *Client) Login(ctx context.Context, email, password string) (core.Session, error) {
	v, err := c.rpc.Login(ctx, &pb.LoginRequest{Email: email, Password: password})
	if err != nil {
		return core.Session{}, err
	}
	return core.Session{User: user(v.User), Token: v.Token, ExpiresAt: time.Unix(v.ExpiresAt, 0).UTC()}, nil
}
func (c *Client) Authenticate(ctx context.Context, token string) (core.User, error) {
	v, err := c.rpc.Authenticate(ctx, &pb.TokenRequest{Token: token})
	return user(v), err
}
func (c *Client) Logout(ctx context.Context, token string) error {
	_, err := c.rpc.Logout(ctx, &pb.TokenRequest{Token: token})
	return err
}
