# 运行镜像：直接把本目录下的 quizgo 拷进镜像，不联网、不编译。
# 构建上下文为本文件所在目录（docker/）。
#
# 使用前提：本目录里要有一个 64 位 Linux 版程序，文件名固定为 quizgo。
#   1) 从 Release 下（国内直连 GitHub 慢，建议用代理或先下到本地再传过去）：
#      https://github.com/zmbksyyr/QuizGo/releases/latest/download/quizgo-linux-amd64
#      下载后重命名为 quizgo 放进本目录即可（可执行位镜像里会补）。
#   2) 或在源码目录自行交叉编译：
#      CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o docker/quizgo .
#
# 注意：quizgo 不纳入版本管理（见 .gitignore），仓库里只留部署脚本。
# 构建：docker build -t quizgo:local .   或   docker compose up -d --build
FROM alpine:3.21

WORKDIR /app
ENV PORT=8080 \
    DB_PATH=/app/data/exam.db \
    TZ=Asia/Shanghai

# ca-certificates / tzdata 用于证书与时区（记录时间带 +08:00）；wget 供 HEALTHCHECK 用。
RUN apk add --no-cache ca-certificates tzdata wget \
    && mkdir -p /app/data

# 拷贝构建上下文（docker/ 目录）里的预编译二进制
COPY quizgo /app/quizgo
RUN chmod +x /app/quizgo

COPY docker-entrypoint.sh /app/docker-entrypoint.sh

EXPOSE 8080
VOLUME ["/app/data"]

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -q -O /dev/null "http://127.0.0.1:${PORT}/api/v1/health" || exit 1

CMD ["sh", "/app/docker-entrypoint.sh"]
