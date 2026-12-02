package grpcclient

import (
	"context"
	"time"

	"github.com/back/pb"
	"github.com/back/tlsconf"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

type InmuebleClient struct {
	conn   *grpc.ClientConn
	client pb.InmuebleServiceClient
}

// Certificado que valida que el cliente sea inmuebles
func NewInmuebleClient(addr string, extra ...grpc.DialOption) (*InmuebleClient, error) {
	tlsCfg, err := tlsconf.Client("inmuebles")
	if err != nil {
		return nil, err
	}
	opts := append([]grpc.DialOption{grpc.WithTransportCredentials(credentials.NewTLS(tlsCfg))}, extra...)
	conn, err := grpc.NewClient(addr, opts...)
	if err != nil {
		return nil, err
	}
	return &InmuebleClient{conn: conn, client: pb.NewInmuebleServiceClient(conn)}, nil
}

func (c *InmuebleClient) Exists(ctx context.Context, id uint) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	resp, err := c.client.InmuebleExists(ctx, &pb.GetInmuebleRequest{Id: uint32(id)})
	if err != nil {
		return false, err
	}
	return resp.GetExists(), nil
}

func (c *InmuebleClient) Close() error {
	return c.conn.Close()
}
