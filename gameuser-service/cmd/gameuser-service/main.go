package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"gameuser-service/internal/conf"
	"gameuser-service/internal/pkg/idgen"
	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"
)

var Name = "gameuser-service"
var Version = "dev"

func newApp(logger log.Logger, gs *grpc.Server, hs *http.Server) *kratos.App {
	host, _ := os.Hostname()
	return kratos.New(kratos.ID(fmt.Sprintf("%s-%s-%d", Name, host, os.Getpid())), kratos.Name(Name), kratos.Version(Version), kratos.Logger(logger), kratos.Server(gs, hs), kratos.StopTimeout(10*time.Second))
}
func main() {
	path := flag.String("conf", "./configs/config.yaml", "configuration file or directory")
	flag.Parse()
	logger := log.With(log.NewStdLogger(os.Stdout), "ts", log.DefaultTimestamp, "caller", log.DefaultCaller, "service.name", Name, "service.version", Version, "trace.id", tracing.TraceID(), "span.id", tracing.SpanID())
	if err := run(*path, logger); err != nil {
		log.NewHelper(logger).Error(err)
		os.Exit(1)
	}
}
func run(path string, logger log.Logger) error {
	c := config.New(config.WithSource(file.NewSource(path)))
	defer c.Close()
	if err := c.Load(); err != nil {
		return err
	}
	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		return err
	}
	if secret, ok := os.LookupEnv("GAMEUSER_JWT_SECRET"); ok {
		if bc.Auth == nil {
			bc.Auth = &conf.Auth{}
		}
		bc.Auth.JwtSecret = secret
	}
	if source, ok := os.LookupEnv("GAMEUSER_MYSQL_DSN"); ok {
		if bc.Data == nil {
			bc.Data = &conf.Data{}
		}
		if bc.Data.Database == nil {
			bc.Data.Database = &conf.Data_Database{Driver: "mysql"}
		}
		bc.Data.Database.Source = source
	}
	if node, ok := os.LookupEnv("GAMEUSER_NODE_ID"); ok {
		value, err := strconv.ParseInt(node, 10, 64)
		if err != nil {
			return fmt.Errorf("GAMEUSER_NODE_ID must be an integer")
		}
		bc.NodeId = value
	}
	if bc.Server.GetHttp().GetAddr() == "" || bc.Server.GetGrpc().GetAddr() == "" {
		return fmt.Errorf("server.http.addr and server.grpc.addr are required")
	}
	ids, err := idgen.New(bc.NodeId)
	if err != nil {
		return err
	}
	app, cleanup, err := wireApp(bc.Server, bc.Data, ids, bc.Auth, logger)
	if err != nil {
		return err
	}
	defer cleanup()
	return app.Run()
}
