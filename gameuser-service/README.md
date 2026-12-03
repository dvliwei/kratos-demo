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
go run ./cmd/gameuser-service -conf ./configs/config.yaml
```

`GAMEUSER_MYSQL_DSN`、`GAMEUSER_NODE_ID` 优先于 YAML；也可在配置文件中填写 `data.database.source`、`node_id`。连接构造会自动启用 `parseTime`，并为未设置的连接、读写超时提供默认值。配置目录内含本机和容器两个文件，启动时请明确指定文件，避免目录配置合并。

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

初始账号为 `g<user_id>`；初始密码是由 `crypto/rand` 生成的 128 位随机值（32 位十六进制），按现有 `password varchar(32)` 保存，只在创建响应的 `initialPassword` 返回一次。普通查询不会选择或返回 `password`、`token`，身份证号只返回末四位。服务不对历史密码格式作假设，本次不提供密码登录、JWT 签发或实名审核业务。创建接口没有幂等键，调用方遇到不明确的写入结果时不能盲目重试创建。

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

这是内部管理 API，当前没有接入 `gateway-service` 的外部路由或独立鉴权。应限制为可信内网访问；对公网提供服务前由网关落实认证和操作授权，容器端口不要直接发布到公网。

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

K8s 清单为 `../k8s/gameuser-service.yaml`，已加入根 kustomization。部署前先创建 `kratos-demo` 命名空间和数据库 Secret：

```bash
kubectl -n kratos-demo create secret generic gameuser-service-database \
  --from-literal=dsn='USER:PASSWORD@tcp(mysql:3306)/YOUR_DATABASE?charset=utf8mb4&parseTime=true&loc=Local&timeout=3s'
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
