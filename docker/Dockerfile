# 运行镜像：直接使用同目录预编译好的 quizgo 二进制，无需编译环境。
# 构建上下文为 docker/ 目录，按目标架构自动选择对应二进制。
FROM alpine:3.21

ARG TARGETARCH=amd64

WORKDIR /app
ENV PORT=8080 \
    DB_PATH=/app/data/exam.db \
    TZ=Asia/Shanghai

RUN apk add --no-cache ca-certificates tzdata wget \
    && mkdir -p /app/data /app/seed

# 按架构选择二进制：arm64 用 quizgo-arm64，其余用 quizgo（amd64）。
COPY quizgo quizgo-arm64 /app/
RUN if [ "$TARGETARCH" = "arm64" ]; then mv /app/quizgo-arm64 /app/quizgo; \
    else rm -f /app/quizgo-arm64; fi && chmod +x /app/quizgo

COPY seed/exam.db /app/seed/exam.db
COPY docker-entrypoint.sh /app/docker-entrypoint.sh

EXPOSE 8080
VOLUME ["/app/data"]

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -q -O /dev/null "http://127.0.0.1:${PORT}/api/v1/health" || exit 1

CMD ["sh", "/app/docker-entrypoint.sh"]
