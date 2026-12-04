# Kratos Demo 微服务项目

这是一个基于 Go Kratos 的多服务示例项目，当前包含网关服务、邮箱用户服务、游戏玩家服务、游戏应用服务、设备服务和访问日志消费服务。项目通过 `go.work` 管理多个 Go module，适合用来练习 Kratos 的 HTTP/gRPC、服务分层、网关聚合、统一响应、JWT 登录、分页筛选、数据库访问和 RabbitMQ 异步日志消费。

## 项目结构

```text
kratos-demo/
├── gateway-service/   # 对外 HTTP 网关，聚合 user-service 与 gameapp-service
├── user-service/      # 用户服务，提供登录、用户查询、分页查询
├── gameapp-service/   # 游戏应用服务，提供游戏应用查询
├── gameuser-service/  # 游戏玩家服务，按 user_id % 100 分表，提供玩家增删改查
├── accesslog-service/ # RabbitMQ 访问日志消费者，当前消费后打印日志
├── rabbitmq/          # 本地 RabbitMQ Docker Compose 和启动脚本
├── vendor/            # 依赖缓存
├── go.work            # 多模块工作区
└── README.md          # 项目总说明
```

## 服务职责

| 服务 | 默认 HTTP | 默认 gRPC | 说明 |
| --- | --- | --- | --- |
| gateway-service | `:8080` | `:9000` | 对外统一入口，负责 HTTP 路由、统一响应包装、request_id 生成与透传 |
| user-service | `:8000` | `:9100` | 用户登录、用户详情、用户分页查询、用户总数统计 |
| gameapp-service | `:8088` | `:9200` | 游戏应用详情、分页查询、应用总数统计 |
| gameuser-service | `:8110` | `:9500` | 游戏玩家创建、查询、游标分页、修改、软删除和统计，详见 [服务说明](gameuser-service/README.md) |
| device-service | `:8100` | `:9400` | 按用户 ID 查询设备信息（分表 `tab_user_devices_<id%100>`） |
| accesslog-service | `:8003` | `:9300` | 消费 RabbitMQ `access_log` 队列，当前收到后打印并确认消息 |

## 调用关系

```text
前端/调用方
  |
  | HTTP
  v
gateway-service
  |-- gRPC --> user-service
  |-- gRPC --> gameapp-service
  |-- gRPC --> device-service
  |-- gRPC --> gameuser-service（游戏玩家登录）
  |-- RabbitMQ(access_log) --> accesslog-service
```

`gateway-service` 是推荐的外部访问入口。内部业务微服务主要通过 gRPC 被网关调用；访问日志通过 RabbitMQ 异步发送到 `accesslog-service`。

## 统一响应格式

`gateway-service` 已统一包装 HTTP 响应：

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "a6d79c9c245145a24f082b73768b7618",
  "server_time": 1780116826198,
  "data": {}
}
```

错误响应也会带上 `request_id` 和 `server_time`：

```json
{
  "code": 401,
  "message": "invalid email or password",
  "request_id": "a6d79c9c245145a24f082b73768b7618",
  "server_time": 1780116826198,
  "data": null
}
```

如果请求头中传入 `X-Request-Id`，网关会沿用；否则自动生成。网关调用下游 gRPC 服务时会通过 metadata 透传 `x-request-id`。

## 主要接口

通过 `gateway-service` 访问：

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `POST` | `/v1/login` | 用户邮箱密码登录 |
| `POST` | `/v1/game_users/login` | 游戏玩家账号密码登录，支持可选 user_id 精准定位分表 |
| `GET` | `/v1/users/{id}` | 查询用户详情 |
| `POST` | `/v1/users` | 分页查询用户列表 |
| `GET` | `/v1/game_app/{id}` | 查询游戏应用详情 |
| `POST` | `/v1/game_apps` | 分页查询游戏应用列表，支持按名称和 `type_os` 筛选 |
| `GET` | `/v1/user_game_app_stats` | 聚合查询用户总数和游戏应用总数 |

示例：

```bash
curl -X POST http://127.0.0.1:8080/v1/users \
  -H 'Content-Type: application/json' \
  -H 'X-Request-Id: demo-request-id' \
  -d '{"page":1,"page_size":10,"search":{"name":"test"}}'
```

分页查询游戏应用：

```bash
curl -X POST http://127.0.0.1:8080/v1/game_apps \
  -H 'Content-Type: application/json' \
  -d '{"page":1,"page_size":10,"search":{"name":"demo","type_os":0}}'
```

`type_os` 使用 proto3 `optional` 字段。请求中不传 `type_os` 表示不按平台筛选；传 `0` 表示明确查询 `type_os = 0`。

聚合统计：

```bash
curl http://127.0.0.1:8080/v1/user_game_app_stats
```

## 本地启动

建议按依赖顺序启动：

```bash
cd rabbitmq
./start-rabbitmq.sh
```

```bash
cd user-service
go run ./cmd/user-service -conf ./configs
```

```bash
cd gameapp-service
go run ./cmd/gameapp-service -conf ./configs
```

```bash
cd gateway-service
go run ./cmd/gateway-service -conf ./configs
```

```bash
cd accesslog-service
go run ./cmd/accesslog-service -conf ./configs
```

## 配置说明

每个服务的配置文件位于各自的 `configs/config.yaml`。

公共配置：

```yaml
server:
  http:
    addr: 0.0.0.0:8080
    timeout: 1s
  grpc:
    addr: 0.0.0.0:9000
    timeout: 1s
data:
  database:
    driver: mysql
    source: root:root123456@tcp(127.0.0.1:3306)/game_sdk_cn?parseTime=True&loc=Local
```

`gateway-service` 通过 `clients` 配置读取下游 gRPC 地址：

```yaml
clients:
  user:
    endpoint: 127.0.0.1:9100
  game_app:
    endpoint: 127.0.0.1:9200
  device:
    endpoint: 127.0.0.1:9400
  game_user:
    endpoint: 127.0.0.1:9500
```

`gateway-service` 通过 `rabbitmq` 配置发布访问日志：

```yaml
rabbitmq:
  addr: amqp://admin:admin123@127.0.0.1:5672
  topic: access_log
```

`accesslog-service` 通过 `rabbitmq` 配置消费同一个队列：

```yaml
rabbitmq:
  url: amqp://admin:admin123@127.0.0.1:5672/
  queue: access_log
  consumer_tag: accesslog-service
  auto_ack: false
  prefetch_count: 1
```

`user-service` 额外包含 JWT 配置：

```yaml
auth:
  jwt:
    password: change-me-user-service-jwt-secret
    expire_seconds: 86400
```

`device-service` 额外包含 JWT 配置：

```yaml
auth:
  jwt:
    password: change-me-device-service-jwt-secret
    expire_seconds: 86400
```


生产环境请替换数据库连接和 JWT 密钥。

## 常用命令

在项目根目录执行全部服务的代码生成和构建：

```bash
make all
```

按顺序执行 API（含 HTTP/gRPC 和各服务的 `openapi.yaml`）、配置 protobuf、Wire 和二进制构建。根目录的 `make` 默认执行相同流程，`make -j` 也会保持阶段顺序；任一步失败立即停止。

服务目录通过根目录下的 `*-service/go.mod` 自动发现，包含 `gamepay-service`。新增服务沿用该目录结构并提供 `api`、`config`、`build` 目标后，会自动纳入统一流程；Wire 从 `cmd/*/wire.go` 自动发现。各服务仍负责自己的 proto 搜索路径和生成参数。

也可在根目录分别执行 `make api`、`make config`、`make generate`，仅更新 API/OpenAPI、配置代码或 Wire。

在单个服务目录下执行：

```bash
go test ./...
```

生成 API 代码：

```bash
make api
```

当前 `gameapp-service`、`gameuser-service` 和 `gateway-service` 的 proto 使用了 proto3 `optional` 字段，`Makefile` 中需要包含：

```bash
--experimental_allow_proto3_optional
```

生成配置代码：

```bash
make config
```

生成 Wire 注入代码：

```bash
go generate ./...
```

## 分支约定

- `main`：稳定分支，用于保存已经验证通过的代码。
- `develop`：本地日常开发分支，后续功能开发、调试和接口联调优先在该分支进行。

首次创建本地开发分支：

```bash
git switch -c develop
```

已有 `develop` 后切换：

```bash
git switch develop
```

## 注意事项

- 当前项目使用 `go.work` 管理多个服务模块。
- `gateway-service` 是外部 HTTP 的统一入口，业务微服务不建议直接暴露给前端。
- RabbitMQ 队列名必须保持一致：`gateway-service.rabbitmq.topic` 和 `accesslog-service.rabbitmq.queue` 当前都为 `access_log`。
- 修改 `.proto` 后需要重新执行对应服务的 `make api` 或 `make config`。
- 如果 `make config` 报 `protoc` 动态库缺失，需要先修复本机 Protobuf 安装环境。
- `gameapp-service` 当前通过 GORM 查询 `tab_game_app` 表。
- `gateway-service` 的下游 gRPC 地址从 `configs/config.yaml` 的 `clients` 配置读取，默认回退到本地端口。
