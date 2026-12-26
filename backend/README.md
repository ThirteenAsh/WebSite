# Go 后端

在本目录启动开发服务：

```text
go run ./cmd/server serve
```

默认监听 `127.0.0.1:8080`，Vue 开发服务器通过代理访问接口。配置读取本目录 `.env`，图片默认保存在 `uploads/`。修改 Go 代码后需要停止并重新运行。

### 作品四表升级（010）

先停止所有旧版后端和其他写入进程，备份完整 MySQL 库并验证可恢复。先在副本上执行 `go run ./cmd/server migrate`，再对目标库执行并启动新版前后端。`migrate` 只升级已有库，不初始化管理员或导入默认作品。`serve` 和 `init` 也会自动执行同一套迁移，请勿让旧进程与新版并行运行。

升级会给旧作品设置 software，复制并逐字段核对扩展数据，核对通过后通过一次 ALTER 移除旧字段。不要单独执行 010 SQL 文件。核对失败时旧列仍在，排查冲突后可重新运行。升级后检查内容总数、作品类型、文章短码及已关联仓库。回滚需配合升级前备份和旧程序，不能直接切回旧二进制。

首次初始化和维护命令：

```text
go run ./cmd/server init
go run ./cmd/server reset-password
go test ./...
go vet ./...
go build -o bin/thirteenash ./cmd/server
```

`init` 用于首次初始化，可重复执行；日常启动只用 `serve`，会在启动接口前自动补齐数据库结构，不重置管理员、设置或已有内容。真实数据库测试需显式设置 `TEST_MYSQL=1`，会创建随机临时测试库并清理。

升级已有站点后重新启动后端即可自动迁移，也可提前执行 `go run ./cmd/server init`。迁移会扩展内容标记的容量，保留原有单标签和已有内容；内容标记、仓库主要语言均支持每行一项。

图片旋转使用的 `revision` 字段会在 `serve` 启动时自动补齐；该迁移可重复执行并保留已有图片和引用。

程序入口为 `cmd/server/main.go`，内部实现位于 `internal/`，初始 SQL 位于 `migrations/001_init.sql`。详细目录和依赖方向见 [架构说明](../docs/architecture.md)，完整前后端启动说明见 [项目说明](../README.md)。
