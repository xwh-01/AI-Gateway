# Job Timeout Middleware 设计说明

## 目标

`job-service` 的 timeout middleware 当前只承担三件事：

- 为请求派生一个带 deadline 的 context
- 把这个 context 传递给下游 handler
- 仅在“handler 已返回且响应尚未开始写出”时，返回统一的 timeout 错误响应

它不再负责缓冲整段响应，也不尝试在 `context.Canceled` 时补写或 flush 响应。

## 为什么要去掉缓冲式设计

之前的实现会先把 handler 响应写到内存缓冲区，再根据 context 状态决定是否 flush 给客户端。这个设计带来几个问题：

- 它改变了正常 HTTP 响应语义，首字节会被延后到 handler 返回之后。
- 它会把整个响应缓存到内存中，响应越大，内存风险越高。
- 它会让 timeout middleware 变得过于“聪明”，看起来像能控制请求结束时机，但实际上并不能真正打断下游工作。
- 在 `context.Canceled` 场景下继续 flush 缓冲响应，语义是错误的，因为这通常意味着客户端已经断开或父流程已经取消。

所以当前版本选择更保守也更诚实的策略：不缓冲、不补救、不伪装成一个能够中断业务执行的中间件。

## 当前实现的边界

当前 timeout middleware 的行为是：

- 如果下游 handler 在 deadline 内完成，正常返回。
- 如果下游 handler 因为感知到 `ctx.Done()` 而返回，且此前没有开始写响应，则 middleware 写一个 timeout 错误响应。
- 如果下游已经开始写响应，即使此时 deadline 已过，middleware 也不会尝试覆盖响应。
- 如果是 `context.Canceled` 而不是 `DeadlineExceeded`，middleware 不主动写 timeout 响应。

## 为什么下游代码必须尊重 context cancellation

HTTP timeout middleware 只能做“请求级 deadline 传播”，不能真正强制停止一个不响应 context 的下游操作。

这意味着如果未来 handler 里接入：

- Redis
- Postgres
- worker 调用
- 外部 HTTP / RPC 请求

那么这些调用都必须继续传递 `r.Context()`，并在阻塞点检查 `ctx.Done()`。否则会出现：

- 客户端已经超时返回
- 服务端 handler 还在继续做无意义工作
- shutdown 时后台工作迟迟不退出
- 长尾请求和 goroutine 堆积

## 当前剩余的正确性取舍

简化后仍然保留一些现实取舍：

- 如果下游代码完全忽略 context，middleware 也无法强行中断它。
- 如果 handler 已经写出部分响应，再超时，middleware 不会覆盖它。
- 如果客户端提前断开，服务端通常也不应该再写响应；当前实现对此保持保守处理。

这个设计的核心思想是：让 timeout middleware 做它真的能做的事，把真正的取消语义交给下游代码自己配合完成。
