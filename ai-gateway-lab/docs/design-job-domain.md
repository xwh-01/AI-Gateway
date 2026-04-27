# Job Domain 设计说明

## 模块目标

当前这一步只定义 `job-service` 的最小任务领域模型，不实现 HTTP handler，不接 Redis / Postgres，也不引入 worker。

目标是先回答一个问题：一个异步任务在系统里至少需要被怎样描述，才能支撑后续的提交、执行、查询和失败排查。

## JobStatus 为什么只有四种

当前状态只保留四种：

- `pending`：任务已经创建，但还没有开始执行。
- `running`：任务已经被 worker 或执行器领取，正在执行中。
- `succeeded`：任务执行成功，并产生结果。
- `failed`：任务执行失败，并记录错误。

暂时没有加入 `canceled`、`retrying`、`dead_letter` 等状态，是为了保持状态机足够小。等真正接入取消、重试、队列和恢复机制时，再扩展状态。

## Job 字段说明

- `ID`：任务唯一标识。后续查询任务状态、写日志、关联 Redis/Postgres 记录都需要它。
- `Type`：任务类型，例如未来的 `embedding` 或 `eval`。它帮助 worker 判断应该如何处理任务。
- `Status`：任务当前生命周期状态，用于区分 pending、running、succeeded、failed。
- `Payload`：任务输入数据。当前用 `map[string]any` 保持简单，后续可以演进成更强类型的请求结构。
- `Attempts`：已经尝试执行的次数。后续做重试和失败分析时会用到。
- `MaxAttempts`：最多允许执行次数。当前默认是 `1`，后续可根据任务类型配置。
- `Result`：任务成功后的结果。只有 `succeeded` 状态下才应该有值。
- `Error`：任务失败后的错误信息。只有 `failed` 状态下才应该有值。
- `CreatedAt`：任务创建时间，用于排查任务排队时间和整体耗时。
- `UpdatedAt`：任务最后更新时间，用于判断状态是否长期没有变化。
- `StartedAt`：任务开始执行时间，用于计算排队耗时。
- `CompletedAt`：任务结束时间，用于计算执行耗时和任务总耗时。

## 内存存储为什么存在

`MemoryStore` 是当前阶段的临时存储，用于让领域模型具备最小可测试性。

它解决的问题是：

- 可以先验证任务创建、查询和更新的基本语义。
- 可以先练习仓储接口里的 `context` 传递。
- 后续 HTTP handler 可以先接内存存储，再替换成 Redis/Postgres。

它不解决的问题是：

- 进程重启后数据会丢失。
- 多实例之间无法共享状态。
- 没有事务、一致性和恢复能力。
- 没有队列和 worker 调度能力。

## Cancellation / Timeout / Backpressure 边界

当前内存存储方法接收 `context.Context`，并在操作前检查 `ctx.Err()`。

这表达了一个设计约定：后续所有 job 操作都应该从 HTTP 请求或后台 worker 继续传递 context，不能在下游丢掉取消信号。

当前实现没有真正的 timeout 和 backpressure 能力：

- timeout 仍主要发生在 HTTP middleware 层。
- 内存存储操作很短，没有单独设置存储级超时。
- backpressure 还不存在，因为没有队列长度上限、worker 池或并发配额。

后续接入 Redis / Postgres / worker 后，必须重新设计这些边界。

## 当前实现的局限

- `Payload` 和 `Result` 还是通用 map，缺少类型安全。
- 状态流转方法没有严格校验非法转换，例如从 `succeeded` 回到 `running`。
- `MemoryStore` 只是进程内临时存储，不具备生产持久性。
- 没有重试调度、取消、死信、恢复机制。

## 后续如何演进

- 定义更明确的任务请求和结果类型。
- 增加状态流转校验，防止非法状态跳转。
- 将内存存储替换或包裹为 Redis / Postgres 实现。
- 增加任务重试、超时、取消和恢复机制。
- 在引入队列时明确 backpressure 策略，例如队列长度上限和拒绝策略。
