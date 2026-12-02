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

func NewRoomClient(addr string, extra ...grpc.DialOption) (*RoomClient, error) {
	tlsCfg, err := tlsconf.Client("back")
	if err != nil {
		return nil, err
	}
	opts := append([]grpc.DialOption{grpc.WithTransportCredentials(credentials.NewTLS(tlsCfg))}, extra...)
	conn, err := grpc.NewClient(addr, opts...)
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
