package models

import "testing"

func TestNormalizeAnswer(t *testing.T) {
	got := NormalizeAnswer(TypeMultiple, []string{" C ", "A.", "C"})
	want := []string{"A", "C"}
	if len(got) != len(want) {
		t.Fatalf("去重/排序失败: %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("第 %d 项 = %s, 期望 %s", i, got[i], want[i])
		}
	}
	if got := NormalizeAnswer(TypeJudge, []string{"对"}); len(got) != 1 || got[0] != "正确" {
		t.Fatalf("判断题归一化失败: %v", got)
	}
}

func TestCheckAnswer(t *testing.T) {
	cases := []struct {
		name string
		q    Question
		user []string
		want bool
	}{
		{"单选正确", Question{Type: TypeSingle, Answer: []string{"B"}}, []string{"B"}, true},
		{"单选错误", Question{Type: TypeSingle, Answer: []string{"B"}}, []string{"C"}, false},
		{"多选乱序正确", Question{Type: TypeMultiple, Answer: []string{"A", "C"}}, []string{"C", "A"}, true},
		{"多选漏选错误", Question{Type: TypeMultiple, Answer: []string{"A", "C"}}, []string{"A"}, false},
		{"判断同义词正确", Question{Type: TypeJudge, Answer: []string{"正确"}}, []string{"对"}, true},
		{"判断错误", Question{Type: TypeJudge, Answer: []string{"正确"}}, []string{"错误"}, false},
		{"填空同义词正确", Question{Type: TypeBlank, Answer: []string{"北京/北京市", "中国"}}, []string{"北京市", "中国"}, true},
		{"填空数量不符", Question{Type: TypeBlank, Answer: []string{"北京", "中国"}}, []string{"北京"}, false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := CheckAnswer(tt.q, tt.user)
			if got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseLabel(t *testing.T) {
	if ParseType("单选题") != TypeSingle || ParseDifficulty("中等") != DiffMedium {
		t.Fatal("中文标签解析失败")
	}
	if TypeLabel(TypeBlank) != "填空题" || DiffLabel(DiffHard) != "困难" {
		t.Fatal("标签显示失败")
	}
}
