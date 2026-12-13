# 小工具上手笔记

三个最小、可运行、带测试用例的小工具，都围绕同一套规约清单检查逻辑。
不依赖任何第三方包；Go 与 Rust 需要对应工具链，Web 版只需 Node 18+ 或任意现代浏览器。

## 目录

```
tools/
├── README.md                     本上手笔记
├── index.html                    可在浏览器直接点开的说明页
├── go/speclint/                  Go：规约清单检查工具
│   ├── main.go                   CheckSpec 核心逻辑 + CLI
│   ├── main_test.go              表驱动测试（6 组用例 + 行号断言）
│   ├── spec.example.md           全部通过的规约清单
│   └── spec.bad.md               故意留错的清单（演示检出）
├── rust/contract_demo/           Rust：契约 / property-based 测试起步
│   ├── Cargo.toml                零依赖
│   └── src/lib.rs                clamp_ratio + 3 组测试（含 2000 组伪随机输入）
└── web/                          Web / TS：同一逻辑的另一实现
    ├── check.mjs                 ES Module 版 + CLI
    ├── check.test.mjs            6 个 node:test 用例
    ├── check.ts                  TypeScript 版（带 Issue 类型约束）
    └── panel.html                浏览器直接打开的可交互面板
```

## 运行

```bash
# Go：标准工具链即可，无需 go.mod 以外的依赖
cd go/speclint
go test ./...
go run . spec.example.md     # OK: 所有规约均有对应测试引用
go run . spec.bad.md         # 退出码 1，打印 missing-test 与 malformed

# Rust：零依赖，离线可跑
cd rust/contract_demo
cargo test

# Web：Node 内置 test runner
cd web
node --test check.test.mjs
node check.mjs ../go/speclint/spec.bad.md
# 或者直接双击 panel.html，粘贴规约清单后点「运行检查」
```

规约清单格式（`#` 开头为注释）：`INV-<id>: 不变式描述`，每条必须有同 ID 的 `TEST-<id>: 测试名`。
检查器会报出 `missing-test`、`duplicate-inv`、`duplicate-test`、`malformed` 四类问题并给出行号。

## 啃文档做验证：一个最小闭环

1. **读英文文档**：从 Rust Book 的测试 / 契约式设计章节与 Verus 规约语法（`requires`、`ensures`、
   `invariant`）入手。先明确「前置条件、后置条件、不变式」这三个词各自约束的是什么。
2. **跑通最小 spec 例子**：验证器环境暂未安装，因此先用不依赖外部 crate 的 Rust 契约测试复现同一套思路——
   `clamp_ratio` 写清楚前置（分母为正、输入有限、分子非负）、后置（结果落在 `[0,1]`）与单调性不变式，
   再用确定性 LCG 生成 2000 组输入做 property-based 检验；`cargo test` 即为可复现的最小闭环。
3. **写成上手笔记**：结论与踩坑记在下面，代码与测试就是笔记的可执行附件。

**踩坑记录**

- 浮点比较不能直接 `==`，边界要用 `(0.0..=1.0).contains(&r)` 做区间判断。
- 伪随机必须固定种子，否则失败用例无法复现；用标准库手写 LCG 比引入 proptest 更轻，也更容易 Review。
- 契约的「前置条件」要显式返回 `Err` 而不是让它悄悄产生 NaN，否则后置条件检验会被污染。
- 下一步：装好 Verus 环境后，把 `clamp_ratio` 改写成带 `requires / ensures` 的最小 spec，
  对比「运行时测试」与「静态验证」各自能兜住什么。

## Review AI 生成代码：一次真实驳回记录

初版 `CheckSpec` 由 AI 生成，用 `strings.Contains(line, "INV")` 收集规约，能跑通最简单样例，
但有三个问题：**把 `# INV-999: 文档示例` 这类注释也算成规约**；
**没有校验 ID 唯一性，大小写不同的同一个 ID 会漏过**；
**含关键字却格式不对的伪规约行被静默忽略**（AI 幻觉最常出现在这里）。

驳回后改写为：先跳过注释与空行、用严格前缀正则解析、ID 统一大写进 map 去重、
剩余含关键字的行一律标 `malformed`，并补上针对性测试用例。
下面这段 diff 与 `main_test.go` / `check.test.mjs` 的用例一一对应，工程与 AI 协作页也做了同样展示。

```diff
- if strings.Contains(line, "INV") {
-     invIDs = append(invIDs, line)          // 注释行、伪规约行都会被算进来
- }
+ if line == "" || strings.HasPrefix(line, "#") {
+     continue                               // 注释/空行不参与
+ }
+ if m := invRe.FindStringSubmatch(line); m != nil {
+     id := strings.ToUpper(m[1])
+     if invIDs[id] { issues = append(issues, Issue{"duplicate-inv", lineNo, id}) }
+     invIDs[id] = true
+     continue
+ }
+ if strings.Contains(line, "INV-") || strings.Contains(line, "TEST-") {
+     issues = append(issues, Issue{"malformed", lineNo, line})   // 兜住 AI 幻觉
+ }
```

对应兜底用例：`注释里的 INV 不能被当成规约`、`ID 大小写归一后仍需唯一`、
`伪规约行被标为格式问题`、`缺少测试引用时能定位到行号`。
思路是：**先写测试把 AI 可能写错的地方钉死，再接受它的输出**，而不是盲目接受。
