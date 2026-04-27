# Gateway Basics 设计说明

## 模块目标

这份设计说明描述当前 gateway skeleton 中最基础、但最应该尽早固定下来的三类能力：

- 配置加载策略
- 结构化日志策略
- 统一错误响应模型

这些能力本身不是业务逻辑，但会影响后续所有 handler 和中间件的写法，所以适合在项目早期就先搭出一个稳定模板。

## 配置策略

当前 gateway 采用“环境变量优先”的配置方式，由 `internal/config` 负责集中加载。

### 当前读取的环境变量

- `APP_ENV`：运行环境，例如 `dev`、`test`、`prod`
- `APP_VERSION`：服务版本，用于 `/version` 和启动日志
- `GATEWAY_PORT`：监听端口
- `GATEWAY_REQUEST_TIMEOUT`：请求级超时
- `GATEWAY_SHUTDOWN_TIMEOUT`：优雅关闭超时
- `GATEWAY_READ_HEADER_TIMEOUT`：读取请求头超时
- `GATEWAY_READ_TIMEOUT`：读取请求超时
- `GATEWAY_WRITE_TIMEOUT`：写响应超时
- `GATEWAY_IDLE_TIMEOUT`：空闲连接超时

### 设计取舍

- 配置集中放在一个 package 中，避免分散到 `main`、middleware 和 handler 里。
- 对于关键配置，当前实现选择“非法即报错”，而不是静默回退。这样能更早暴露部署错误。
- 同时保留默认值，降低本地开发成本。

### 当前局限

- 还没有区分不同环境的配置文件或 profile。
- 还没有接入更完整的配置校验框架。
- 还没有支持热更新配置。

## 日志策略

当前 gateway 使用标准库 `log/slog`，输出 JSON 结构化日志。

### 当前日志分层

- 启动日志：记录监听地址、运行环境、版本、超时参数
- 请求日志：由 middleware 统一输出 method、path、status、bytes、duration、request_id 等字段
- panic 日志：由 recovery middleware 统一记录 panic 内容和堆栈

### request_id 策略

- 如果请求头里已经有 `X-Request-Id`，当前实现会沿用它
- 如果没有，则由 gateway 自己生成
- 生成后的 `request_id` 会被写入：
  - response header
  - request context
  - 结构化访问日志
  - 错误响应 JSON

这样做的目的是让客户端、日志和服务端错误体之间能用同一个 ID 关联起来。

### 当前局限

- 还没有 trace/span 级别的链路追踪
- 还没有日志采样和敏感字段脱敏
- 还没有接入集中式日志平台

## 错误模型

当前 gateway 为错误响应定义统一 JSON 结构：

```json
{
  "error": {
    "code": "invalid_request",
    "message": "invalid JSON request body",
    "request_id": "abc123"
  }
}
```

### 设计目标

- 给客户端稳定的错误结构，而不是各个 handler 各写各的
- 让错误体里带上 `request_id`，方便拿着客户端错误直接去查日志
- 为后续扩展更细粒度错误码预留位置

### 当前已覆盖的错误

- `invalid_request`：请求体非法、字段不符合要求
- `internal_error`：服务端 panic 或未预期异常
- `timeout`：请求执行超过超时限制

### 当前局限

- 还没有统一映射到更完整的业务错误体系
- 还没有区分可重试和不可重试错误
- 还没有国际化或面向外部 API 的错误文案管理

## 为什么现在就做这些基础件

虽然项目还没有进入真实业务阶段，但这些能力适合提前做成模板，因为：

- 它们几乎会被所有后续接口复用
- 越晚补，迁移成本越高
- 它们决定了后续代码是否容易排障、测试和演进

所以当前这一步不是过早做复杂化，而是在给后续业务开发打基础。
