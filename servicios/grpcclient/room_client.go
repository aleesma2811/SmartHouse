package grpcclient

import (
	"context"
	"time"

	"github.com/servicios/pb"
	"github.com/servicios/tlsconf"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

type RoomClient struct {
	conn   *grpc.ClientConn
	client pb.RoomServiceClient
}

// Certificado que valida que el cliente sea back
func NewRoomClient(addr string) (*RoomClient, error) {
	tlsCfg, err := tlsconf.Client("back")
	if err != nil {
		return nil, err
	}
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(credentials.NewTLS(tlsCfg)))
	if err != nil {
		return nil, err
	}
	return &RoomClient{conn: conn, client: pb.NewRoomServiceClient(conn)}, nil
}

func (c *RoomClient) Exists(ctx context.Context, id uint) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	resp, err := c.client.RoomExists(ctx, &pb.GetRoomRequest{Id: uint32(id)})
	if err != nil {
		return false, err
	}
	return resp.GetExists(), nil
}

func (c *RoomClient) Close() error {
	return c.conn.Close()
}
