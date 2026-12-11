// Package models 定义数据库模型与业务常量。
package models

import (
	"sort"
	"strings"
	"time"
)

// 题型常量。
const (
	TypeSingle   = "single"   // 单选题
	TypeMultiple = "multiple" // 多选题
	TypeJudge    = "judge"    // 判断题
	TypeBlank    = "blank"    // 填空题
)

// 难度常量。
const (
	DiffEasy   = "easy"   // 简单
	DiffMedium = "medium" // 中等
	DiffHard   = "hard"   // 困难
)

var AllTypes = []string{TypeSingle, TypeMultiple, TypeJudge, TypeBlank}
var AllDifficulties = []string{DiffEasy, DiffMedium, DiffHard}

var typeLabels = map[string]string{
	TypeSingle: "单选题", TypeMultiple: "多选题", TypeJudge: "判断题", TypeBlank: "填空题",
}
var typeFromLabel = map[string]string{
	"单选题": TypeSingle, "单选": TypeSingle, "single": TypeSingle, "SINGLE": TypeSingle,
	"多选题": TypeMultiple, "多选": TypeMultiple, "multiple": TypeMultiple, "MULTIPLE": TypeMultiple,
	"判断题": TypeJudge, "判断": TypeJudge, "judge": TypeJudge, "JUDGE": TypeJudge,
	"填空题": TypeBlank, "填空": TypeBlank, "blank": TypeBlank, "BLANK": TypeBlank,
}

var diffLabels = map[string]string{
	DiffEasy: "简单", DiffMedium: "中等", DiffHard: "困难",
}
var diffFromLabel = map[string]string{
	"简单": DiffEasy, "easy": DiffEasy, "EASY": DiffEasy, "易": DiffEasy,
	"中等": DiffMedium, "medium": DiffMedium, "MEDIUM": DiffMedium, "中": DiffMedium,
	"困难": DiffHard, "hard": DiffHard, "HARD": DiffHard, "难": DiffHard,
}

// Question 题库中的一道题。Options 用 JSON 存储纯文本选项（下标 0 => A）。
// Answer 用 JSON 字符串数组存储：单选 ["A"]；多选 ["A","C"]；判断 ["正确"]；
// 填空 ["北京/北京市","中国"]（每个元素是一道空，"/" 分隔可接受的同义答案）。
type Question struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	Type       string    `json:"type" gorm:"size:16;not null;index"`
	Stem       string    `json:"stem" gorm:"type:text;not null"`
	Options    []string  `json:"options" gorm:"serializer:json"`
	Answer     []string  `json:"answer" gorm:"serializer:json"`
	Analysis   string    `json:"analysis" gorm:"type:text"`
	Difficulty string    `json:"difficulty" gorm:"size:16;not null;index"`
	Category   string    `json:"category" gorm:"size:64;not null;index"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// PublicQuestion 是考试/练习时下发给前端的视图，绝不包含答案与解析。
type PublicQuestion struct {
	ID         uint     `json:"id"`
	Type       string   `json:"type"`
	TypeLabel  string   `json:"type_label"`
	Stem       string   `json:"stem"`
	Options    []string `json:"options"`
	Difficulty string   `json:"difficulty"`
	Category   string   `json:"category"`
}

// ToPublic 去除敏感字段。
func (q Question) ToPublic() PublicQuestion {
	options := q.Options
	if q.Type == TypeJudge {
		options = []string{"正确", "错误"}
	}
	return PublicQuestion{
		ID: q.ID, Type: q.Type, TypeLabel: TypeLabel(q.Type), Stem: q.Stem,
		Options: options, Difficulty: q.Difficulty, Category: q.Category,
	}
}

// TypeLabel 返回题型中文名。
func TypeLabel(t string) string {
	if l, ok := typeLabels[t]; ok {
		return l
	}
	return t
}

// DiffLabel 返回难度中文名。
func DiffLabel(d string) string {
	if l, ok := diffLabels[d]; ok {
		return l
	}
	return d
}

// ParseType 把 Excel/接口中的题型文本归一化为内部常量。
func ParseType(s string) string {
	s = strings.TrimSpace(s)
	if t, ok := typeFromLabel[s]; ok {
		return t
	}
	return strings.ToLower(s)
}

// ParseDifficulty 把难度文本归一化为内部常量。
func ParseDifficulty(s string) string {
	s = strings.TrimSpace(s)
	if d, ok := diffFromLabel[s]; ok {
		return d
	}
	return strings.ToLower(s)
}

// IsValidType / IsValidDifficulty 用于校验。
func IsValidType(t string) bool {
	for _, v := range AllTypes {
		if v == t {
			return true
		}
	}
	return false
}

func IsValidDifficulty(d string) bool {
	for _, v := range AllDifficulties {
		if v == d {
			return true
		}
	}
	return false
}

// OptionKeys 返回某题可用的选项字母列表。
func (q Question) OptionKeys() []string {
	n := len(q.Options)
	if q.Type == TypeJudge {
		n = 2
	}
	if n <= 0 {
		return nil
	}
	keys := make([]string, 0, n)
	for i := 0; i < n && i < 26; i++ {
		keys = append(keys, string(rune('A'+i)))
	}
	return keys
}

// NormalizeAnswer 按题型把用户或标准答案规范化，便于比较。
func NormalizeAnswer(t string, answers []string) []string {
	out := make([]string, 0, len(answers))
	for _, a := range answers {
		a = strings.TrimSpace(strings.ReplaceAll(a, "．", "."))
		if a != "" {
			out = append(out, a)
		}
	}
	switch t {
	case TypeSingle, TypeMultiple:
		for i, a := range out {
			a = strings.ToUpper(strings.TrimLeft(a, " （().、"))
			// 允许 "A. 内容" 形式的答案，只取首字母。
			if len(a) > 0 {
				a = string(a[0])
			}
			out[i] = a
		}
		if t == TypeMultiple {
			sort.Strings(out)
			uniq := out[:0]
			for i, a := range out {
				if i == 0 || a != out[i-1] {
					uniq = append(uniq, a)
				}
			}
			out = uniq
		}
	case TypeJudge:
		for i, a := range out {
			switch strings.ToLower(a) {
			case "true", "t", "yes", "y", "对", "正确", "a", "1":
				out[i] = "正确"
			case "false", "f", "no", "n", "错", "错误", "b", "0":
				out[i] = "错误"
			}
		}
	case TypeBlank:
		for i, a := range out {
			out[i] = strings.ToLower(strings.TrimSpace(a))
		}
	}
	return out
}

// CheckAnswer 判断用户答案是否正确，并返回规范化后的标准答案。
// 填空题每个空内用 "/" 分隔可接受的同义答案。
func CheckAnswer(q Question, user []string) (bool, []string) {
	correct := NormalizeAnswer(q.Type, q.Answer)
	got := NormalizeAnswer(q.Type, user)

	switch q.Type {
	case TypeSingle:
		if len(correct) == 0 || len(got) == 0 {
			return false, correct
		}
		return got[0] == correct[0], correct
	case TypeMultiple:
		if len(correct) == 0 || len(got) != len(correct) {
			return false, correct
		}
		for i := range correct {
			if got[i] != correct[i] {
				return false, correct
			}
		}
		return true, correct
	case TypeJudge:
		if len(correct) == 0 || len(got) == 0 {
			return false, correct
		}
		return got[0] == correct[0], correct
	case TypeBlank:
		if len(correct) == 0 || len(got) != len(correct) {
			return false, correct
		}
		for i := range correct {
			acceptable := strings.Split(correct[i], "/")
			matched := false
			for _, a := range acceptable {
				if strings.ToLower(strings.TrimSpace(a)) == got[i] {
					matched = true
					break
				}
			}
			if !matched {
				return false, correct
			}
		}
		return true, correct
	}
	return false, correct
}
