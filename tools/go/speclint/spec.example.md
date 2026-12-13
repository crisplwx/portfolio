# speclint 规约清单示例：通过
# 每行一条不变式 INV-<id>，必须有同 ID 的 TEST-<id> 说明对应测试。

INV-001: clamp_ratio 的结果始终落在 [0, 1]
TEST-001: TestClampRatioProperty

INV-002: 分母必须为正且为有限值，否则返回错误
TEST-002: TestRejectsInvalidDenominator

INV-003: 分子单调不减时结果单调不减
TEST-003: TestMonotonicity
