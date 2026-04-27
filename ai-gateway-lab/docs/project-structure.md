# 项目结构说明

这份文档说明当前仓库骨架中各个目录的职责，以及它们在后续演进中的位置。

## 顶层目录

- `cmd/`：Go 二进制进程入口目录。
- `internal/`：仅仓库内部使用的 Go 包，不希望被仓库外直接引用。
- `docs/`：架构说明、模块设计说明和学习过程文档。
- `worker-python/`：Python worker 代码、任务模块和测试目录。
- `deployments/`：本地开发与后续部署相关文件。
- `scripts/`：开发期和 CI 场景下的辅助脚本。

## Go 进程入口

- `cmd/gateway/`：未来 gateway 进程的启动入口。
- `cmd/job-service/`：未来异步任务服务的启动入口。

## Go 内部模块

- `internal/config/`：配置结构、加载逻辑和配置边界。
- `internal/gateway/`：网关路由、请求处理和同步调用编排边界。
- `internal/jobs/`：任务模型、状态流转和异步任务编排边界。
- `internal/platform/`：通用基础设施适配层，例如 HTTP、Redis、Postgres、可观测性等。

## Python Worker 模块

- `worker-python/app/`：worker 进程启动和公共运行时代码。
- `worker-python/tasks/`：按任务类型拆分的 worker 实现。
- `worker-python/tests/`：worker 侧测试代码。

## 部署与工具目录

- `deployments/docker-compose/`：本地组合环境和依赖编排文件。
- `deployments/env/`：环境变量样例和部署配置占位。
- `scripts/dev/`：本地开发辅助脚本。
- `scripts/ci/`：CI 相关辅助脚本。

## 当前局限

这些目录当前大多还是占位结构。它们的价值在于为后续功能实现提供清晰边界，而不是现在就把最终架构一次性定死。
