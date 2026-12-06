package feereceiver

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/SapphireDAOO/contract-api/proto/feereceiverpb"
)

const callTimeout = 25 * time.Second

type Client struct {
	conn   *grpc.ClientConn
	client pb.FeeReceiverClient
	target string
}

type bearerToken string

func (t bearerToken) GetRequestMetadata(context.Context, ...string) (map[string]string, error) {
	return map[string]string{"authorization": "Bearer " + string(t)}, nil
}

func (bearerToken) RequireTransportSecurity() bool { return false }

func NewClient(target, token string) (*Client, error) {
	if token == "" {
		return nil, ErrMissingToken
	}

	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithPerRPCCredentials(bearerToken(token)))
	if err != nil {
		return nil, fmt.Errorf("%w at %s: %w", ErrConnect, target, err)
	}

	return &Client{conn: conn, client: pb.NewFeeReceiverClient(conn), target: target}, nil
}

func (c *Client) Create(ctx context.Context, in *pb.CreateFeeReceiversRequest) (*pb.CreateFeeReceiversResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	return c.client.CreateFeeReceivers(ctx, in)
}

func (c *Client) Target() string { return c.target }

func (c *Client) Close() error { return c.conn.Close() }
