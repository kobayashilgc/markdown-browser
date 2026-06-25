# Markdown Browser

一个轻量级的 Markdown 文件浏览服务，通过 HTTP 接口读取本地 Markdown 文件并渲染为 HTML 页面。

## 功能特性

- 通过 URL 参数指定本地 Markdown 文件路径并渲染
- 支持 [GFM](https://github.github.com/gfm/)（GitHub Flavored Markdown）语法
- 路径安全校验：仅允许绝对路径，且扩展名必须为 `.md` 或 `.markdown`
- 内置健康检查接口，便于容器编排与监控
- HTML 模板嵌入二进制，单文件部署

## 技术栈

- [Go](https://go.dev/) 1.25
- [Gin](https://github.com/gin-gonic/gin) — HTTP 框架
- [Goldmark](https://github.com/yuin/goldmark) — Markdown 解析
- [Logrus](https://github.com/sirupsen/logrus) — 结构化日志

## 快速开始

### 环境要求

- Go 1.25+

### 本地运行

```bash
go run .
```

服务默认监听 `8080` 端口，可通过环境变量 `PORT` 修改：

```bash
PORT=3000 go run .
```

### 查看 Markdown 文件

在浏览器中访问：

```
http://localhost:8080/view?path=/绝对路径/到/文件.md
```

示例（使用项目自带的测试文件）：

```bash
curl "http://localhost:8080/view?path=$(pwd)/testdata/sample.md"
```

### 健康检查

```bash
curl http://localhost:8080/health
```

响应：

```json
{"status":"ok"}
```

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/view?path=<绝对路径>` | 渲染指定 Markdown 文件为 HTML 页面 |
| `GET` | `/health` | 健康检查 |

### `/view` 参数说明

| 参数 | 必填 | 说明 |
|------|------|------|
| `path` | 是 | Markdown 文件的**绝对路径**，扩展名须为 `.md` 或 `.markdown` |

### 错误响应

| 状态码 | 场景 |
|--------|------|
| `400` | 缺少 `path` 参数、路径非绝对路径、扩展名不合法、路径为目录 |
| `404` | 文件不存在 |
| `500` | 渲染失败 |

## Docker 部署

### 构建镜像

```bash
docker build -t markdown-browser .
```

### 运行容器

将宿主机目录挂载到容器内，以便访问本地 Markdown 文件：

```bash
docker run -p 8080:8080 \
  -v /path/to/your/docs:/data \
  markdown-browser
```

访问示例：

```
http://localhost:8080/view?path=/data/readme.md
```

> **注意**：`path` 参数需使用容器内的绝对路径，因此需要通过 `-v` 将宿主机目录挂载进容器。

## 项目结构

```
.
├── main.go              # 入口，路由注册
├── config/              # 配置与日志初始化
├── controller/          # HTTP 处理器
├── service/             # Markdown 渲染逻辑
├── util/                # 路径校验等工具函数
├── templates/           # HTML 模板（嵌入二进制）
├── testdata/            # 测试用 Markdown 文件
└── Dockerfile
```

## 开发

### 运行测试

```bash
go test ./...
```

### 添加中间件

在 `controller/middleware.go` 中定义中间件，并在 `main.go` 中取消注释注册：

```go
r.Use(controller.ExampleMiddleware)
```

## 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | HTTP 服务监听端口 |

## License

MIT
