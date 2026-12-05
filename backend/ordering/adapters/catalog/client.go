package catalog

import (
	"context"

	"google.golang.org/grpc"

	"musicshop/ordering/core"
	pb "musicshop/proto/catalog/v1"
)

type Client struct{ rpc pb.CatalogClient }

func New(conn *grpc.ClientConn) *Client { return &Client{rpc: pb.NewCatalogClient(conn)} }
func (c *Client) Products(ctx context.Context, ids []string) ([]core.Product, error) {
	v, err := c.rpc.GetProducts(ctx, &pb.ProductIDs{Ids: ids})
	if err != nil {
		return nil, err
	}
	items := []core.Product{}
	for _, p := range v.Items {
		items = append(items, core.Product{ID: p.Id, Name: p.Name, PriceMinor: p.PriceMinor, Currency: p.Currency, Available: p.Available})
	}
	return items, nil
}
func (c *Client) Reserve(ctx context.Context, id string, items []core.Line) (string, error) {
	r := &pb.ReserveRequest{OrderId: id}
	for _, i := range items {
		r.Items = append(r.Items, &pb.Quantity{ProductId: i.ProductID, Quantity: i.Quantity})
	}
	v, err := c.rpc.Reserve(ctx, r)
	if err != nil {
		return "", err
	}
	return v.Status, nil
}
func (c *Client) Confirm(ctx context.Context, id string) error {
	_, err := c.rpc.Confirm(ctx, &pb.ReservationID{OrderId: id})
	return err
}
func (c *Client) Release(ctx context.Context, id string) error {
	_, err := c.rpc.Release(ctx, &pb.ReservationID{OrderId: id})
	return err
}
