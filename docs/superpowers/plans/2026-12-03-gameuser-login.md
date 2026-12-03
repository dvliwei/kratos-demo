# 网关游戏玩家登录

直接沿用当前 Kratos 分层，新增 POST /v1/game_users/login -> gateway-service -> gameuser-service.LoginGameUser。账号和密码为必填，user_id 可选：有 ID 精准定位，无 ID 跨 100 张表按账号查找；相同账号跨分片重复时拒绝无 ID 登录，要求调用方补充 user_id，不任意选中玩家。不假设历史密码使用 MD5；兼容本服务生成并保存的 32 字符随机初始密码，常量时间比较。

游戏服务签发独立 HS256 JWT（aud=game-player，iss=gameuser-service，随机 jti、iat、exp），使用 GAMEUSER_JWT_SECRET，不复用邮箱用户签名密钥或 Redis user:token 命名空间。默认有效期 24 小时，token 保存到所在分表；锁定、已删除和错误密码均不能登录，写入会再次校验锁定和凭证。只新增登录功能，不授权玩家 token 访问现有邮箱用户管理接口，也不新增其他玩家公网管理接口。

- [x] 测试先行：玩家凭证、状态、token 签发、条件写入；网关匿名登录白名单、日志脱敏。
- [x] 实现游戏服务登录 RPC 与独立 JWT 配置；实现网关 biz/data/service、HTTP proto、下游配置与 Wire。
- [x] 更新本机/Docker/K8s 配置和说明，重新生成契约，验证独立模块与全工作区。
- [x] MySQL 隔离集成验证密码错误/锁定/删除/跨分片重名/会话更新；通过独立代码审查。

日志约束：邮箱登录和玩家登录均不记录请求/响应正文或 query；所有访问日志移除认证 token/cookie 请求头，RabbitMQ 和控制台使用同一份脱敏记录。避免新接口造成密码/token 泄漏。

验证结果：两服务独立测试、race、vet 通过；全部六模块工作区测试通过；两服务 Linux amd64 构建通过；K8s kustomize 渲染通过。网关内存 HTTP→gRPC 测试覆盖可选 user_id、request_id 透传和 401 错误传播。MySQL 8 集成验证登录/会话写入及轮换、大小写敏感密码、锁定、删除、跨表重名与并发锁定条件写入，通过（36.718s），测试库已删除。

独立审查发现首值为空的多值认证请求头可能绕过日志脱敏；已添加失败测试复现，修改为逐键替换整组敏感值，并通过 race 回归。控制台和 RabbitMQ 均验证不含秘密内容。未修改业务数据或执行部署。
