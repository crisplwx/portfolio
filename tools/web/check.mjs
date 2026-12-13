// check.mjs：speclint 的 Web / ES Module 版本，与 Go 版同一套规约检查逻辑。
// 运行测试：node --test check.test.mjs
// 不依赖任何第三方包，Node 18+ 自带 test runner 即可。

const INV_RE = /^INV-([A-Za-z0-9]+):\s*(.+)$/;
const TEST_RE = /^TEST-([A-Za-z0-9]+):\s*(.+)$/;

/**
 * 校验规约清单文本，返回问题列表 [{ kind, line, text }]。
 * 注释行（# 开头）与空行不参与，避免文档示例被误判为规约。
 */
export function checkSpec(text) {
  const issues = [];
  const invIDs = new Map(); // id -> 首次出现的行号
  const testIDs = new Set();

  text.split(/\r?\n/).forEach((raw, i) => {
    const line = raw.trim();
    const lineNo = i + 1;
    if (line === '' || line.startsWith('#')) return;

    const inv = INV_RE.exec(line);
    if (inv) {
      const id = inv[1].toUpperCase();
      if (invIDs.has(id)) issues.push({ kind: 'duplicate-inv', line: lineNo, text: id });
      else invIDs.set(id, lineNo);
      return;
    }

    const tst = TEST_RE.exec(line);
    if (tst) {
      const id = tst[1].toUpperCase();
      if (testIDs.has(id)) issues.push({ kind: 'duplicate-test', line: lineNo, text: id });
      else testIDs.add(id);
      return;
    }

    if (line.includes('INV-') || line.includes('TEST-')) {
      issues.push({ kind: 'malformed', line: lineNo, text: line });
    }
  });

  for (const [id, line] of [...invIDs].sort(([a], [b]) => a.localeCompare(b))) {
    if (!testIDs.has(id)) issues.push({ kind: 'missing-test', line, text: id });
  }
  return issues;
}

// 命令行直接调用：node check.mjs ../go/speclint/spec.example.md
// 用 pathToFileURL 比较，兼容 Windows 盘符路径与空格路径。
const { pathToFileURL } = await import('node:url');
if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const { readFileSync } = await import('node:fs');
  const file = process.argv[2];
  if (!file) {
    console.error('usage: node check.mjs <spec-file>');
    process.exit(2);
  }
  const issues = checkSpec(readFileSync(file, 'utf8'));
  if (issues.length === 0) {
    console.log('OK: 所有规约均有对应测试引用');
  } else {
    for (const it of issues) console.log(`${it.kind.padEnd(14)} line ${it.line}: ${it.text}`);
    process.exitCode = 1;
  }
}
