# AI Gateway Lab

一个面向学习、同时尽量贴近生产风格的 Go AI Gateway 与异步任务平台实验仓库。

## 项目目标

这个仓库当前刻意从“结构先行、逻辑后置”开始，目的是让我们可以分层理解系统，而不是一开始就把业务和基础设施全部堆上来。

当前阶段希望逐步学习和搭建的是：

- 一个 Go 编写的 AI Gateway
- 一个处理长耗时任务的异步 Job Service
- 一组 Python Worker，用于 embedding、eval 等离线或后台任务
- 后续逐步接入 Redis、Postgres、Docker Compose 与可观测性能力

## 当前阶段

当前仓库仍以骨架为主，目标是先把目录、模块边界、文档和基础工程能力搭起来，还没有进入真实业务逻辑实现阶段。

## 初始使用方式

1. 本地安装 Go 与 Python。
2. 先阅读 [docs/architecture.md](docs/architecture.md) 了解整体分阶段规划。
3. 再阅读 [docs/project-structure.md](docs/project-structure.md) 了解仓库目录职责。
4. 如果要运行当前最小 gateway，可使用 `make run`。
5. 如果要验证 Go 代码是否可编译，可使用 `make test`。

## 仓库结构

- `cmd/`：Go 进程入口，例如 gateway 和 job service。
- `internal/`：仓库内部私有包，承载配置、网关、任务和基础设施适配层。
- `docs/`：架构说明、模块设计说明和阶段性文档。
- `worker-python/`：Python worker 运行时、任务模块和测试目录。
- `deployments/`：本地开发和后续部署相关清单。
- `scripts/`：开发辅助脚本和 CI 辅助脚本。

## 当前说明

这个仓库现在的重点不是“功能完整”，而是“结构清晰、边界明确、便于后续按阶段演进”。
