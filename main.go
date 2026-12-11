// 单人考试系统：Gin + GORM + SQLite + Excelize + Vue3(go:embed)。
// 单文件部署，运行时无需安装数据库、Node 或其他依赖。
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"exam-system/internal/config"
	"exam-system/internal/database"
	"exam-system/internal/handlers"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("获取数据库连接失败: %v", err)
	}
	defer sqlDB.Close()

	stopWorker := make(chan struct{})
	database.StartExpiryWorker(db, stopWorker)
	defer close(stopWorker)

	router, err := handlers.NewRouter(db, cfg)
	if err != nil {
		log.Fatalf("路由初始化失败: %v", err)
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- server.ListenAndServe()
	}()

	fmt.Printf("单人考试系统已启动\n  访问地址: http://localhost:%s\n  数据库:   %s\n  端口配置: PORT 环境变量（默认 8080）\n", cfg.Port, cfg.DBPath)
	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP 服务异常退出: %v", err)
		}
	case <-waitSignal():
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
		log.Println("服务已优雅退出")
	}
}

func waitSignal() <-chan os.Signal {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	return ch
}
