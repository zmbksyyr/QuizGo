// Package excel 负责题库 Excel 模板生成、数据校验与导入导出。
package excel

import (
	"bytes"
	"fmt"

	"exam-system/internal/models"

	"github.com/xuri/excelize/v2"
)

const sheetName = "题目"

// Headers 是导入导出使用的表头顺序，也是导入校验的依据。
var Headers = []string{"题型", "题干", "选项A", "选项B", "选项C", "选项D", "答案", "解析", "难度", "分类"}

// BuildTemplate 生成带样式、下拉选项和填写说明的空白 Excel 模板。
func BuildTemplate() ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	buildSheet(f, true)
	if err := buildHelpSheet(f); err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ExportQuestions 把题目列表导出为同结构的 Excel 文件。
func ExportQuestions(questions []models.Question) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	buildSheet(f, false)
	row := 2
	for _, q := range questions {
		values := questionToRow(q)
		cell, err := excelize.CoordinatesToCellName(1, row)
		if err != nil {
			return nil, err
		}
		if err := f.SetSheetRow(sheetName, cell, &values); err != nil {
			return nil, err
		}
		row++
	}
	if err := buildHelpSheet(f); err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func buildSheet(f *excelize.File, withValidation bool) {
	f.SetSheetName("Sheet1", sheetName)

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#FFFFFF", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#2563EB"}},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border: []excelize.Border{
			{Type: "left", Color: "#CBD5E1", Style: 1}, {Type: "right", Color: "#CBD5E1", Style: 1},
			{Type: "top", Color: "#CBD5E1", Style: 1}, {Type: "bottom", Color: "#CBD5E1", Style: 1},
		},
	})
	bodyStyle, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Vertical: "top", WrapText: true},
		Font:      &excelize.Font{Size: 11},
	})

	_ = f.SetSheetRow(sheetName, "A1", &Headers)
	for _, col := range []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"} {
		_ = f.SetCellStyle(sheetName, col+"1", col+"1", headerStyle)
	}
	_ = f.SetRowHeight(sheetName, 1, 28)
	_ = f.SetColWidth(sheetName, "A", "A", 12)
	_ = f.SetColWidth(sheetName, "B", "B", 48)
	for _, col := range []string{"C", "D", "E", "F"} {
		_ = f.SetColWidth(sheetName, col, col, 24)
	}
	_ = f.SetColWidth(sheetName, "G", "G", 24)
	_ = f.SetColWidth(sheetName, "H", "H", 34)
	_ = f.SetColWidth(sheetName, "I", "I", 10)
	_ = f.SetColWidth(sheetName, "J", "J", 16)
	_ = f.AutoFilter(sheetName, "A1:J1", nil)
	_ = f.SetPanes(sheetName, &excelize.Panes{
		Freeze: true, Split: false, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft",
	})

	// 预留 1000 行样式，使填写区域保持统一外观。
	for row := 2; row <= 1001; row++ {
		for _, col := range []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"} {
			_ = f.SetCellStyle(sheetName, fmt.Sprintf("%s%d", col, row), fmt.Sprintf("%s%d", col, row), bodyStyle)
		}
	}

	if withValidation {
		addDropList(f, "A2:A1001", []string{"单选题", "多选题", "判断题", "填空题"})
		addDropList(f, "I2:I1001", []string{"简单", "中等", "困难"})
		addDropList(f, "G2:G1001", []string{"正确", "错误"})
	}
}

func addDropList(f *excelize.File, sqref string, values []string) {
	dv := excelize.NewDataValidation(true)
	dv.Sqref = sqref
	dv.ShowDropDown = false // Excel 中 false 表示显示下拉箭头
	dv.SetError(excelize.DataValidationErrorStyleStop, "输入无效", "请从下拉列表中选择有效值")
	if err := dv.SetDropList(values); err != nil {
		return
	}
	_ = f.AddDataValidation(sheetName, dv)
}

func buildHelpSheet(f *excelize.File) error {
	name := "填写说明"
	if _, err := f.NewSheet(name); err != nil {
		return err
	}
	lines := [][]interface{}{
		{"字段", "填写规则"},
		{"题型", "单选题 / 多选题 / 判断题 / 填空题（可从下拉框选择）"},
		{"题干", "必填，填空题用连续的 ____ 表示待填空的位置"},
		{"选项A~D", "单选/多选必填至少两个选项；可写纯文本或 \"A. 内容\"。判断/填空留空即可"},
		{"答案", "单选：A；多选：A,C（英文逗号分隔）；判断：正确 或 错误；填空：第一个空|第二个空，同义答案用 / 分隔，例如 北京/北京市|中国"},
		{"解析", "选填，练习和成绩详情中展示"},
		{"难度", "简单 / 中等 / 困难（可从下拉框选择）"},
		{"分类", "必填，例如 Go语言、数据库，可按分类组卷与统计"},
		{"示例", "单选｜Go 的关键字是？｜go｜defer｜chan｜sync｜A｜goroutine 用 go 启动｜简单｜Go语言"},
		{"示例", "填空｜HTTP 200 表示____，404 表示____｜｜｜｜｜成功/OK|未找到/Not Found｜状态码说明｜简单｜网络基础"},
	}
	for i, line := range lines {
		cell, err := excelize.CoordinatesToCellName(1, i+1)
		if err != nil {
			return err
		}
		if err := f.SetSheetRow(name, cell, &line); err != nil {
			return err
		}
	}
	_ = f.SetColWidth(name, "A", "A", 12)
	_ = f.SetColWidth(name, "B", "B", 100)
	style, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#0F766E"}},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	_ = f.SetCellStyle(name, "A1", "B1", style)
	return nil
}

func questionToRow(q models.Question) []interface{} {
	options := make([]string, 4)
	for i := 0; i < 4 && i < len(q.Options); i++ {
		options[i] = fmt.Sprintf("%c. %s", 'A'+i, q.Options[i])
	}
	answer := ""
	if len(q.Answer) > 0 {
		switch q.Type {
		case models.TypeMultiple:
			for i, a := range q.Answer {
				if i > 0 {
					answer += ","
				}
				answer += a
			}
		case models.TypeJudge:
			answer = q.Answer[0]
		default:
			for i, a := range q.Answer {
				if i > 0 {
					answer += "|"
				}
				answer += a
			}
		}
	}
	return []interface{}{
		models.TypeLabel(q.Type), q.Stem, options[0], options[1], options[2], options[3],
		answer, q.Analysis, models.DiffLabel(q.Difficulty), q.Category,
	}
}
