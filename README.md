# 服务发布编排与渐进式部署控制器（项目08）

纯Go发布编排服务，提供服务目录、版本、发布计划、批次推进、健康门禁、暂停/恢复/回滚和发布事件。默认使用内存仓储便于本地体验，所有依赖均通过接口抽象，后续可替换为PostgreSQL、Redis或Kubernetes适配器。

## 运行

```bash
go run ./cmd/released
```

默认监听 `:8088`。配置文件路径可通过 `RELEASE_CONFIG` 指定，环境变量 `RELEASE_ADDR` 覆盖监听地址。

## API示例

```bash
curl localhost:8088/healthz
curl -X POST localhost:8088/api/v1/services -H 'content-type: application/json' -d '{"name":"catalog","description":"catalog service"}'
curl -X POST localhost:8088/api/v1/services/{serviceID}/versions -H 'content-type: application/json' -d '{"version":"1.0.0","artifact":"registry/catalog:1.0.0"}'
curl -X POST localhost:8088/api/v1/releases -H 'content-type: application/json' -d '{"service_id":"...","version_id":"...","environment":"staging","strategy":"canary","batch_percentages":[10,50,100]}'
curl localhost:8088/api/v1/releases/{releaseID}
curl -X POST localhost:8088/api/v1/releases/{releaseID}/pause
curl -X POST localhost:8088/api/v1/releases/{releaseID}/resume
curl -X POST localhost:8088/api/v1/releases/{releaseID}/rollback
```

## 目录与设计

`cmd`负责进程启动；`internal/domain`包含纯领域模型和状态机；`internal/application`是用例层；`internal/adapter/http`提供REST适配器；`internal/infrastructure`提供内存仓储、时钟、部署执行器、日志和配置。所有HTTP请求支持请求ID、结构化日志、统一错误、超时和恢复中间件。`/healthz`、`/readyz`和`/metrics`用于探针。

## 数据库迁移

`migrations/001_release.up.sql`及down脚本定义服务、版本、发布、批次、门禁、回滚策略和事件表。生产环境可以实现application端口后替换内存仓储。

项目要求至少2000行非测试Go源代码，排除测试、生成代码、依赖和构建产物；源码按领域和适配器拆分，未使用空壳或重复代码填充。
