// speclint：最小规约清单检查工具。
//
// 用途：把「英文文档 / spec 里写下的不变式」变成可执行的检查。
// 规约文件每行一条，格式如下（# 开头为注释）：
//
//	INV-001: 结果必须落在 [0, 1]
//	TEST-001: TestClampRatioProperty
//
// 检查规则：
//  1. 每条 INV 必须有同 ID 的 TEST 引用（missing-test）；
//  2. INV / TEST 的 ID 不允许重复（duplicate-inv / duplicate-test）；
//  3. 出现关键字却不符合严格前缀格式的行视为格式问题（malformed）。
//
// 运行：go run . spec.example.md     （通过）
//
//	go run . spec.bad.md         （退出码 1，打印问题）
//	go test ./...                （运行测试）
package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

// Issue 描述规约清单里的一处问题。
type Issue struct {
	Kind string // 问题类别
	Line int    // 行号，从 1 开始
	Text string // 相关 ID 或原始行
}

var (
	invRe  = regexp.MustCompile(`^INV-([A-Za-z0-9]+):\s*(.+)$`)
	testRe = regexp.MustCompile(`^TEST-([A-Za-z0-9]+):\s*(.+)$`)
)

// CheckSpec 是工具的核心逻辑，独立于文件 IO，便于表驱动测试。
// 注意：注释行必须先被跳过，否则 "# INV-xxx" 这类说明文字会被误判为规约。
func CheckSpec(text string) []Issue {
	var issues []Issue
	invIDs := make(map[string]bool)
	testIDs := make(map[string]bool)
	invLine := make(map[string]int)

	scanner := bufio.NewScanner(strings.NewReader(text))
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if m := invRe.FindStringSubmatch(line); m != nil {
			id := strings.ToUpper(m[1])
			if invIDs[id] {
				issues = append(issues, Issue{Kind: "duplicate-inv", Line: lineNo, Text: id})
			}
			invIDs[id] = true
			if _, seen := invLine[id]; !seen {
				invLine[id] = lineNo
			}
			continue
		}
		if m := testRe.FindStringSubmatch(line); m != nil {
			id := strings.ToUpper(m[1])
			if testIDs[id] {
				issues = append(issues, Issue{Kind: "duplicate-test", Line: lineNo, Text: id})
			}
			testIDs[id] = true
			continue
		}
		// 含关键字但格式不对：可能是 AI 生成的伪规约行，需要人工 Review。
		if strings.Contains(line, "INV-") || strings.Contains(line, "TEST-") {
			issues = append(issues, Issue{Kind: "malformed", Line: lineNo, Text: line})
		}
	}

	missing := make([]string, 0)
	for id := range invIDs {
		if !testIDs[id] {
			missing = append(missing, id)
		}
	}
	sort.Strings(missing)
	for _, id := range missing {
		issues = append(issues, Issue{Kind: "missing-test", Line: invLine[id], Text: id})
	}
	return issues
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: speclint <spec-file>")
		os.Exit(2)
	}
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	issues := CheckSpec(string(b))
	if len(issues) == 0 {
		fmt.Println("OK: 所有规约均有对应测试引用")
		return
	}
	for _, it := range issues {
		fmt.Printf("%-14s line %d: %s\n", it.Kind, it.Line, it.Text)
	}
	os.Exit(1)
}
