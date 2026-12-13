# 杭子钰 · 作品集

静态个人作品集：纯 HTML/CSS，无构建步骤，双击 `index.html` 即可浏览。附带三份可运行、带测试的最小工具（Go / Rust / Web）和 PDF 简历。

- 在线预览：<https://crisplwx.github.io/portfolio/>
- 仓库地址：<https://github.com/crisplwx/portfolio>

## 页面

| 文件 | 内容 |
| --- | --- |
| `index.html` | 首页：成果概览与四个方向入口 |
| `engineering.html` | 工程与 AI 协作：AI 生成代码的评审与驳回、小工具、实验室算力反馈 |
| `llm.html` | 算法与模型：舌诊多任务分类、CT-MR 配准、NIPT 检测时点建模 |
| `dev.html` | 系统与开发：Android 痤疮检测、Qt/Linux TCP 通信程序 |
| `ops.html` | 内部工具使用反馈：GPU 工作站 / AutoDL / 昇腾 CANN |
| `papers.html` | 研究与论文 |

## 简历

[`杭子钰-简历-形式化验证.pdf`](杭子钰-简历-形式化验证.pdf) —— 求职意向：形式化验证与工具研发 · 远程科研实习（AI 辅助工具开发方向）。共 2 页，GitHub 上可直接预览或下载。

## 目录结构

```
.
├── index.html / engineering.html / llm.html / dev.html / ops.html / papers.html
├── 杭子钰-简历-形式化验证.pdf      PDF 简历（2 页）
├── assets/style.css
├── images/                        页面配图
└── tools/                         同一套「规约清单检查」逻辑的三份最小实现
    ├── index.html                 工具说明页
    ├── README.md                  上手笔记与 AI 代码驳回记录
    ├── go/speclint/               CheckSpec + CLI，表驱动测试
    ├── rust/contract_demo/        契约 / property 测试，零依赖
    └── web/                       check.mjs / check.ts / panel.html
```

## 运行小工具

```bash
# Go：表驱动测试 + 两条示例清单
cd tools/go/speclint
go test ./...
go run . spec.example.md     # OK
go run . spec.bad.md         # 退出码 1，打印 missing-test / malformed

# Rust：零依赖，离线可跑
cd tools/rust/contract_demo
cargo test

# Web：Node 18+ 内置 test runner
cd tools/web
node --test check.test.mjs
node check.mjs ../go/speclint/spec.bad.md
```

`tools/web/panel.html` 双击即可打开，粘贴 `INV-` / `TEST-` 清单在线检查。

## 说明

- 页面样式全部在 `assets/style.css`，断网也能正常显示（Tailwind CDN 仅为可选增强）。
- 配图均为实际项目截图或架构图，放在 `images/` 下按相对路径引用；没有素材的位置不放占位框。
- 联系方式见页面页脚与简历首页。