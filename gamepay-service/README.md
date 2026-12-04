# 游戏支付服务

独立 Go module，使用 Kratos v2、Wire 和 GORM/MySQL。业务接口仅注册到内部 gRPC `127.0.0.1:9600`，HTTP `127.0.0.1:8120` 保留 `/healthz`。外部下单入口由网关提供 `POST /v1/game_pay/{game_id}/orders`。

## 创建订单

`CreateOrder` 写入 `tab_user_pay_game_<game_id>`，不执行自动建表或表结构迁移。

- 订单号为 `<雪花ID>_<game_id>`，例如 `123456789012345678_23`。
- 发号器沿用仓库玩家服务的雪花算法：2026-01-01 UTC 纪元，41 位毫秒、10 位节点、12 位序列。
- 新订单支付状态为 `1`（未支付），游戏通知状态为 `1`（未通知）。
- `receipt_md5` 随订单保存；数据库写入继承请求 context，已取消的请求不执行插入。
- 时钟回拨或同毫秒序列耗尽时返回可重试的 503，不生成重复订单号。

每个同时运行的支付服务实例必须使用不同的节点 ID（0～1023）。同一节点重启前应确认旧进程已退出、时钟未回退；数据库仍应保留订单号唯一约束。

## 配置与启动

配置文件为 `configs/config.yaml`。`GAMEPAY_NODE_ID` 覆盖 `node_id`，`GAMEPAY_MYSQL_DSN` 覆盖数据库连接字符串：

```bash
export GAMEPAY_NODE_ID=1
export GAMEPAY_MYSQL_DSN='USER:PASSWORD@tcp(127.0.0.1:3306)/YOUR_DATABASE?charset=utf8mb4&parseTime=true&loc=Local'
GOWORK=off go run ./cmd/gamepay-service -conf ./configs/config.yaml
```

网关当前使用连接对端地址确定客户端 IP，不信任调用方提交的 `X-Real-IP` 和 `X-Forwarded-For`。部署反向代理后，需要先明确可信代理范围，再增加相应的转发头解析规则。

下单的玩家身份和商品价格校验仍需要对接可信的业务认证及定价来源；现有邮箱用户登录不等同于玩家身份验证。

## 生成与验证

```bash
make api config generate
make build
GOWORK=off go test ./...
GOWORK=off go test -race ./internal/pkg/idgen ./internal/data
```

根目录 `make all` 会同时生成各服务 API/OpenAPI、配置、Wire 并构建二进制。发号与写入字段测试使用固定时钟或 GORM DryRun，不连接真实业务数据库；这些测试不代替真实 MySQL 下单验证。

