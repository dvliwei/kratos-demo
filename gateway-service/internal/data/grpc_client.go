package data

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	kgrpc "github.com/go-kratos/kratos/v2/transport/grpc"
	"google.golang.org/grpc"
)

func dialInsecure(endpoint string) *grpc.ClientConn {
	conn, err := kgrpc.DialInsecure(context.Background(),
		kgrpc.WithEndpoint(endpoint),
		kgrpc.WithTimeout(2*time.Second),
		kgrpc.WithMiddleware(recovery.Recovery(), tracing.Client()),
	)
	if err != nil {
		panic(err)
	}
	return conn
}
