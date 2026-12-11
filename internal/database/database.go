// Package database 负责 SQLite 连接、建表、迁移与事务型业务逻辑。
package database

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"exam-system/internal/config"
	"exam-system/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// Open 打开数据库、启用 WAL、自动建表并写入演示题目。
func Open(cfg config.Config) (*gorm.DB, error) {
	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}

	dsn := fmt.Sprintf("%s?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)", cfg.DBPath)
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	// 显式执行 PRAGMA，兼容不同驱动版本对 DSN 参数的支持差异。
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA synchronous=NORMAL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA foreign_keys=ON;",
	} {
		if err := db.Exec(pragma).Error; err != nil {
			return nil, fmt.Errorf("设置数据库参数失败 %s: %w", pragma, err)
		}
	}

	if err := db.AutoMigrate(
		&models.Question{},
		&models.ExamSession{},
		&models.ExamRecord{},
		&models.ExamAnswer{},
		&models.AnswerLog{},
		&models.WrongQuestion{},
	); err != nil {
		return nil, fmt.Errorf("自动建表失败: %w", err)
	}

	// 大题库常用筛选与统计的复合索引。IF NOT EXISTS 保证重复启动安全。
	for _, ddl := range []string{
		"CREATE INDEX IF NOT EXISTS idx_questions_filter ON questions(type, difficulty, category, id)",
		"CREATE INDEX IF NOT EXISTS idx_wrong_question_recent ON wrong_questions(mastered, last_wrong_at DESC)",
		"CREATE INDEX IF NOT EXISTS idx_answer_log_group ON answer_logs(category, is_correct)",
		"CREATE INDEX IF NOT EXISTS idx_exam_answer_record ON exam_answers(record_id, id)",
	} {
		if err := db.Exec(ddl).Error; err != nil {
			return nil, fmt.Errorf("创建索引失败 %s: %w", ddl, err)
		}
	}

	if err := seedIfEmpty(db); err != nil {
		return nil, fmt.Errorf("初始化演示数据失败: %w", err)
	}
	return db, nil
}

// StartExpiryWorker 启动后台协程，自动把超时未交卷的考试判为过期并记录成绩。
func StartExpiryWorker(db *gorm.DB, stop <-chan struct{}) {
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				_ = ExpireOngoingExams(db)
			}
		}
	}()
}

// ExpireOngoingExams 处理所有已过期的进行中考试。
func ExpireOngoingExams(db *gorm.DB) error {
	var sessions []models.ExamSession
	if err := db.Where("status = ? AND deadline < ?", models.ExamOngoing, time.Now()).
		Find(&sessions).Error; err != nil {
		return err
	}
	for i := range sessions {
		if _, err := GradeSession(db, &sessions[i], models.ExamExpired); err != nil {
			return err
		}
	}
	return nil
}

// seedIfEmpty 只在题库为空时写入演示数据，方便首次启动即可体验全部功能。
func seedIfEmpty(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.Question{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	demo := []models.Question{
		{Type: models.TypeSingle, Stem: "Go 语言中用于声明并发协程的关键字是？", Options: []string{"go", "defer", "chan", "sync"}, Answer: []string{"A"}, Analysis: "go 关键字用于启动一个 goroutine。", Difficulty: models.DiffEasy, Category: "Go语言"},
		{Type: models.TypeSingle, Stem: "GORM 中用于自动迁移表结构的方法是？", Options: []string{"Migrate()", "AutoMigrate()", "CreateTable()", "Sync()"}, Answer: []string{"B"}, Analysis: "AutoMigrate 会按需创建表和新增列。", Difficulty: models.DiffEasy, Category: "Go语言"},
		{Type: models.TypeMultiple, Stem: "以下哪些是 SQLite 的特点？（多选）", Options: []string{"嵌入式", "零配置", "需要独立服务进程", "单文件存储"}, Answer: []string{"A", "B", "D"}, Analysis: "SQLite 不需要独立的数据库服务进程。", Difficulty: models.DiffMedium, Category: "数据库"},
		{Type: models.TypeMultiple, Stem: "下列哪些属于 Gin 框架的中间件？（多选）", Options: []string{"Logger", "Recovery", "CORS", "GORM"}, Answer: []string{"A", "B", "C"}, Analysis: "GORM 是 ORM 框架，不是 Gin 中间件。", Difficulty: models.DiffMedium, Category: "Go语言"},
		{Type: models.TypeJudge, Stem: "WAL 模式下，读操作会阻塞写操作。", Options: nil, Answer: []string{"错误"}, Analysis: "WAL 允许读写并发，读操作不会阻塞写操作。", Difficulty: models.DiffMedium, Category: "数据库"},
		{Type: models.TypeJudge, Stem: "go:embed 可以把静态文件打包进单个可执行文件。", Options: nil, Answer: []string{"正确"}, Analysis: "go:embed 在编译期把文件嵌入二进制。", Difficulty: models.DiffEasy, Category: "Go语言"},
		{Type: models.TypeBlank, Stem: "关系型数据库中，用于唯一标识一条记录的约束叫____；SQL 中查询前 N 条记录常用关键字____。", Options: nil, Answer: []string{"主键/primary key", "limit"}, Analysis: "主键保证唯一性，LIMIT 限制返回行数。", Difficulty: models.DiffHard, Category: "数据库"},
		{Type: models.TypeBlank, Stem: "HTTP 状态码 200 表示____，404 表示____。", Options: nil, Answer: []string{"成功/OK", "未找到/Not Found"}, Analysis: "2xx 成功，4xx 客户端错误。", Difficulty: models.DiffEasy, Category: "网络基础"},
	}
	return db.Create(&demo).Error
}
