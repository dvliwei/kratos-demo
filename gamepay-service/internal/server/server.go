package server

import (
	"net/http"

	v1 "gamepay-service/api/gamepay/v1"
	"gamepay-service/internal/conf"
	"gamepay-service/internal/service"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	kgrpc "github.com/go-kratos/kratos/v2/transport/grpc"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(NewGRPCServer, NewHTTPServer)

func NewGRPCServer(c *conf.Server, s *service.GamePayService, logger log.Logger) *kgrpc.Server {
	opts := []kgrpc.ServerOption{kgrpc.Middleware(recovery.Recovery(), tracing.Server()), kgrpc.Logger(logger), kgrpc.DisableReflection()}
	if c.GetGrpc().GetNetwork() != "" {
		opts = append(opts, kgrpc.Network(c.Grpc.Network))
	}
	if c.GetGrpc().GetAddr() != "" {
		opts = append(opts, kgrpc.Address(c.Grpc.Addr))
	}
	if c.GetGrpc().GetTimeout() != nil {
		opts = append(opts, kgrpc.Timeout(c.Grpc.Timeout.AsDuration()))
	}
	srv := kgrpc.NewServer(opts...)
	v1.RegisterGamePayServer(srv, s)
	return srv
}
func NewHTTPServer(c *conf.Server, s *service.GamePayService, logger log.Logger) *khttp.Server {
	opts := []khttp.ServerOption{khttp.Middleware(recovery.Recovery(), tracing.Server()), khttp.Logger(logger)}
	if c.GetHttp().GetNetwork() != "" {
		opts = append(opts, khttp.Network(c.Http.Network))
	}
	if c.GetHttp().GetAddr() != "" {
		opts = append(opts, khttp.Address(c.Http.Addr))
	}
	if c.GetHttp().GetTimeout() != nil {
		opts = append(opts, khttp.Timeout(c.Http.Timeout.AsDuration()))
	}
	srv := khttp.NewServer(opts...)
	srv.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return srv
}
