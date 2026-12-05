package catalog

import (
	"context"

	"google.golang.org/grpc"

	"musicshop/gateway/adapters/internal/rpcclient"
	"musicshop/gateway/core"
	pb "musicshop/proto/catalog/v1"
)

type Client struct {
	conn *grpc.ClientConn
	rpc  pb.CatalogClient
}

func New(conn *grpc.ClientConn) *Client          { return &Client{conn: conn, rpc: pb.NewCatalogClient(conn)} }
func (c *Client) Ping(ctx context.Context) error { return rpcclient.Ping(ctx, c.conn) }
func product(p *pb.Product) core.Product {
	return core.Product{ID: p.GetId(), Name: p.GetName(), Description: p.GetDescription(), ImageURL: p.GetImageUrl(),
		PriceMinor: p.GetPriceMinor(), Currency: p.GetCurrency(), Stock: p.GetStock(), Reserved: p.GetReserved(), Available: p.GetAvailable(), Version: p.GetVersion()}
}
func message(p core.Product) *pb.Product {
	return &pb.Product{Id: p.ID, Name: p.Name, Description: p.Description, ImageUrl: p.ImageURL, PriceMinor: p.PriceMinor,
		Currency: p.Currency, Stock: p.Stock, Version: p.Version}
}
func (c *Client) List(ctx context.Context, q string, limit, offset int) (core.ProductPage, error) {
	v, err := c.rpc.ListProducts(rpcclient.Context(ctx), &pb.ListProductsRequest{Query: q, Limit: int32(limit), Offset: int32(offset)})
	if err != nil {
		return core.ProductPage{}, err
	}
	result := core.ProductPage{Total: v.Total, Items: []core.Product{}}
	for _, p := range v.Items {
		result.Items = append(result.Items, product(p))
	}
	return result, nil
}
func (c *Client) Get(ctx context.Context, id string) (core.Product, error) {
	v, err := c.rpc.GetProduct(rpcclient.Context(ctx), &pb.ProductID{Id: id})
	return product(v), err
}
func (c *Client) Create(ctx context.Context, p core.Product) (core.Product, error) {
	v, err := c.rpc.CreateProduct(rpcclient.Context(ctx), message(p))
	return product(v), err
}
func (c *Client) Update(ctx context.Context, p core.Product, version int64) (core.Product, error) {
	v, err := c.rpc.UpdateProduct(rpcclient.Context(ctx), &pb.UpdateProductRequest{Product: message(p), ExpectedVersion: version})
	return product(v), err
}
