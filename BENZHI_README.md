# task196-bubblechron 评测说明

## 构建

```bash
bash build_benzhi_docker.sh task196-bubblechron <平台>
```

- 平台：`linux/amd64` 或 `linux/arm64`，产物镜像 `task196-bubblechron:<平台>`。
- 镜像基于 `golang:1.26.3-bookworm` 单阶段构建，`CGO_ENABLED=0`，纯 Go SQLite 驱动，离线可构建。

## 自检契约（--smoke-test）

```bash
docker run --rm task196-bubblechron --smoke-test
```

入口 `--smoke-test` 不启动长驻服务，而是执行完整业务闭环并验证持久化与重启恢复：

1. 登记冰芯与连续切片；
2. 写入气泡观测与三个年龄标记（其中两个为硬锚点）；
3. 执行单调年代区间推断，发现中段约束冲突；
4. 锁定可靠标记、把污染切片标记为污染；
5. 重新推断并发布版本化单调年代剖面；
6. 关闭数据库并重新打开同一数据库，验证恢复（切片计数、已发布剖面、排除清单、层估计）；
7. 退出码 0 表示通过；任何断言失败以非 0 退出。

## API 形态

- 路由前缀 `/api`，JSON 请求/响应；
- 错误统一 `{"error":{"code":"...","message":"..."}}`，状态码 400/404/409/422/500；
- 观测写入按内容指纹幂等（重复提交返回已有记录）。

## 版本化发布

- 剖面从 `pending → conflict/inferred → published`；已发布剖面拒绝直接编辑；
- 发布时冻结全部污染切片为排除清单（exclusion_entries），不可改写。
