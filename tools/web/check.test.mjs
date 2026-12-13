// node --test check.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { checkSpec } from './check.mjs';

const kinds = (issues) => issues.map((i) => i.kind).sort();

test('全部规约都有测试引用', () => {
  const spec = 'INV-001: 结果落在 [0,1]\nTEST-001: TestClampRatio\nINV-002: 分母为正\nTEST-002: TestPositive\n';
  assert.deepEqual(checkSpec(spec), []);
});

test('注释里的 INV 不能被当成规约', () => {
  const spec = '# INV-999: 只是文档示例\nINV-001: 结果落在 [0,1]\nTEST-001: TestClampRatio\n';
  assert.deepEqual(checkSpec(spec), []);
});

test('缺少测试引用时能定位到行号', () => {
  const spec = '# 头\nINV-001: 甲\nTEST-001: T1\nINV-002: 乙\n';
  const issues = checkSpec(spec);
  assert.deepEqual(kinds(issues), ['missing-test']);
  assert.equal(issues[0].line, 4);
  assert.equal(issues[0].text, '002');
});

test('ID 大小写归一后仍需唯一', () => {
  const spec = 'INV-AB1: 甲\nINV-ab1: 乙\nTEST-AB1: A\nTEST-ab1: B\n';
  assert.deepEqual(kinds(checkSpec(spec)), ['duplicate-inv', 'duplicate-test']);
});

test('伪规约行被标为格式问题', () => {
  const spec = '这里提到 INV-001 但不是规约行\n';
  assert.deepEqual(kinds(checkSpec(spec)), ['malformed']);
});

test('空清单不报错，且 Windows 换行可解析', () => {
  assert.deepEqual(checkSpec('# 暂无规约\r\n\r\n'), []);
});
