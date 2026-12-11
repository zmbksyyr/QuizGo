package excel

import (
	"bytes"
	"testing"

	"exam-system/internal/models"

	"github.com/xuri/excelize/v2"
)

func buildXLSX(t *testing.T, rows [][]string) []byte {
	t.Helper()
	f := excelize.NewFile()
	f.SetSheetName("Sheet1", sheetName)
	for i, row := range rows {
		cell, err := excelize.CoordinatesToCellName(1, i+1)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.SetSheetRow(sheetName, cell, &row); err != nil {
			t.Fatal(err)
		}
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestBuildTemplate(t *testing.T) {
	data, err := BuildTemplate()
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sheets := f.GetSheetList()
	if len(sheets) != 2 || sheets[0] != "题目" || sheets[1] != "填写说明" {
		t.Fatalf("模板工作表异常: %v", sheets)
	}
	rows, err := f.GetRows("题目")
	if err != nil || len(rows) == 0 || len(rows[0]) != len(Headers) {
		t.Fatalf("表头异常: %v %v", rows, err)
	}
}

func TestParseImportValid(t *testing.T) {
	rows := [][]string{
		Headers,
		{"单选题", "Go 的关键字？", "go", "defer", "chan", "sync", "A", "解析", "简单", "Go语言"},
		{"多选题", "SQLite 的特点？", "嵌入式", "零配置", "独立进程", "单文件", "A,C", "", "中等", "数据库"},
		{"判断题", "WAL 模式读写互斥", "", "", "", "", "错误", "", "中等", "数据库"},
		{"填空题", "HTTP 200 表示____，404 表示____", "", "", "", "", "成功/OK|未找到", "", "简单", "网络基础"},
	}
	questions, errs, err := ParseImport(bytes.NewReader(buildXLSX(t, rows)))
	if err != nil {
		t.Fatal(err)
	}
	if len(errs) != 0 {
		t.Fatalf("意外错误: %v", errs)
	}
	if len(questions) != 4 {
		t.Fatalf("导入数量 = %d, 期望 4", len(questions))
	}
	if questions[0].Type != models.TypeSingle || questions[0].Answer[0] != "A" {
		t.Fatalf("单选解析错误: %+v", questions[0])
	}
	if len(questions[1].Answer) != 2 || questions[1].Answer[1] != "C" {
		t.Fatalf("多选解析错误: %+v", questions[1])
	}
	if questions[2].Answer[0] != "错误" {
		t.Fatalf("判断解析错误: %+v", questions[2])
	}
	if len(questions[3].Answer) != 2 || questions[3].Answer[0] != "成功/OK" {
		t.Fatalf("填空解析错误: %+v", questions[3])
	}
}

func TestParseImportReportsRows(t *testing.T) {
	rows := [][]string{
		Headers,
		{"单选题", "题目一", "A1", "B1", "C1", "D1", "E", "", "简单", "分类"}, // 答案超出选项
		{"多选题", "题目二", "A1", "B1", "C1", "D1", "A", "", "简单", "分类"}, // 多选只有一个答案
		{"判断题", "题目三", "", "", "", "", "可能", "", "困难", "分类"},       // 非法判断答案
	}
	questions, errs, err := ParseImport(bytes.NewReader(buildXLSX(t, rows)))
	if err != nil {
		t.Fatal(err)
	}
	if len(questions) != 0 || len(errs) != 3 {
		t.Fatalf("期望 3 条错误且不产出题目, 得到 %d 题 / %d 错", len(questions), len(errs))
	}
	for i, e := range errs {
		if e.Row != i+2 {
			t.Fatalf("错误行号 = %d, 期望 %d", e.Row, i+2)
		}
	}
}

func TestExportQuestions(t *testing.T) {
	qs := []models.Question{{
		Type: models.TypeMultiple, Stem: "测试题", Options: []string{"一", "二", "三", "四"},
		Answer: []string{"A", "B"}, Analysis: "说明", Difficulty: models.DiffHard, Category: "测试",
	}}
	data, err := ExportQuestions(qs)
	if err != nil {
		t.Fatal(err)
	}
	parsed, errs, err := ParseImport(bytes.NewReader(data))
	if err != nil || len(errs) != 0 || len(parsed) != 1 {
		t.Fatalf("导出后再导入失败: %v %v %v", err, errs, parsed)
	}
}
