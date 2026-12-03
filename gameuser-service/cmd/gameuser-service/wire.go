//go:build wireinject

package main

import (
	"gameuser-service/internal/biz"
	"gameuser-service/internal/conf"
	"gameuser-service/internal/data"
	"gameuser-service/internal/pkg/idgen"
	"gameuser-service/internal/server"
	"gameuser-service/internal/service"
	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

func wireApp(*conf.Server, *conf.Data, *idgen.Generator, *conf.Auth, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(biz.ProviderSet, data.ProviderSet, service.ProviderSet, server.ProviderSet, newApp))
}
