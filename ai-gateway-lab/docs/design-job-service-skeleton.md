# Job Service Skeleton 设计说明

## 模块目标

这个模块提供实验仓库里的第一个 `job-service` 骨架，用来承接未来的异步任务提交、状态查询和后台处理编排。

当前阶段它只解决“服务骨架和边界”问题，不实现真实任务逻辑，不接 Redis、Postgres，也不实现重试、调度和持久化。

## 该模块解决了什么问题

- 提供独立于 gateway 的第二个 Go 进程入口，便于后续把长耗时任务从同步请求链路里分离出来。
- 先定义 job-service 的基础 HTTP 形状，包括健康检查、版本接口和未来任务接口的占位路由。
- 为后续任务提交和状态查询预留清晰边界，而不是等业务写多了再拆结构。
- 复用与 gateway 相似的基础工程能力：请求 ID、结构化日志、超时控制、panic 恢复和优雅关闭。

## 当前接口形状

当前 `job-service` 暴露以下最小路由：

- `GET /healthz`
- `GET /readyz`
- `GET /version`
- `POST /v1/jobs`
- `GET /v1/jobs/{jobID}`

其中后两个接口当前只返回 `501 not implemented`，目的是先把未来任务边界固定下来，而不是现在就实现任务逻辑。

## 并发设计说明

虽然当前版本还没有接真正的队列和 worker，但 `job-service` 的目标天然和并发有关，所以这里需要先把 `cancellation`、`timeout` 和 `backpressure` 的语义讲清楚。

### Cancellation

- 每个请求都会带着自己的 request context 进入 handler。
- timeout middleware 会基于 request context 派生带 deadline 的 context，后续真实任务编排逻辑应该继续往下传递它。
- 这样未来一旦客户端取消请求、服务关闭或请求超时，下游流程就有机会尽快停止，而不是继续无意义地消耗资源。

### Timeout

- 当前 `job-service` 和 gateway 一样，先用统一的请求级 timeout 约束 handler 执行时间。
- 这不是最终的任务执行超时模型，只是 HTTP 层的保护边界。
- 未来真实任务进入异步队列后，还需要区分“请求超时”和“任务超时”两种不同概念。

### Backpressure

- 当前还没有真实背压能力，因为没有队列、并发配额或 worker 池。
- 现在唯一的弱保护是 HTTP 层超时，它只能避免请求无限挂住，不能控制任务流量。
- 后续如果 job-service 接入 Redis 或内存队列，必须明确队列长度上限、拒绝策略和 worker 并发上限，否则 job-service 很容易在高负载下失控。

## 可能出现哪些 Failure Modes

- 请求格式暂时不支持真实任务提交，当前会返回 `501 not implemented`。
- 如果 handler panic，会由 recovery middleware 捕获并返回统一错误 JSON。
- 如果请求处理超过 timeout，会返回超时错误响应。
- 如果端口冲突或环境变量非法，服务会在启动阶段失败。
- 如果未来接入真实下游但没有传递 context，timeout 和 shutdown 只能停在 HTTP 层，不能真正停止后台工作。

## 当前实现的局限是什么

- 任务提交和任务状态查询只是占位接口，没有真实逻辑。
- 没有 Redis、Postgres、worker 或任务状态机。
- 没有重试、幂等性、死信处理和任务恢复机制。
- 为了保持当前阶段简单，`job-service` 内部复制了一份和 gateway 类似的最小 HTTP 基础件；后续等两个服务边界稳定后，再评估是否抽共享层。

## 后续如何演进

- 定义任务模型和状态枚举，例如 `queued`、`running`、`succeeded`、`failed`、`canceled`。
- 给 `POST /v1/jobs` 和 `GET /v1/jobs/{jobID}` 加真实请求/响应模型。
- 接入 Redis 队列和 Postgres 元数据存储，并补一致性说明。
- 加 worker 协议、任务重试和恢复机制。
- 当 gateway 与 job-service 的基础 HTTP 模板稳定后，再抽共享平台层，避免过早抽象。
