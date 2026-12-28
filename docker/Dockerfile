# 运行镜像：构建时从 GitHub Release（固定标签 latest）下载预编译的 linux/amd64 二进制。
# 仓库里不再保存任何编译产物，二进制由 CI 在代码变动时自动打包发布。
# 构建上下文为本文件所在目录：docker build -t quizgo:local .
FROM alpine:3.21

# 发布包地址：默认取固定 Release "latest" 的最新资产；
# 离线/自建环境可用 --build-arg QUIZGO_URL=... 指向自己的下载源。
ARG QUIZGO_URL=https://github.com/zmbksyyr/QuizGo/releases/latest/download/quizgo-linux-amd64

WORKDIR /app
ENV PORT=8080 \
    DB_PATH=/app/data/exam.db \
    TZ=Asia/Shanghai

RUN apk add --no-cache ca-certificates tzdata wget \
    && mkdir -p /app/data \
    && wget -q -O /app/quizgo "${QUIZGO_URL}" \
    && chmod +x /app/quizgo

COPY docker-entrypoint.sh /app/docker-entrypoint.sh

EXPOSE 8080
VOLUME ["/app/data"]

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -q -O /dev/null "http://127.0.0.1:${PORT}/api/v1/health" || exit 1

CMD ["sh", "/app/docker-entrypoint.sh"]
