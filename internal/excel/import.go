package excel

import (
	"fmt"
	"io"
	"regexp"
	"strings"

	"exam-system/internal/models"

	"github.com/xuri/excelize/v2"
)

// RowError 描述导入文件中的一条数据错误。
type RowError struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

var optionPrefix = regexp.MustCompile(`^[A-Za-z]\s*[.．、:：]\s*`)
var answerSplitter = regexp.MustCompile(`[,，、;；\s/|]+`)

// ParseImport 解析并校验 Excel；只要存在错误行就返回错误列表且不导入任何数据。
func ParseImport(r io.Reader) ([]models.Question, []RowError, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, nil, fmt.Errorf("无法打开 Excel 文件: %w", err)
	}
	defer f.Close()

	sheet := sheetName
	valid := false
	for _, s := range f.GetSheetList() {
		if s == sheet {
			valid = true
			break
		}
	}
	if !valid {
		names := f.GetSheetList()
		if len(names) == 0 {
			return nil, nil, fmt.Errorf("Excel 中没有工作表")
		}
		sheet = names[0]
	}

	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, nil, fmt.Errorf("读取工作表失败: %w", err)
	}
	if len(rows) == 0 {
		return nil, nil, fmt.Errorf("Excel 内容为空")
	}

	// 表头映射允许用户调整列顺序。
	index := make(map[string]int, len(rows[0]))
	for i, cell := range rows[0] {
		index[strings.TrimSpace(cell)] = i
	}
	for _, required := range []string{"题型", "题干", "答案", "难度", "分类"} {
		if _, ok := index[required]; !ok {
			return nil, nil, fmt.Errorf("缺少必填表头「%s」，请使用标准模板", required)
		}
	}

	questions := make([]models.Question, 0, len(rows)-1)
	var errors []RowError
	for i := 1; i < len(rows); i++ {
		row := rows[i]
		if isBlankRow(row) {
			continue
		}
		q, errs := parseRow(row, index)
		if len(errs) > 0 {
			errors = append(errors, RowError{Row: i + 1, Message: strings.Join(errs, "；")})
			continue
		}
		questions = append(questions, q)
	}
	return questions, errors, nil
}

func isBlankRow(row []string) bool {
	for _, c := range row {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

func cell(row []string, index map[string]int, name string) string {
	i, ok := index[name]
	if !ok || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

func parseRow(row []string, index map[string]int) (models.Question, []string) {
	var q models.Question
	var errs []string

	q.Type = models.ParseType(cell(row, index, "题型"))
	if !models.IsValidType(q.Type) {
		errs = append(errs, "题型无效（应为单选题/多选题/判断题/填空题）")
	}
	q.Stem = cell(row, index, "题干")
	if q.Stem == "" {
		errs = append(errs, "题干不能为空")
	}
	q.Difficulty = models.ParseDifficulty(cell(row, index, "难度"))
	if !models.IsValidDifficulty(q.Difficulty) {
		errs = append(errs, "难度无效（应为简单/中等/困难）")
	}
	q.Category = cell(row, index, "分类")
	if q.Category == "" {
		errs = append(errs, "分类不能为空")
	}
	q.Analysis = cell(row, index, "解析")

	rawOptions := make([]string, 0, 4)
	for _, col := range []string{"选项A", "选项B", "选项C", "选项D"} {
		if v := optionPrefix.ReplaceAllString(cell(row, index, col), ""); v != "" {
			rawOptions = append(rawOptions, v)
		}
	}

	answerText := cell(row, index, "答案")
	if answerText == "" {
		errs = append(errs, "答案不能为空")
	}

	switch q.Type {
	case models.TypeSingle, models.TypeMultiple:
		if len(rawOptions) < 2 {
			errs = append(errs, "选择类题型至少需要填写两个选项")
		}
		q.Options = rawOptions
		tokens := answerSplitter.Split(strings.ToUpper(answerText), -1)
		seen := make(map[string]bool)
		var letters []string
		for _, t := range tokens {
			if t == "" {
				continue
			}
			t = strings.TrimLeft(t, " （).、")
			if len(t) == 0 || t[0] < 'A' || t[0] > 'Z' {
				errs = append(errs, fmt.Sprintf("答案「%s」不是有效选项字母", t))
				continue
			}
			letter := string(t[0])
			if seen[letter] {
				continue
			}
			seen[letter] = true
			letters = append(letters, letter)
			if int(letter[0]-'A') >= len(rawOptions) {
				errs = append(errs, fmt.Sprintf("答案选项 %s 超出已填写的选项范围", letter))
			}
		}
		if q.Type == models.TypeSingle && len(letters) != 1 {
			errs = append(errs, "单选题必须且只能有一个答案")
		}
		if q.Type == models.TypeMultiple && len(letters) < 2 {
			errs = append(errs, "多选题至少需要两个答案")
		}
		q.Answer = letters

	case models.TypeJudge:
		q.Options = nil
		normalized := models.NormalizeAnswer(models.TypeJudge, []string{answerText})
		if len(normalized) != 1 || (normalized[0] != "正确" && normalized[0] != "错误") {
			errs = append(errs, "判断题答案应为「正确」或「错误」")
		} else {
			q.Answer = normalized
		}

	case models.TypeBlank:
		q.Options = nil
		parts := strings.FieldsFunc(answerText, func(r rune) bool { return r == '|' || r == '｜' })
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p == "" {
				errs = append(errs, "填空题存在空的答案位")
				continue
			}
			q.Answer = append(q.Answer, p)
		}
		if len(q.Answer) == 0 {
			errs = append(errs, "填空题答案不能为空")
		}
	}
	return q, errs
}
