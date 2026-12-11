#!/bin/sh
set -e

mkdir -p /app/data

# 首次启动时把初始数据复制到数据卷；已有数据库则保留用户数据。
if [ ! -f "${DB_PATH:-/app/data/exam.db}" ]; then
    cp /app/seed/exam.db "${DB_PATH:-/app/data/exam.db}"
fi

exec /app/quizgo
