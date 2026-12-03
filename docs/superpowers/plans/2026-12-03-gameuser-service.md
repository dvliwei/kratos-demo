# 游戏玩家服务实施计划

目标：新增独立 gameuser-service，沿用 Kratos v2、Wire、GORM/MySQL，提供玩家创建、详情、分页筛选、更新、软删除及统计。用户要求直接搭建，不继续方案确认。

约束：按 user_id % 100 路由到 0～99 表；按原始 DDL 提供 0～100 建表脚本，100 号表保留，不参与业务查询。不改现有邮箱用户业务，不自动执行 DDL，不推送或部署。password/token 不出现在普通查询响应中；创建时仅返回一次服务生成的随机初始密码。不推测旧系统的密码算法，不实现登录和实名认证审核流程。

实现选择：HTTP 8110、gRPC 9500；应用内生成 2026-01-01 UTC 纪元的 63 位 Snowflake ID（41 位毫秒、10 位节点、12 位序列），节点 ID 可配置且多实例必须唯一；时钟回拨和序列耗尽拒绝发号。列表使用全局 user_id 游标降序分页，避免跨 100 表的深 OFFSET；精准 user_id 查询只访问一张表，其他查询参数化 UNION ALL，限制每页最多 100 条。更新使用 optional 字段，允许显式写入 0 或空串。

- [x] 1. 编写分表、ID、业务边界测试并运行确认失败；实现核心业务与完整模型。
- [x] 2. 定义 protobuf 接口和配置，生成 HTTP/gRPC 代码；实现仓储、服务层、服务器与 Wire 接线。
- [x] 3. 补齐 101 张表 SQL、运行配置、Makefile、Docker/K8s、workspace 和文档。
- [x] 4. 运行独立模块和全工作区测试，使用独立 MySQL 测试库验证 CRUD、跨表分页、筛选、软删除及冲突。保留测试命令和实际验证结论。

重点检查：100 号表不会误路由；user_id 使用有符号 bigint 范围；NULL 时间可读取；0 状态更新不会丢失；不存在的更新/删除返回 NotFound；无效游标和超大页大小被拒绝；数据库错误不返回 SQL 或玩家凭证。

## 验证结果

- 独立模块 `GOWORK=off go test ./... -count=1`、`go test -race ./...`、`go vet ./...` 通过。
- 六模块工作区 `go test ./user-service/... ./gameapp-service/... ./device-service/... ./gateway-service/... ./accesslog-service/... ./gameuser-service/...` 通过。原有本地 workspace vendor 缺少新增测试引用的 grpc/test/bufconn，执行 `go work vendor` 更新本地被忽略的依赖缓存后复测通过。
- `make api config`、Wire 生成、本机 `make build` 和 `make build-linux-amd64` 通过；`kubectl kustomize k8s` 渲染通过。
- 本机 MySQL 8 隔离测试 `TestMySQLPlayerLifecycle` 最后一次运行通过（35.407s），使用真实 NewData 构造连接，并创建全部 101 张表。缺表测试产生的错误日志属于预期断言。测试库已在退出前删除。
- 第一轮测试的 cleanup 关闭顺序问题已修复；对应遗留测试库也已单独清理，临时清理测试文件已删除。
- 独立只读审查未发现需修复的持久实现缺陷。
- 未修改业务库表结构，未构建实际容器镜像或部署到集群；Docker 交付验证到 Linux 二进制与构建文件为止。未实现密码登录/JWT/外部实名审核，未接入网关鉴权。
