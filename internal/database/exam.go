package database

import (
	"errors"
	"strconv"
	"time"

	"exam-system/internal/models"

	"gorm.io/gorm"
)

// GradeSession 对一次考试会话判分、生成成绩记录、写答题日志并更新错题本。
// 整个过程在一个事务中完成，保证成绩与明细一致。
func GradeSession(db *gorm.DB, s *models.ExamSession, finalStatus string) (*models.ExamRecord, error) {
	if s.Status != models.ExamOngoing {
		return nil, nil
	}

	var record *models.ExamRecord
	err := db.Transaction(func(tx *gorm.DB) error {
		var questions []models.Question
		if len(s.QuestionIDs) > 0 {
			if err := tx.Where("id IN ?", s.QuestionIDs).Find(&questions).Error; err != nil {
				return err
			}
		}
		qmap := make(map[uint]models.Question, len(questions))
		for _, q := range questions {
			qmap[q.ID] = q
		}

		details := make([]models.ExamAnswer, 0, len(s.QuestionIDs))
		correctCount := 0
		for _, qid := range s.QuestionIDs {
			q, ok := qmap[qid]
			if !ok {
				continue
			}
			key := strconv.FormatUint(uint64(qid), 10)
			userAnswer := s.Answers[key]
			isCorrect, correctAnswer := models.CheckAnswer(q, userAnswer)
			if isCorrect {
				correctCount++
			}
			details = append(details, models.ExamAnswer{
				QuestionID: qid, Stem: q.Stem, Category: q.Category, Difficulty: q.Difficulty,
				Type: q.Type, Options: q.Options, UserAnswer: userAnswer, CorrectAnswer: correctAnswer,
				Analysis: q.Analysis, IsCorrect: isCorrect,
			})
			if err := tx.Create(&models.AnswerLog{
				QuestionID: qid, Category: q.Category, Difficulty: q.Difficulty,
				Mode: "exam", IsCorrect: isCorrect,
			}).Error; err != nil {
				return err
			}
			if err := UpdateWrongBook(tx, qid, isCorrect); err != nil {
				return err
			}
		}

		total := len(s.QuestionIDs)
		score := float64(0)
		if total > 0 {
			score = float64(correctCount) / float64(total) * 100
		}
		now := time.Now()
		// 用时取实际经过时间，而不是试卷设定的总时长（后者是倒计时上限）。
		elapsed := int(now.Sub(s.StartedAt).Seconds())
		if elapsed < 0 {
			elapsed = 0
		}
		if elapsed > s.DurationSec {
			elapsed = s.DurationSec
		}
		record = &models.ExamRecord{
			SessionID: s.ID, TotalCount: total, CorrectCount: correctCount,
			Score: score, DurationSec: elapsed, Status: finalStatus,
			StartedAt: s.StartedAt, SubmittedAt: now, Details: details,
		}
		if err := tx.Create(record).Error; err != nil {
			return err
		}
		return tx.Model(&models.ExamSession{}).Where("id = ?", s.ID).Updates(map[string]interface{}{
			"status": finalStatus, "score": score, "correct_count": correctCount,
			"submitted_at": now,
		}).Error
	})
	return record, err
}

// UpdateWrongBook 维护错题本：答错则新增或累计错误次数，连续答对 2 次后自动标记掌握。
func UpdateWrongBook(tx *gorm.DB, questionID uint, isCorrect bool) error {
	var w models.WrongQuestion
	err := tx.Where("question_id = ?", questionID).First(&w).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		if !isCorrect {
			return tx.Create(&models.WrongQuestion{
				QuestionID: questionID, WrongCount: 1, LastWrongAt: time.Now(),
			}).Error
		}
		return nil
	}
	if err != nil {
		return err
	}

	if !isCorrect {
		return tx.Model(&w).Updates(map[string]interface{}{
			"wrong_count":   gorm.Expr("wrong_count + 1"),
			"correct_count": 0,
			"mastered":      false,
			"last_wrong_at": time.Now(),
		}).Error
	}
	newCorrect := w.CorrectCount + 1
	return tx.Model(&w).Updates(map[string]interface{}{
		"correct_count": newCorrect,
		"mastered":      newCorrect >= 2,
	}).Error
}

// RandomQuestions 按题型/难度/分类筛选并随机抽题。
func RandomQuestions(db *gorm.DB, qType, difficulty, category string, count int) ([]models.Question, error) {
	q := db.Model(&models.Question{})
	if qType != "" {
		q = q.Where("type = ?", qType)
	}
	if difficulty != "" {
		q = q.Where("difficulty = ?", difficulty)
	}
	if category != "" {
		q = q.Where("category = ?", category)
	}
	var questions []models.Question
	if err := q.Order("RANDOM()").Limit(count).Find(&questions).Error; err != nil {
		return nil, err
	}
	return questions, nil
}

// FindSessionsQuestions 按题目 ID 原顺序取题。
func FindSessionsQuestions(db *gorm.DB, ids []uint) ([]models.Question, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var questions []models.Question
	if err := db.Where("id IN ?", ids).Find(&questions).Error; err != nil {
		return nil, err
	}
	byID := make(map[uint]models.Question, len(questions))
	for _, q := range questions {
		byID[q.ID] = q
	}
	ordered := make([]models.Question, 0, len(ids))
	for _, id := range ids {
		if q, ok := byID[id]; ok {
			ordered = append(ordered, q)
		}
	}
	return ordered, nil
}
