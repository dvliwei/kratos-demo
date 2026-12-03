# P0 修复方案（按顺序照做）

目标：让 5 个模块脱离 go.work 也能独立编译、device-service 真正可用、网关走 Kratos 客户端链路。

改动顺序：**0 端口 → 1 模块边界 → 2 device 接线 → 3 客户端治理**。每步末尾都有验证命令，别跳步。

---

## 步骤 0：先解端口冲突

不改这个，后面联调会连错服务。`device-service` 的 8000 与 user-service 撞，9300 与 accesslog-service 撞；而 gateway 的 `clients.device.endpoint` 恰好也是 9300 —— 也就是说设备请求现在会打到只注册了 Greeter 的 accesslog 上。

| 文件 | 当前 | 改成 |
|---|---|---|
| `device-service/configs/config.yaml` | http `0.0.0.0:8000` / grpc `0.0.0.0:9300` | `0.0.0.0:8100` / `0.0.0.0:9400` |
| `gateway-service/configs/config.yaml` | `clients.device.endpoint: 127.0.0.1:9300` | `127.0.0.1:9400` |
| `gateway-service/configs/config.docker.yaml` | `host.docker.internal:9300` | `host.docker.internal:9400` |
| `gateway-service/internal/data/device.go` | 默认 `endpoint := "127.0.0.1:9300"` | `127.0.0.1:9400` |
| `k8s/kustomization.yaml` | 缺 device-service | `resources` 加 `- device-service.yaml` |
| `k8s/device-service.yaml` | 不存在 | 复制 `k8s/gameapp-service.yaml`，改 name / image / ConfigMap 端口为 http 8100、grpc 9400，Service 同名端口 |
| `Makefile` | `SERVICES := user-service gameapp-service gateway-service accesslog-service` | 补 `device-service` |
| `README.md` | 服务表无 device-service | 补一行 `:8100` / `:9400` |

accesslog-service 保持 9300 不变。

---

## 步骤 1：修模块边界

### 1.1 `gateway-service/go.mod`

在 `require` 块里加三个兄弟模块（版本用伪版本 `v0.0.0`），并在文件末尾加 `replace`：

```go
require (
	// ... 原有依赖保持不变
	device.service v0.0.0
	gameapp-service v0.0.0
	user-service v0.0.0
)

replace device.service => ../device-service
replace gameapp-service => ../gameapp-service
replace user-service => ../user-service
```

`replace` 的相对路径是相对 `gateway-service/go.mod` 所在目录，别写成 `./user-service`。

### 1.2 `device-service/go.mod`

`internal/data/device.go` 用了 GORM，但依赖没声明（现在靠 go.work 从别的模块"借"）。加：

```go
require (
	// ... 原有依赖
	gorm.io/driver/mysql v1.6.0
	gorm.io/gorm v1.31.1
)
```

步骤 2 会把 `device.go` 里的 redis 字段删掉，所以**不要**加 `go-redis`。

### 1.3 拉齐依赖

```bash
cd gateway-service && GOWORK=off go mod tidy && GOWORK=off go build ./...
cd ../device-service && GOWORK=off go mod tidy && GOWORK=off go build ./...
cd .. && go work sync
```

注意 `device-service` 此时仍会因 `GetDevice` 签名问题编译失败吗？不会 —— 它目前没接进 Wire，接口不匹配不会触发编译错误。步骤 2 才会改。

> 已实测：`go.mod` 的 `require v0.0.0 + replace ../xxx` 与 `go.work` 的 `use` 可以共存，workspace 模式和 `GOWORK=off` 模式都能编译，`go work sync` 也不会覆盖 replace。不需要动 `go.work`。

---

## 步骤 2：把 device-service 接通

现状：`DeviceService` / `DeviceUsecase` / `device.proto` 都写好了，但 `grpc.go` 只注册 Greeter，四个 `ProviderSet` 都没带上它们，`wire_gen.go` 的注入链里也只有 Greeter。另外 `deviceRepo.GetDevice` 返回 `(biz.Device, error)`，与 `biz.DeviceRepo` 要求的 `(*biz.Device, error)` 签名不符 —— 一接线就会暴露。

### 2.1 `device-service/internal/data/data.go` 整体替换为

```go
package data

import (
	"device.service/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var ProviderSet = wire.NewSet(NewData, NewGreeterRepo, NewDeviceRepo)

type Data struct {
	db *gorm.DB
}

func (d *Data) DB() *gorm.DB { return d.db }

func NewData(c *conf.Data) (*Data, func(), error) {
	db, err := gorm.Open(mysql.Open(c.GetDatabase().GetSource()), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}
	cleanup := func() {
		log.Info("closing the data resources")
		sqlDB, err := db.DB()
		if err != nil {
			log.Errorf("get database connection failed: %v", err)
			return
		}
		if err := sqlDB.Close(); err != nil {
			log.Errorf("close database failed: %v", err)
		}
	}
	return &Data{db: db}, cleanup, nil
}
```

（`NewData` 签名保持 `(c *conf.Data)` 不变，这样 `main.go` 的 `wireApp(bc.Server, bc.Data, logger)` 不用改。）

### 2.2 `device-service/internal/data/device.go`

`DeviceRepo` struct、`DeviceModel` 和 `TableName` 保持原样。**只改下面三个点**，缺一个 Wire 就过不去：

1. `NewDeviceRepo` 返回类型必须是 `biz.DeviceRepo`（接口），返回值必须是 `&DeviceRepo{}`（指针）—— 因为 `GetDevice` 是指针接收者，返回值类型才实现接口。
2. `GetDevice` 签名必须是 `(*biz.Device, error)`，与 `biz.DeviceRepo` 接口一致；原来是 `(biz.Device, error)`。
3. 删掉 `github.com/redis/go-redis/v9` import 和 `redis *redis.Client` 字段；`fmt` / `time` 仍被 DeviceModel 用到，保留。

```go
func NewDeviceRepo(d *Data, logger log.Logger) biz.DeviceRepo {
	return &DeviceRepo{
		log: log.NewHelper(logger),
		db:  d.DB(),
	}
}

func (r *DeviceRepo) GetDevice(ctx context.Context, userID uint64) (*biz.Device, error) {
	var model DeviceModel
	err := r.db.WithContext(ctx).
		Table(model.TableName(userID)).
		Where("user_id = ? AND deleted_at IS NULL", userID).
		First(&model).Error
	if err != nil {
		return nil, err
	}
	return &biz.Device{ID: model.ID, Name: model.AdID}, nil
}
```

> 如果 `NewDeviceRepo` 返回具体类型 `DeviceRepo`，Wire 会报 `no provider found for biz.DeviceRepo`；如果返回的是值而非指针，编译器会报 `data.DeviceRepo does not implement biz.DeviceRepo (method GetDevice has pointer receiver)`。这两个报错都指向同一处。

> 表 `tab_user_devices_<userID%100>` 若不存在，调用会返回 DB 错误而不是 panic，链路验证不受影响。要接真数据再补建表。

### 2.2b `device-service/internal/biz/device.go` —— 不需要改

这一层已经是正确的标准 Kratos biz 写法，**保持原样即可**。它定义了领域模型、Repo 接口和 Usecase，签名与上下游天然对齐：

```go
type Device struct { ID uint64; Name string }                    // 领域模型
type DeviceRepo interface {                                     // 依赖倒置：biz 定义接口，data 实现
    GetDevice(ctx context.Context, userID uint64) (*Device, error)
}
func NewDeviceUsecase(repo DeviceRepo) *DeviceUsecase            // Wire 靠这个构造函数注入
func (dc *DeviceUsecase) GetDevice(ctx context.Context, id uint64) (*Device, error)
```

映射关系：`service/device.go` 调 `s.uc.GetDevice(ctx, in.GetId())` → `biz.DeviceUsecase.GetDevice` → `biz.DeviceRepo` 接口 → `data.DeviceRepo.GetDevice`。所以是 **data 层要向 biz 的接口看齐**（2.2 的两处改动），不是反过来改 biz。

`biz/biz.go` 的 `ProviderSet` 本来就已包含 `NewDeviceUsecase`，也无需改动。改 biz 反而会破坏这条已经对齐的链路，例如把 `GetDevice` 返回值改成 `Device` 值类型，就会连带要求 service 和 data 一起改，且丢失 nil 表达「查询失败」的能力。

> 唯一可选增强（不属于 P0）：在 `GetDevice` 里把底层错误用 `errors.NotFound` / `errors.InternalServer` 包装成 Kratos 错误码，或用 `log.Helper` 打点。当前直接透传 `err` 也能编译、能跑。

### 2.3 四个 ProviderSet（实际只需改 1 处）

| 文件 | 当前状态 | 动作 |
|---|---|---|
| `internal/biz/biz.go` | `wire.NewSet(NewGreeterUsecase, NewDeviceUsecase)` | 已就绪，无需改 |
| `internal/data/data.go` | `wire.NewSet(NewData, NewGreeterRepo, NewDeviceRepo)` | 已就绪，无需改 |
| `internal/server/server.go` | `wire.NewSet(NewGRPCServer, NewHTTPServer)` | 已就绪，无需改 |
| `internal/service/service.go` | `wire.NewSet(NewGreeterService)` | **必须补 `NewDeviceService`** |

```go
// internal/service/service.go
var ProviderSet = wire.NewSet(NewGreeterService, NewDeviceService)
```

> `internal/service/service.go` 那行最容易漏。漏了 Wire 就报 `no provider found for *service.DeviceService`。

### 2.4 `device-service/internal/server/grpc.go`

import 加 `devicev1 "device.service/api/device"`，函数签名加参数，注册一行：

```go
func NewGRPCServer(c *conf.Server, greeter *service.GreeterService,
	logger log.Logger, device *service.DeviceService) *grpc.Server {
	// ... opts 原样
	srv := grpc.NewServer(opts...)
	v1.RegisterGreeterServer(srv, greeter)
	devicev1.RegisterDeviceServiceServer(srv, device)
	return srv
}
```

`http.go` 不用改（设备接口只走 gRPC，与 user/gameapp 一致）。

### 2.5 重新生成 Wire —— 注意 `go generate` 在本机跑不通

**别用 `go generate ./cmd/...`**。5 个服务的 `wire_gen.go` 头部都是 `//go:generate go run -mod=mod github.com/google/wire/cmd/wire`，在 go.work 模式下会直接报：

```
go: -mod may only be set to readonly or vendor when in workspace mode
```

加 `GOWORK=off` 也躲不掉第二层坑：wire v0.6.0 依赖的旧 `golang.org/x/tools` 在 Go 1.26.1 下编译失败（`invalid array length -delta * delta`）。这是工具链版本不兼容，不是项目代码问题。

**方案 A（推荐）：用独立编译的 wire 二进制**，绕开 workspace 和旧 x/tools：

```bash
mkdir -p /tmp/wire-build /tmp/kratos-bin && cd /tmp/wire-build
go mod init wirebuild
GOWORK=off go get github.com/google/wire@v0.6.0
GOWORK=off go get golang.org/x/tools@latest
GOWORK=off go get github.com/google/wire/cmd/wire@v0.6.0
GOWORK=off go get golang.org/x/tools/go/packages@v0.53.0
GOWORK=off go build -o /tmp/kratos-bin/wire github.com/google/wire/cmd/wire

cd <项目根>/device-service/cmd/device.service && /tmp/kratos-bin/wire
cd ../.. && go build ./... && GOWORK=off go build ./...
```

原理：在临时模块里用新版 `x/tools` 把 wire 编译成二进制，二进制运行时调 `go list` 读当前项目，不受编译它的依赖版本影响。已实测：改完 2.2 / 2.3 后这一步能生成成功，两种模式都编译通过。

> wire 重写 `wire_gen.go` 时仍会把 `-mod=mod` 那行写回头。想彻底解决，把 5 个服务的 `//go:generate` 统一改成 `//go:generate wire`（前提是把二进制装进 PATH），或者以后一律直接用二进制、不用 `go generate`。

**方案 B（不装工具）：手工改 `cmd/device.service/wire_gen.go` 的 `wireApp` 函数体**。注意 `NewGRPCServer` 的实参顺序必须和 2.4 的签名完全一致，写反了编译器会报 `cannot use deviceService as log.Logger`：

```go
func wireApp(confServer *conf.Server, confData *conf.Data, logger log.Logger) (*kratos.App, func(), error) {
	dataData, cleanup, err := data.NewData(confData)
	if err != nil { return nil, nil, err }
	greeterRepo := data.NewGreeterRepo(dataData, logger)
	greeterUsecase := biz.NewGreeterUsecase(greeterRepo)
	greeterService := service.NewGreeterService(greeterUsecase)
	deviceRepo := data.NewDeviceRepo(dataData, logger)
	deviceUsecase := biz.NewDeviceUsecase(deviceRepo)
	deviceService := service.NewDeviceService(deviceUsecase)
	grpcServer := server.NewGRPCServer(confServer, greeterService, logger, deviceService)
	httpServer := server.NewHTTPServer(confServer, greeterService, logger)
	app := newApp(logger, grpcServer, httpServer)
	return app, func() { cleanup() }, nil
}
```

### 2.6 验证

```bash
cd device-service && GOWORK=off go build ./...
# 启动后应能看到 gRPC :9400 上注册了 DeviceService
go run ./cmd/device.service -conf ./configs
```

---

## 步骤 3：网关改用 Kratos 客户端（必做）

现状：`internal/data/{user,gameapp,device,stats}.go` 用原生 `grpc.Dial(insecure)`，Kratos 的客户端中间件链、超时、selector 全被绕过。

### 3.1 新增 `gateway-service/internal/data/grpc_client.go`

```go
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
```

### 3.2 四处替换

| 文件 | 改动 |
|---|---|
| `internal/data/user.go` | `conn, err := grpc.Dial(...)` + `panic(err)` → `conn := dialInsecure(endpoint)`；删 `google.golang.org/grpc`、`.../credentials/insecure` import（保留 `grpcmetadata`） |
| `internal/data/gameapp.go` | 同上 |
| `internal/data/device.go` | 同上，顺带把默认端口改成 9400（步骤 0） |
| `internal/data/stats.go` | 两处 `grpc.Dial` → `dialInsecure("127.0.0.1:9100")` / `dialInsecure("127.0.0.1:9200")` |

`stats.go` 目前是死代码（`NewStatsRepo` 不在任何 ProviderSet 里），要么一起换，要么直接删，别留着原生 Dial。

`withRequestID()` 用 `grpcmetadata.AppendToOutgoingContext` 仍然生效，不用动。

> 说明：`tracing.Client()` 只是把中间件挂上；没接 OTel tracer provider 时 trace_id 仍为空，那是 P1 的事。

### 3.3 K8s 环境把 endpoint 换成 Service 名

`gateway-service/configs/config.docker.yaml` / k8s ConfigMap 里：

```yaml
clients:
  user:     { endpoint: "user-service:9100" }
  game_app: { endpoint: "gameapp-service:9200" }
  device:   { endpoint: "device-service:9400" }
```

K8s Service 的 DNS 已经承担了"按服务名找到实例"这一层。**这是配置化寻址 + Kratos 客户端治理，不等于 Kratos 的 registry/discovery**。部署在 K8s 的话，这一步就够了，不必引入 Consul —— 但要清楚它不具备实例级健康检查、权重、动态摘除。

### 3.4 验证

```bash
cd gateway-service && GOWORK=off go build ./... && go build ./...
```

---

## 步骤 4（可选）：真正的 Kratos 注册发现

只有在非 K8s 环境、或需要实例级治理时才做。做之前先修两个前提坑：

1. **5 个 `main.go` 的 `Name` 都是空字符串**（`var Name string`，只有 ldflags 注入，本地 `go run` 时为空）。一旦 `kratos.Registrar` 生效，注册进中心的服务名就是 `""`。改成 `var Name = "user-service"` / `"gameapp-service"` / `"device-service"` / `"gateway-service"` / `"accesslog-service"`。
2. **注册地址要可被消费方访问**：`config.yaml` 里监听的是 `0.0.0.0:9100`，Kratos 自动上报的 endpoint 会带着 `0.0.0.0`，对端连不上。需要用 `kratos.Endpoint(...)` 显式给 Pod IP / 可达主机名。

改动要点：

```bash
# contrib 是独立模块，必须选与 kratos v2.9.2 同期的 /v2 版本，不要用 main 分支的 /v3
go list -m -versions github.com/go-kratos/kratos/contrib/registry/consul/v2
go get github.com/go-kratos/kratos/contrib/registry/consul/v2@<对应版本>
```

- `conf.proto` 加 `message Registry { string addr = 1; }`，`Bootstrap` 加 `Registry registry = 4;`，重新 `make config`；`config.yaml` 加 `registry: { addr: "127.0.0.1:8500" }`。
- 各服务 `newApp(..., reg registry.Registrar)` 里加 `kratos.Registrar(reg)`；用 Wire 的话把 `NewConsulRegistry` 放进 `server.ProviderSet`（或 data 层），并重新生成 wire_gen.go。
- 网关把 `clients.*.endpoint` 改成 `discovery:///user-service` 等（三个斜杠，服务名与注册名严格一致），`dialInsecure` 增加 `kgrpc.WithDiscovery(reg)` 参数。注意 `WithDiscovery` 是 `registry.Discovery`，consul 的 Registry 同时实现两个接口；分开声明更清楚。
- 本地要起 Consul，否则服务启动即注册失败。

---

## 全部做完后的验收

```bash
# 1) 每个模块脱离 go.work 都能编译
for s in user-service device-service gameapp-service gateway-service accesslog-service; do
  (cd "$s" && GOWORK=off go build ./...) || echo "$s FAIL"
done

# 2) workspace 模式仍然能编译
go work sync
for s in user-service device-service gameapp-service gateway-service accesslog-service; do
  (cd "$s" && go build ./...) || echo "$s FAIL"
done

# 3) 端口无冲突
lsof -nP -iTCP:8100 -iTCP:9400 -iTCP:9300 -sTCP:LISTEN

# 4) 端到端：依次启动 user / gameapp / device / gateway，然后
curl http://127.0.0.1:8080/v1/users/1/device_info
# 期望：不再是 Unimplemented；DB 无表时返回明确的业务错误而非 panic
```

## 顺带记下的遗留问题（不在 P0）

- `device.service` 模块名带点、`device.proto` 的 `go_package = "device/v1;devicev1"` 与目录不符；`gameapp.proto` 的 `go_package = "gameapp/v1;gameappv1"` 同样不符。抽独立 API 契约模块时一并规整，现在改会牵动 proto 重新生成。
- 5 份 helloworld 模板、5 份 `third_party`、根 `vendor` 与 `accesslog-service/vendor` 冗余、0 测试、明文密钥 —— P2 清理。
