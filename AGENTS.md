# AGENTS.md（docker-db-auto-backup）

跨仓库契约以 `Felix2yu/.github` 为准，尤其是 `docs/backup.md`、`docs/makefile.md`、
`docs/build-script.md`。

## 项目概览

docker-db-auto-backup 是 Docker 宿主数据库自动备份工具：自动识别运行中的 MySQL /
MariaDB / PostgreSQL / Redis / SQLite 容器，导出备份、可选压缩，生成带体积与 SHA256
的 `manifest.json`，并支持 Kopia 异地推送与恢复演练。Go 1.27 单静态二进制（`CGO_ENABLED=0`）。

## 目录

- 根目录 `*.go`：`main.go` 入口、`config.go` 配置解析、`backup.go` / `restore.go` 主流程
- `docker.go`、`image.go`、`provider.go`：容器识别与数据库 provider
- `disk.go`、`redis`、`sqlite` 等相关实现与 `lock.go`：备份落盘、锁与一致快照
- `kopia.go`、`compress.go`、`notify.go`、`log.go`：异地仓库、压缩、通知与日志指标
- `scripts/`、`docs/`：辅助脚本与说明文档

## 命令

```bash
make build   # 构建二进制（CGO_ENABLED=0）
make dev
make test    # 运行测试
make lint    # vet / 静态检查
make fmt     # gofmt
make docker  # 构建镜像
make clean
```

## 契约与配置

- 备份产物的 `manifest.json` 必须包含整数 `format_version`（初始 `1`）与每个文件的
  `size` / `sha256`，写入内容必须与包内文件一致。
- 无 HTTP 业务接口；配置 `METRICS_ADDR` 时暴露指标与 `/healthz` 探活。
- 应用侧通过 `BACKUP_SQLITE_CMD` / `BACKUP_SQLITE_EXT` 声明 SQLite 自导出命令与产物类型，
  校验失败必须让本轮备份失败，不得静默存坏备份。
- 本仓作为 C 层工具保留既有环境变量名（`BACKUP_DIR`、`NOTIFY_URLS`、`KOPIA_*`、
  `BACKUP_INCLUDE_*` 等），属于工具级部署契约，不要单方面重命名。

## 改动后自查

1. `gofmt -l .` 无输出（跳过生成目录）
2. `go vet ./...`
3. `go test ./...`
4. 涉及 manifest / 恢复流程时补充或更新对应测试

## 不要做

- 不要跳过 SQLite zip 产物的魔数 / 类型校验。
- 不要删除或弱化 `manifest.json` 版本字段校验。
- 不要顺手重命名已文档化的工具级环境变量导致现有部署失效。
