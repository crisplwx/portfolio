# speclint 规约清单示例：故意留两处问题，用于演示工具能抓出来
# 1) INV-002 没有对应的 TEST-002；2) 一行伪规约格式不对。

INV-001: clamp_ratio 的结果始终落在 [0, 1]
TEST-001: TestClampRatioProperty

INV-002: 分母必须为正且为有限值，否则返回错误

AI 生成了一行 INV-003 但没写成规约格式
