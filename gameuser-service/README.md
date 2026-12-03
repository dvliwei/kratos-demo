# 游戏玩家微服务

独立 Go module `gameuser-service`，使用与现有项目一致的 Kratos v2、Wire、GORM/MySQL 分层。HTTP 默认 `127.0.0.1:8110`，gRPC 默认 `127.0.0.1:9500`；不依赖 Redis、RabbitMQ，也不替换现有 `users` 邮箱用户服务。

## 数据表和路由

- `user_id % 100` 决定表后缀；例如 100 → `tab_user_0`、101 → `tab_user_1`。
- `sql/schema.sql` 按提供的字段、索引、唯一约束和排序规则生成 `tab_user_0`～`tab_user_100` 共 101 张表。`tab_user_100` 保留，不参与正常读写、列表或统计。
- `id` 是单表自增主键；所有 API 均以全局 `user_id` 定位玩家。
- 服务不执行 AutoMigrate，也不会自动建表或修改已有表。首次在目标数据库手工执行 `sql/schema.sql`，已有表由 `IF NOT EXISTS` 跳过，已有表结构不被修复。

```bash
mysql -h 127.0.0.1 -u YOUR_USER -p YOUR_DATABASE < sql/schema.sql
```

## 启动

在本目录执行，连接字符串中的用户、密码、数据库需替换为实际值：

```bash
export GAMEUSER_MYSQL_DSN='USER:PASSWORD@tcp(127.0.0.1:3306)/YOUR_DATABASE?charset=utf8mb4&parseTime=true&loc=Local&timeout=3s'
export GAMEUSER_NODE_ID=0
export GAMEUSER_JWT_SECRET='REPLACE_WITH_A_SEPARATE_RANDOM_SECRET_AT_LEAST_32_BYTES'
go run ./cmd/gameuser-service -conf ./configs/config.yaml
```

`GAMEUSER_MYSQL_DSN`、`GAMEUSER_NODE_ID`、`GAMEUSER_JWT_SECRET` 优先于 YAML；也可在配置文件中填写 `data.database.source`、`node_id`、`auth.jwt_secret`。JWT 签名密钥至少 32 字节，应使用独立随机值，不复用邮箱用户密钥。连接构造会自动启用 `parseTime`，并为未设置的连接、读写超时提供默认值。配置目录内含本机和容器两个文件，启动时请明确指定文件，避免目录配置合并。

玩家 ID 使用有符号 63 位 Snowflake 格式：2026-01-01 UTC 纪元，41 位毫秒时间、10 位节点、12 位序列。同一节点内递增，不保证多个节点间的严格全局创建顺序。每个并发实例必须配置不同的节点 ID（0～1023）；同一节点重启必须保证时钟没有回退，旧进程已退出。时钟回拨、超出纪元范围或同一毫秒超过 4096 次发号时，创建接口返回可重试的 503，不生成重复 ID。

## 接口

gRPC 服务名：`gameuser.v1.GameUser`。HTTP 与 gRPC 使用同一组业务逻辑，契约位于 `api/gameuser/v1/gameuser.proto`，HTTP 文档位于 `openapi.yaml`。

| HTTP | 路径 | gRPC | 用途 |
| --- | --- | --- | --- |
| POST | `/v1/game_users` | CreateGameUser | 服务生成 user_id、账号和随机初始密码 |
| GET | `/v1/game_users/{user_id}` | GetGameUser | 按 user_id 精准路由 |
| POST | `/v1/game_users/search` | ListGameUsers | 跨表游标分页、筛选 |
| PATCH | `/v1/game_users/{user_id}` | UpdateGameUser | 修改资料、推广信息和状态 |
| DELETE | `/v1/game_users/{user_id}` | DeleteGameUser | 设置 deleted_at，保留数据 |
| POST | `/v1/game_users/count` | CountGameUsers | 统计匹配的未删除玩家 |
| GET | `/healthz` | 标准 gRPC health | 进程存活检查 |

创建示例：

```bash
curl -X POST http://127.0.0.1:8110/v1/game_users \
  -H 'Content-Type: application/json' \
  -d '{"fgame_id":1,"promotes_id":0,"nick_name":"玩家一","register_ip":"127.0.0.1"}'
```

初始账号为 `g<user_id>`；初始密码是由 `crypto/rand` 生成的 128 位随机值（32 位十六进制），按现有 `password varchar(32)` 保存，只在创建响应的 `initialPassword` 返回一次。普通查询不会选择或返回 `password`、`token`，身份证号只返回末四位。登录直接校验该初始密码，不推测或转换历史 MD5 等密码编码；实名审核业务不在本服务中执行。创建接口没有幂等键，调用方遇到不明确的写入结果时不能盲目重试创建。

分页示例：

```bash
curl -X POST http://127.0.0.1:8110/v1/game_users/search \
  -H 'Content-Type: application/json' \
  -d '{"page_size":20,"search":{"fgame_id":1,"lock_status":0}}'
```

结果按 `user_id DESC` 全局排序。下一次将响应的 `nextBeforeUserId` 原样放入请求 `before_user_id`，并保留原来的筛选条件；值为 `0` 表示没有下一页。默认每页 20 条，上限 100 条，不支持 OFFSET 页码。筛选包括精确 `user_id`、精确 `account`、`fgame_id`、`promotes_id`、`lock_status`、`status_type`；传 `0` 表示筛选 0，省略表示不筛选。精准 user_id 只查一张表；其他筛选访问 100 张表，统计是实时扫描，数据量增大后应根据访问模式单独评估索引或汇总表。

Protobuf JSON 的 int64 字段在响应中是字符串；客户端应将 user_id、游标、总数保留为字符串或 64 位整数，避免 JavaScript Number 精度丢失。跨表遍历和统计不是事务快照，并发更新/删除期间以每次查询时的数据库状态为准。

PATCH 只修改传入字段，支持显式 `0` 和空字符串；不能修改 user_id、account、password、原始注册方式或注册时间。不存在、已删除的玩家返回 404；非法参数返回 400；重复 ID/账号返回 409。防沉迷、审核状态只按字段存取，不触发外部认证业务。

```bash
curl -X PATCH http://127.0.0.1:8110/v1/game_users/USER_ID \
  -H 'Content-Type: application/json' \
  -d '{"lock_status":0,"nick_name":"新昵称"}'
```

玩家管理 API 应限制为可信内网访问，容器端口不要直接发布到公网。目前网关只接入下述登录路由，其他玩家管理接口未接入网关或独立鉴权。

## 玩家登录

网关提供匿名 `POST /v1/game_users/login`，通过 gRPC 调用本服务的 `LoginGameUser`。请求字段为 `account`、`password`，以及可选 `user_id`：

```bash
curl -X POST http://127.0.0.1:8080/v1/game_users/login \
  -H 'Content-Type: application/json' \
  -d '{"account":"创建响应中的账号","password":"创建响应中的initialPassword"}'
```

响应使用网关的统一格式，`data` 包含 `userId`、`account`、`nickName`、`token`、`expiresAt`。ID、时间戳按 Protobuf JSON 的 int64 字符串返回。`expiresAt` 为 Unix 秒，默认有效期 86400 秒，可通过 `auth.expire_seconds` 设置 1～2592000 秒。

传入 `user_id` 时只访问对应分表，并同时验证账号；未传时跨 0～99 表查询。历史账号如果跨分表重复，无 ID 登录返回 401，需补充 `user_id`，服务不会任意选择匹配的玩家。密码错误/账号不存在/已删除返回 401，凭证正确但玩家锁定返回 403，参数非法返回 400。登录写入时会再次检查密码、未锁定、未删除条件，避免查询与写入间状态改变仍产生有效会话。

token 使用独立 HS256 JWT 签名，`iss=gameuser-service`、`aud=game-player`，包含 `user_id`、`iat`、`exp` 和随机 `jti`。每次登录生成不同 token 并覆盖玩家分表的 `token` 字段，不写入邮箱用户的 Redis token 键。玩家 token 不用于访问现有邮箱用户管理接口。后续接入玩家鉴权的消费者必须校验签名、issuer、audience、有效期，并对照当前数据库 token 和锁定/删除状态；本次未新增玩家鉴权/验票接口。

网关的 `clients.game_user.endpoint` 默认为 `127.0.0.1:9500`；Docker 使用 `host.docker.internal:9500`，K8s 使用 `gameuser-service:9500`。网关登录日志的请求/响应正文和 query 均标为 `[REDACTED]`，认证请求头同样脱敏，控制台和 RabbitMQ 使用相同记录。

## 构建与部署

```bash
make api config       # 需要 protoc 和项目使用的三个 Go 生成插件
make generate         # 需要兼容当前 Go 工具链的 wire 二进制
make build
make test
make schema           # 重新生成 schema.sql，不连接数据库
docker build -t kratos-demo/gameuser-service:latest .
```

Docker 配置监听 `0.0.0.0`；通过环境变量传入连接字符串及节点 ID。MySQL 在宿主机上时容器 DSN 使用 `host.docker.internal:3306`。`Dockerfile.offline` 接受 `make build-linux-amd64` 的输出，运行时基础镜像仍需要本地已有或可下载。

K8s 清单为 `../k8s/gameuser-service.yaml`，已加入根 kustomization。部署前先创建 `kratos-demo` 命名空间、数据库 Secret 和独立签名密钥 Secret：

```bash
kubectl -n kratos-demo create secret generic gameuser-service-database \
  --from-literal=dsn='USER:PASSWORD@tcp(mysql:3306)/YOUR_DATABASE?charset=utf8mb4&parseTime=true&loc=Local&timeout=3s'
kubectl -n kratos-demo create secret generic gameuser-service-auth \
  --from-literal=jwt-secret='REPLACE_WITH_A_SEPARATE_RANDOM_SECRET_AT_LEAST_32_BYTES'
```

默认单副本、`Recreate` 策略，避免滚动更新时相同节点 ID 的进程重叠。扩容时必须先为每个实例分配唯一节点 ID，不能直接增大本清单的 replicas。

## 验证

```bash
GOWORK=off go test ./...
GOWORK=off go test -race ./...
GAMEUSER_TEST_DSN='USER:PASSWORD@tcp(127.0.0.1:3306)/?parseTime=true' \
  GOWORK=off go test ./internal/data -run TestMySQLPlayerLifecycle -v -count=1
```

集成测试要求账号有创建/删除测试库的权限。测试创建独立 `gameuser_test_<时间戳>` 数据库，执行全部 101 张表的 DDL，验证跨分表 CRUD、唯一约束、0 值更新、游标分页、软删除、预留表隔离和缺表错误，最后删除该测试库，不使用配置中的业务数据库。未设置测试 DSN 时显式跳过该测试。
