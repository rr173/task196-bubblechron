# task196-bubblechron 冰芯气泡年代层位推断服务

古气候研究领域的纯后端 Go 服务：从冰芯切片的物理观测（气泡计数、冰密度、层间距）出发，
结合年龄先验标记，执行单调约束区间推断，输出每个切片的封存年代区间与不确定性，
定位无法保持年代单调性的层段，并支持锁定可靠标记、排除污染切片后生成版本化年代剖面。

## 标准命令

```bash
export GOTOOLCHAIN=local
export CGO_ENABLED=0
export GOPROXY=https://goproxy.cn,direct
export GOSUMDB=sum.golang.google.cn

go build ./...
go vet   ./...
go test  ./...
go run ./cmd/icechron --smoke-test           # 离线自检（含持久化重启恢复验证）
go run ./cmd/icechron --addr :8080 --db ./icechron.db   # 启动 HTTP 服务
```

## 技术栈

- Go 1.26.3（GOTOOLCHAIN=local，CGO_ENABLED=0）
- SQLite 3.46.1，纯 Go 驱动 modernc.org/sqlite v1.52.0（离线可构建）
- 标准库 net/http，无第三方 Web 框架

## HTTP API

路由统一以 `/api` 前缀，见 `internal/httpapi` 各 handler：

- 冰芯：`POST /api/cores`、`GET /api/cores`、`GET /api/cores/{id}`、`PATCH /api/cores/{id}/status`
- 切片：`POST /api/cores/{id}/slices`、`GET /api/cores/{id}/slices`、`GET /api/slices/{id}`、`PATCH /api/slices/{id}/status`
- 观测：`POST /api/slices/{id}/observations`（指纹幂等）、`GET /api/slices/{id}/observations`
- 标记：`POST /api/cores/{id}/markers`、`GET /api/cores/{id}/markers`、`PATCH /api/markers/{id}/status`
- 剖面：`POST /api/cores/{id}/profiles`、`GET /api/cores/{id}/profiles`、`GET /api/profiles/{id}`
- 推断：`POST /api/profiles/{id}/infer`、`GET /api/profiles/{id}/layers`、`GET /api/profiles/{id}/conflicts`、`GET /api/tasks/{id}`
- 发布：`POST /api/profiles/{id}/publish`、`GET /api/cores/{id}/chronology`
- 统计与健康：`GET /api/cores/{id}/stats`、`GET /api/summary`、`GET /api/health`

## Docker

```bash
bash build_benzhi_docker.sh task196-bubblechron linux/amd64
docker run --rm task196-bubblechron --smoke-test
```

`--smoke-test` 是容器交付与双架构（linux/amd64、linux/arm64）验证的唯一判据：
真实创建数据、执行推断、关闭并重新打开数据库验证持久化与重启恢复，退出码 0 即通过。
