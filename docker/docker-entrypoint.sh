#!/bin/sh
set -e

# 数据目录（数据卷挂载点）。首次启动由程序自己建表并写入初始题库，
# 不再依赖仓库内预置的数据库文件；已有数据库则原样保留。
DATA_DIR=$(dirname "${DB_PATH:-/app/data/exam.db}")
mkdir -p "$DATA_DIR"

exec /app/quizgo
