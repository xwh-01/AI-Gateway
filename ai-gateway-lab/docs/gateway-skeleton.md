# Gateway Skeleton 设计说明

## 模块目标

这个模块提供了实验室里的第一个可运行 Go Gateway 骨架。

它当前不解决真实的 AI 代理、鉴权、限流或任务编排问题，只解决一件更基础的事情：先把一个具备基础工程能力的 HTTP 网关进程跑起来，并把后续扩展最常见的边界提前留好。

## 该模块解决了什么问题

- 提供一个明确的网关进程入口，后续可以继续在同一个入口上增加配置、依赖注入和生命周期管理。
- 建立最小 HTTP 路由骨架，先把 `/healthz`、`/readyz` 和 `POST /v1/chat/completions` 跑通。
- 建立请求级中间件链，让请求 ID、结构化日志、panic 恢复和超时控制先落地。
- 建立优雅关闭流程，避免进程退出时直接中断所有连接。

## 当前请求生命周期

1. 进程在 `cmd/gateway/main.go` 中启动，加载配置，初始化 JSON 结构化日志，并创建 `http.Server`。
2. 请求进入 `chi` 路由器后，先进入 `RequestID` 中间件，为本次请求生成 `X-Request-Id` 并写入 `context`。
3. 然后进入 `StructuredLogging` 中间件，记录开始时间并包装响应写入器，用于在请求结束后输出状态码、响应大小和耗时。
4. 然后进入 `Timeout` 中间件。它会给整条请求链加上统一超时限制；如果处理过慢，会提前返回超时响应。
5. 然后进入 `Recovery` 中间件。如果 handler 内部发生 panic，会被捕获、记录日志，并返回 `500`。
6. 最后进入具体 handler：
   - `/healthz` 返回基础存活状态
   - `/readyz` 返回基础就绪状态
   - `POST /v1/chat/completions` 解析 JSON，并返回 mock completion JSON
7. handler 返回后，日志中间件输出一条结构化访问日志，请求结束。

## 中间件顺序与原因

当前顺序是：

`RequestID -> StructuredLogging -> Timeout -> Recovery -> Handler`

这样安排的原因是：

- `RequestID` 放最外层，后续所有日志和错误处理都能拿到统一请求 ID。
- `StructuredLogging` 放在较外层，才能观察到最终响应结果，不论是正常返回、超时返回还是 panic 恢复返回。
- `Timeout` 放在 `Recovery` 外层，是因为当前使用的是标准库 `http.TimeoutHandler`。它会在内部启动新的 goroutine 去执行后续 handler，所以真正的业务执行路径发生在它内部。
- `Recovery` 必须包住真正执行 handler 的那层调用，才能捕获 handler panic；因此在当前实现里把它放到 `Timeout` 里面更合适。

## 并发设计说明

虽然这个版本还没有显式启 goroutine 做业务并发，但 HTTP 服务本身天然是并发处理多个请求的，所以这里仍然需要解释 `cancellation`、`timeout` 和 `backpressure`。

### Cancellation

- 当前实现里，请求上下文会沿着中间件和 handler 往下传。
- 当客户端主动断开连接，或者服务端超时、关闭请求时，`request context` 会进入取消状态。
- 现在的 mock handler 没有下游调用，所以还看不到取消传播的价值；但后续一旦接入上游模型调用、Redis、Postgres 或 job service，必须统一传递 `r.Context()`，否则请求虽然已经超时或取消，下游工作还会继续跑，造成资源泄漏和尾部堆积。

### Timeout

- 当前通过统一的请求超时中间件控制单个请求最长执行时间。
- 这个超时的配置来自 `internal/config`，默认是 5 秒。
- 这保证了请求不会无限挂住，也让系统在故障时更快释放连接、goroutine 和内存。
- 局限是当前超时是全局统一值，后续如果出现流式响应、长文本生成或管理接口，可能需要按路由拆分超时策略。

### Backpressure

- 当前实现几乎没有真正的背压机制。
- 现在唯一的“弱背压”手段是请求超时，它只能防止单个请求无限占用资源，但不能限制同时涌入的请求数量。
- 如果流量暴涨，当前 gateway 仍然可能因为并发请求过多而出现 CPU 抢占、内存增长、连接耗尽或日志放大。
- 后续如果进入真实生产风格阶段，需要补上至少一种背压策略，例如并发上限、令牌桶限流、上游调用隔离、任务转异步化，或者在高负载下主动快速失败。

## Graceful Shutdown 行为

- 进程启动后会监听 `SIGINT` 和 `SIGTERM`。
- 收到信号后，`main.go` 会创建一个带超时的 shutdown context，然后调用 `server.Shutdown(...)`。
- `Shutdown` 会先停止接受新连接，再等待已有请求在超时时间内完成。
- 如果已有请求在 `ShutdownTimeout` 内完成，进程会正常退出。
- 如果超时仍未完成，`Shutdown` 会返回错误，当前进程会记录错误并以非零状态退出。

当前实现的意义是：即使以后接入真实上游调用，也已经有了一个明确的关闭边界。后续仍需要保证下游操作也使用同一个 request context，这样 shutdown 时 cancellation 才能真正传递到底层。

## 可能出现哪些 Failure Modes

- 请求体不是合法 JSON，`POST /v1/chat/completions` 返回 `400`。
- handler 内部 panic，被恢复中间件捕获并返回 `500`。
- 请求执行超出超时限制，被超时中间件截断并返回超时响应。
- 端口被占用，服务启动失败。
- 日志输出异常或标准输出被阻塞时，日志可观测性下降。
- 如果未来 handler 已经开始写响应后再 panic，恢复逻辑可能无法保证返回一个完全干净的错误 JSON。
- 如果未来接入下游服务但没有传播 context，超时和关闭只会停止 HTTP 层，不会停止真实下游工作。

## 当前实现的局限是什么

- `/readyz` 现在是静态成功，没有检查 Redis、Postgres 或上游模型依赖。
- `POST /v1/chat/completions` 只返回 mock JSON，没有真实业务逻辑。
- 没有鉴权、限流、输入校验、请求大小限制和多租户隔离。
- 结构化日志目前只输出到标准输出，没有 trace、metrics 或集中式日志方案。
- 还没有单元测试和集成测试覆盖中间件链路与关闭行为。
- 没有真正的背压能力，也没有并发上限控制。

## 后续如何演进

- 给 `/readyz` 增加依赖检查，并区分“进程活着”和“服务可用”。
- 给 chat completions 增加请求校验、错误模型和统一响应结构。
- 把 request context 继续传递到未来的上游模型调用、Redis、Postgres 和 job service 中，真正形成 cancellation 链路。
- 为不同类型路由拆分不同 timeout 策略，而不是只靠一个全局值。
- 补并发限制、限流和熔断，形成真实的 backpressure 机制。
- 增加测试，特别是超时、panic 恢复、请求 ID 传播和 graceful shutdown 的行为测试。
