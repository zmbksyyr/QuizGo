# QuizGo

一个单人在线考试 / 练习系统。Go 编写，前端 Vue3 通过 `go:embed` 打包进二进制，编译后是**单文件、无外部依赖**的可执行程序（Linux / Windows 均可）。

## 功能

- **题库管理**：单选、多选、判断、填空四种题型，支持题干 / 选项 / 答案 / 解析 / 难度 / 分类，CRUD 与多条件筛选、分页搜索。
- **Excel 导入导出**：提供带样式和下拉验证的空白模板；导入时逐行校验并批量入库，返回错误行详情；可按筛选条件导出。
- **练习模式**：随机抽题、即时判分反馈，可只练未掌握的错题，不计分。
- **模拟考试**：按难度 / 分类 / 题型自动组卷，倒计时、草稿自动保存、交卷计分、超时自动交卷。
- **成绩与错题**：考试历史与详情、错题自动收集（连续答对 2 次标记掌握）、按分类统计正确率。
- 响应式界面，手机端触摸友好（按钮最小 44px），桌面端居中布局。

## 技术栈

Gin · GORM · SQLite（WAL 模式，纯 Go 驱动无需 CGO）· Excelize · Vue3 + Vite · `go:embed`

## 直接运行

从 [Releases](https://github.com/zmbksyyr/QuizGo/releases/latest) 下载对应平台的二进制，直接执行（代码有变动会由 CI 自动重新打包，仓库里始终只保留最新的一个 Release）：

```bash
./quizgo-windows-amd64.exe   # Windows x86-64
./quizgo-linux-amd64         # Linux x86-64
```

浏览器打开 `http://localhost:8080`。数据库默认生成在可执行文件同目录 `data/exam.db`，首次启动自动建表。题库可通过 Excel 模板导入。

环境变量：

| 变量 | 说明 | 默认值 |
|---|---|---|
| `PORT` | 监听端口 | `8080` |
| `DB_PATH` | 数据库路径 | `./data/exam.db` |
| `MAX_UPLOAD_MB` | Excel 上传上限（MB） | `10` |

## 自动化构建（CI）

`.github/workflows/release.yml`：push 到 `master` 或手动触发时，在 Ubuntu 上交叉编译 `linux/amd64` 与 `windows/amd64` 两个产物，校验后**覆盖**推送到固定 Release（标签 `latest`）。同名资产每次被替换，其他历史 Release 会被自动删除，所以仓库里始终只有一个发布、且总是最新代码构建的。

- 二进制下载地址（固定不变）：`https://github.com/zmbksyyr/QuizGo/releases/latest/download/quizgo-linux-amd64`
- Windows：`.../releases/latest/download/quizgo-windows-amd64.exe`
- 仓库里不保存任何编译产物（`docker/` 只剩脚本），需要产物就去 Release 取。

## Docker 部署（NAS 推荐）

`docker/` 目录只放部署脚本（`Dockerfile`、compose、启动脚本），镜像构建时**直接 `COPY` 本目录下的 `quizgo`**，不联网下载、不做编译。

使用前先把 64 位 Linux 版程序放到 `docker/` 并**命名为 `quizgo`**（这个文件不入库，`.gitignore` 已忽略）：

```bash
# 方式一：从 Release 下（国内直连 GitHub 较慢，可走代理或先下到本地再拷进去）
curl -L -o docker/quizgo https://github.com/zmbksyyr/QuizGo/releases/latest/download/quizgo-linux-amd64

# 方式二：在源码目录自己交叉编译
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o docker/quizgo .
```

然后：

```bash
cd docker
docker compose up -d --build
```

访问 `http://NAS的IP:8080`。数据库在 `docker/data/exam.db`，升级或重建容器都不会丢；首次启动程序自己建表并写入初始题库。

- 架构：仅 `amd64`（`quizgo` 需为 x86-64 的 Linux 静态二进制）。
- 端口冲突：`HOST_PORT=8081 docker compose up -d --build`
- 升级：换掉 `docker/quizgo` 后执行 `cd docker && docker compose up -d --build`，镜像按新文件重建，数据卷不动。
- 不想在 NAS 上装 Go：把编译好的 `quizgo` 和 `docker/` 三个脚本一起拷过去即可，构建过程只依赖 `alpine:3.21` 基础镜像。

## 目录结构

```
main.go                 程序入口，启动服务
internal/
  config/               环境变量配置
  database/             建表、WAL、组卷与判分事务
  models/               数据模型
  handlers/             API 与路由（/api/v1）
  excel/                模板生成、导入校验、导出
  web/                  go:embed 嵌入的前端产物
frontend/               Vue3 源码（npm run build 输出到 internal/web/dist）
docker/                 Dockerfile、compose、启动脚本（本地自行放入 quizgo，不入库）
.github/workflows/      CI：代码变动自动编译并覆盖 Release
```

## 从源码构建

需要 Go 1.27+（前端构建还需 Node.js）：

```bash
npm --prefix frontend install && npm --prefix frontend run build   # 可选：dist 已随仓库提供
go build -o exam-system .
# 交叉编译
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o exam-system-linux-amd64 .
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o exam-system-linux-arm64 .
```

## API

路由集中在 `internal/handlers/router.go`，统一前缀 `/api/v1`，涵盖题库、Excel、练习、考试、成绩与统计；健康检查为 `GET /api/v1/health`。
