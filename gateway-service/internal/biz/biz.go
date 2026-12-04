package biz

import "github.com/google/wire"

// ProviderSet is biz providers.
// 业务逻辑层提供者
var ProviderSet = wire.NewSet(NewGreeterUsecase, NewUserUsecase, NewGameAppUseCase, NewDeviceUseCase, NewGameUserUseCase, NewGamePayUseCase)
