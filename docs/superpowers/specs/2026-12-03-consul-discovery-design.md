# 可选的 Consul 注册发现

## 目标与已确认的启用方式

为五个服务接入 Kratos v2 的 Consul 注册，为 gateway 接入实例发现。用户已选择：默认关闭，使用独立 Consul 配置按需启用。现有本地直连、普通 Docker 和 K8s Service DNS 配置继续工作，不要求启动 Consul。

## 方案比较

- **独立配置按需启用（用户选择）**：普通配置不设置 registry，只有指定 Consul 配置才连接注册中心。适合目前已有的 K8s 部署。
- **默认连接本机 Consul**：普通启动依赖 127.0.0.1:8500，会改变当前启动条件，未选择。

不引入新的公共 Go 模块，不升级 Kratos 到 v3，不添加权重策略、ACL 管理界面或其他注册中心。

## 服务身份

五个 main.go 的 Name 分别提供 user-service、gameapp-service、device-service、gateway-service、accesslog-service 默认值，保持字符串变量以兼容 ldflags 覆盖。

当前实例 ID 仅为 hostname。实施时改为服务名、hostname 和进程 ID 的组合，并确保日志与注册使用同一 ID，避免同机多个服务或进程互相覆盖。

## 配置与注册地址

五个 conf.proto 均加入 Bootstrap.registry = 4。现有字段号不变。Registry 定义为：

```proto
message Registry {
  string addr = 1;
  repeated string endpoints = 2;
}
```

未提供 registry 或 addr 为空时关闭注册发现；不因创建默认 Consul client 而意外启用。提供 addr 时必须同时提供合法的完整公告地址。示例为 user-service 的本机配置：

```yaml
registry:
  addr: 127.0.0.1:8500
  endpoints:
    - grpc://127.0.0.1:9100
    - http://127.0.0.1:8000
```

公告地址只用于 kratos.Endpoint，不改变 server.*.addr 监听地址。启用时校验 URL 协议、主机和端口，拒绝空主机和通配地址；地址是否可达仍由部署者保证。本机示例使用 loopback，跨主机或容器部署必须替换为消费方和 Consul 健康检查都能访问的 IP/主机名及端口。

源码核对：当前 Kratos v2.9.2 在监听 0.0.0.0 时通过 host.Extract 自动选取网卡地址，并非直接注册 0.0.0.0。显式公告地址仍能避免自动选择错误网卡或不可达容器地址。

每个服务新建 configs-consul/config.yaml，提供完整配置副本；不放进现有 configs 目录，避免默认目录加载把可选配置合并进普通启动。用户从对应服务目录通过 -conf ./configs-consul 显式选择。Consul 模式下 gateway 的三个 clients endpoint 为：

```yaml
clients:
  user:
    endpoint: discovery:///user-service
  game_app:
    endpoint: discovery:///gameapp-service
  device:
    endpoint: discovery:///device-service
```

## 依赖注入与生命周期

各服务在 internal/server/registry.go 定义 NewConsulRegistry provider，通过 server.ProviderSet 纳入 Wire。使用兼容现有 Kratos v2.9.2 的 contrib/registry/consul/v2 与 Consul API，实施时核对并固定具体版本。

Registrar 与 Discovery 分别使用 registry.Registrar、registry.Discovery 接口。禁用时必须返回真正的 nil 接口，避免 concrete typed nil 经接口绑定后被误认为已启用。gateway 的两个接口共享同一个 Consul Registry 实例。

main 将 bc.Registry 传入 wireApp；newApp 增加注册配置和 Registrar 输入。启用时加入 kratos.Registrar 与解析后的 kratos.Endpoint。注册和退出注销由 Kratos 生命周期负责；配置无效返回明确错误，注册中心不可用时启动失败，不静默回退直连。

gateway 的 dialInsecure 接收 Discovery；启用时追加 kgrpc.WithDiscovery，保留现有 2 秒超时、recovery 与 tracing。构造函数通过 Wire 接收 Discovery。使用 discovery URI 但没有 Discovery 时提前返回明确错误，避免无法解析的配置悄悄进入运行期。

StatsRepo 也从 Clients 读取 user/gameapp 地址并使用相同 Discovery，避免 Consul 模式中仍连接硬编码 localhost。默认地址与普通配置保持兼容。

## 生成、验证和交付

- 重新执行五个服务的 config protobuf 与 Wire 生成；检查生成代码未混入其他 API 生成变化。
- 覆盖注册关闭、typed nil、非法公告地址、服务名默认值及 discovery URI 缺少 Discovery 的情况。
- 使用本地测试 HTTP 服务模拟必要的 Consul API，检查注册公告地址、发现结果及注销行为，不要求测试依赖 MySQL/Redis/RabbitMQ。
- 各模块独立执行 GOWORK=off GOFLAGS=-mod=readonly go test ./...；验证现有 K8s manifests 仍能通过 kubectl kustomize。
- 更新部署说明，记录 Consul 的启动方式、独立配置启动命令、公告地址的可达性要求及故障行为。完成后明确报告是否做过真实 Consul 进程联调。

本次交付不自动部署到 K8s，不把已有 K8s 配置改成 discovery URI，不在未启用时启动或连接 Consul。
