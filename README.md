# Showlink

Showlink 是连接业余乐队与同城小型演出场地的离线优先协作平台。它覆盖需求发布、作品授权、双向投递、候选沟通、协议协商、原子档期锁定、履约、费用争议、双向评价、信誉和举报审计。

## 架构

- `cmd/server`：HTTP 服务入口与优雅停机。
- `cmd/migrate`：版本化 PostgreSQL 迁移入口。
- `internal/domain`：按身份、乐队、场地、演出、投递、协议、档期、履约、评价、举报和审计拆分的实体、值对象与状态机。
- `internal/application`：事务用例和靠近调用方的仓储接口。
- `internal/repository/postgres`：pgx 仓储、序列化聚合和事务实现。
- `internal/transport/http`：Gin 路由、参数绑定、分页白名单和稳定错误响应。
- `internal/middleware`：request_id、认证、RBAC、CORS、安全头、限流与 panic 恢复。
- `internal/platform`：可替换时钟、ID、令牌、文件、幂等和 outbox worker。
- `migrations`：外键、唯一/检查/排他约束、索引、审计不可变触发器与确定性种子。
- `api/openapi`：OpenAPI 3.0 合同。
- `web`：Vue 3、TypeScript、Vite、Pinia 和 Element Plus 工作台。
- `tests/integration`：PostgreSQL 事务与约束测试；设置 `TEST_DATABASE_URL` 后运行。

## 核心不变量

协议从 `proposed` 进入协商和双方确认。条款变更会增加版本并清空已有签署证据；只有双方确认的同一版本可以锁定档期。锁定操作在 serializable 事务内同时检查场地和乐队，数据库 exclusion constraint 再防止竞争写入造成重叠。

履约依次经过双方到场、演出完成和双方费用确认。争议追加在履约记录上，不删除到场和完成证据。取消保留原协议并追加补偿、审计和 outbox 事件。评价只允许已结清履约的两方互评，`(performance_id, author_id)` 唯一约束保证每方一次。

作品按 `public`、`members`、`negotiation` 授权；下载经过应用用例校验，不返回本地真实路径。金额使用分，所有领域时间写入 UTC，前端按会话时区展示。

## 本地运行

需要 Go 1.24+、Node 22+ 和 PostgreSQL 17。

```sh
cp .env.example .env
go run ./cmd/migrate
go run ./cmd/server
cd web && npm ci && npm run dev
```

API 位于 `http://localhost:8080/api/v1`，健康检查为 `/healthz`，就绪检查为 `/readyz`，Prometheus 文本指标为 `/metrics`。

## 容器启动

```sh
docker compose up --build
```

Compose 启动 PostgreSQL，等待健康后运行一次迁移，再以非 root 用户启动应用。Dockerfile 使用 `$TARGETOS/$TARGETARCH`，可由 Buildx 构建 amd64 与 arm64 镜像。

## 配置

`HTTP_ADDR` 控制监听地址；`DATABASE_URL` 是 pgx 连接串；`APP_TIMEZONE` 只用于展示；`ACCESS_TOKEN_TTL` 和 `REFRESH_TOKEN_TTL` 控制短期访问与刷新期限；`UPLOAD_ROOT` 是私有媒体根目录。日志不得记录密码、令牌、签名正文或附件内容。

演示种子账号为 `band@example.local` 和 `venue@example.local`。种子密码仅用于离线演示，部署前必须替换哈希和本地签名材料。

## API 示例

```sh
curl -X POST http://localhost:8080/api/v1/agreements/agreement-demo/confirm \
  -H 'Authorization: Bearer <local-access-token>' \
  -H 'Content-Type: application/json' \
  -d '{"expected_version":3}'
```

错误响应始终包含 `code`、`message`、`field_errors` 和 `request_id`。列表只接受接口声明的排序和筛选字段，页大小上限为 100。

## 验证

```sh
gofmt -w .
go test ./...
go test -race ./...
go vet ./...
cd web && npm test -- --run
cd web && npm run typecheck
cd web && npm run build
```

项目包含领域表驱动测试、协议/履约状态机测试、HTTP 参数测试、幂等并发测试，以及按环境启用的 PostgreSQL 回滚与约束测试。

## 限制

本项目不接入云存储、真实支付、短信或推送。媒体保存到授权本地目录，签署证据是本地摘要，通知通过 PostgreSQL outbox 交给本地适配器。生产部署需由运维系统注入独立令牌密钥并配置 TLS 终止。
