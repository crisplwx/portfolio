package main

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

// 表驱动测试：每个用例给出规约文本与期望的问题类别集合。
// 这些用例正是 Review AI 生成代码时补上的兜底用例，见 engineering.html 的 diff 说明。
func TestCheckSpec(t *testing.T) {
	cases := []struct {
		name string
		spec string
		want []string
	}{
		{
			name: "全部规约都有测试引用",
			spec: "INV-001: 结果落在 [0,1]\nTEST-001: TestClampRatio\nINV-002: 分母必须为正\nTEST-002: TestPositiveDenominator\n",
			want: []string{},
		},
		{
			name: "注释里的 INV 不能被当成规约",
			spec: "# INV-999: 这只是文档示例\nINV-001: 结果落在 [0,1]\nTEST-001: TestClampRatio\n",
			want: []string{},
		},
		{
			name: "缺少测试引用",
			spec: "INV-001: 结果落在 [0,1]\nINV-002: 分母必须为正\nTEST-001: TestClampRatio\n",
			want: []string{"missing-test"},
		},
		{
			name: "ID 大小写归一后仍需唯一",
			spec: "INV-AB1: 甲\nINV-ab1: 乙\nTEST-AB1: TestA\nTEST-ab1: TestB\n",
			want: []string{"duplicate-inv", "duplicate-test"},
		},
		{
			name: "伪规约行被标为格式问题",
			spec: "这里提到 INV-001 但不是规约行\n",
			want: []string{"malformed"},
		},
		{
			name: "空清单不报错",
			spec: "# 暂无规约\n\n",
			want: []string{},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := kinds(CheckSpec(c.spec))
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("期望 %v，实际 %v", c.want, got)
			}
		})
	}
}

// kinds 提取问题类别并排序，避免测试依赖 map 遍历顺序。
func kinds(issues []Issue) []string {
	out := make([]string, 0, len(issues))
	for _, it := range issues {
		out = append(out, it.Kind)
	}
	sort.Strings(out)
	return out
}

func TestCheckSpec_ReportsLineNumber(t *testing.T) {
	spec := strings.Join([]string{
		"# 头部注释",
		"INV-001: 结果落在 [0,1]",
		"INV-002: 分母必须为正",
		"TEST-001: TestClampRatio",
	}, "\n")
	for _, it := range CheckSpec(spec) {
		if it.Kind == "missing-test" && (it.Line != 3 || it.Text != "002") {
			t.Fatalf("缺失项定位错误：%+v", it)
		}
	}
}
