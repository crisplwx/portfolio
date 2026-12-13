// check.ts：与 check.mjs 同一套逻辑的 TypeScript 版本。
// 编译：tsc --target ES2020 --module ES2020 check.ts
// 说明：类型把「规约检查的结果」约束成可 Review 的结构，便于在 Review AI 生成代码时
//      直接看出返回值的形状，而不是靠运行时猜。

export type IssueKind = 'missing-test' | 'duplicate-inv' | 'duplicate-test' | 'malformed';

export interface Issue {
  kind: IssueKind;
  line: number;
  text: string;
}

const INV_RE = /^INV-([A-Za-z0-9]+):\s*(.+)$/;
const TEST_RE = /^TEST-([A-Za-z0-9]+):\s*(.+)$/;

export function checkSpec(text: string): Issue[] {
  const issues: Issue[] = [];
  const invIDs = new Map<string, number>();
  const testIDs = new Set<string>();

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

  [...invIDs]
    .sort(([a], [b]) => a.localeCompare(b))
    .forEach(([id, line]) => {
      if (!testIDs.has(id)) issues.push({ kind: 'missing-test', line, text: id });
    });

  return issues;
}
