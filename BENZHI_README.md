# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0012`
- 项目名称：茶叶审评盲码服务
- 项目说明：茶叶审评盲码服务，采用标准库 HTTP JSON 接口和内存存储的中等偏下 Go 项目

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0012:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0012:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0012:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 茶叶审评盲码服务

本服务是一个基于标准库 HTTP JSON 接口和内存存储的茶叶审评盲码系统，用于登记样品、创建审评场次、为样品生成场次内唯一盲码、记录评委评分、结束场次并在结束后揭示样品身份。

## 功能特性

- 样品登记：记录样品的真实编号和名称描述。
- 审评场次管理：创建独立场次，控制样品的盲码分配。
- 盲码生成：在单个场次内为每个样品分配唯一盲码，对外隐藏真实编号。
- 评委评分：支持多位评委对盲码进行评分，同一评委对同一盲码只能评分一次。
- 评分区间校验：评分必须在 0~100 之间（包含边界）。
- 场次结束控制：结束前所有查询只返回盲码，结束后揭示真实编号，并禁止继续提交评分。
- 结果汇总：结束后可获取排序汇总，按平均分降序、平均分相同时按盲码升序排列。

## 技术栈

- Go 1.21（语言版本），运行时兼容 go1.26.5
- 标准库 `net/http` 和 `encoding/json`
- 内存存储，带读写锁保证并发安全

## 项目结构

```
.
├── cmd/
│   └── server/
│       └── main.go           # 服务入口
├── internal/
│   ├── domain/               # 领域模型与业务规则
│   │   └── types.go
│   ├── store/                # 存储层，内存实现
│   │   └── memory.go
│   ├── service/              # 服务层，核心业务逻辑
│   │   └── service.go
│   └── httpapi/              # HTTP API 层
│       └── handlers.go
├── docs/
│   └── api.md                # API 文档
├── go.mod
└── README.md
```

## 快速开始

### 运行服务

```bash
go run ./cmd/server
```

默认监听 `:8080`。

### API 端点

所有接口均为 JSON 格式，根路径为 `/api/v1`。

| 方法 | 路径                       | 描述                     |
|------|----------------------------|--------------------------|
| POST | /api/v1/samples            | 登记样品                 |
| POST | /api/v1/sessions           | 创建审评场次             |
| POST | /api/v1/sessions/{id}/blinds | 生成场次盲码（可多次调用补充） |
| GET  | /api/v1/sessions/{id}/samples | 获取场次样品列表（未结束仅盲码，结束后包含真实编号） |
| POST | /api/v1/sessions/{id}/scores | 提交评分                 |
| POST | /api/v1/sessions/{id}/end    | 结束场次                 |
| GET  | /api/v1/sessions/{id}/results | 获取结束后汇总结果（含真实编号和平均分） |

详细请求与响应格式请参考 [docs/api.md](docs/api.md)。

## 测试

运行所有测试：

```bash
go test ./...
```

运行竞态检测：

```bash
go test -race ./...
```

代码检查与构建：

```bash
go vet ./...
go build ./...
```

## 部署

本项目提供 Docker 支持，相关文件为固定环境提供（不包含在本源码生成包中）。构建镜像后可通过容器运行服务，服务无外部依赖，支持离线运行。

构建命令示例：

```bash
./build_docker.sh      # 构建 linux/amd64
./build_benzhi_docker.sh  # 构建 linux/arm64
```

运行容器：

```bash
docker run -p 8080:8080 <image-name>
```

## 许可

本项目仅用于学习与演示。
