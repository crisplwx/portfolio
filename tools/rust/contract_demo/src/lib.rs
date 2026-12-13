//! 契约测试 / property-based test 起步（无外部依赖，cargo test 可直接运行）。
//!
//! 形式化验证里最核心的两件事：把「前置条件、后置条件、不变式」写清楚，
//! 再用大量输入去检验它们。这里用 Rust 标准库手写确定性伪随机输入来演练，
//! 与 Verus 的 requires / ensures 是同一套思路，只是不依赖验证器环境。

/// 计算 n/d 并裁剪到 [0, 1]。
///
/// 前置条件：d > 0，且 n、d 均为有限值、n >= 0。
/// 后置条件：返回值落在 [0.0, 1.0]；n == 0 时为 0.0；n >= d 时为 1.0。
/// 不变式：分母固定时，函数对 n 单调不减。
pub fn clamp_ratio(n: f64, d: f64) -> Result<f64, &'static str> {
    if !n.is_finite() || !d.is_finite() {
        return Err("输入必须为有限值");
    }
    if n < 0.0 {
        return Err("分子不能为负");
    }
    if d <= 0.0 {
        return Err("分母必须为正");
    }
    let r = n / d;
    Ok(if r < 0.0 { 0.0 } else if r > 1.0 { 1.0 } else { r })
}

/// 确定性线性同余伪随机数，保证测试可复现（固定种子即可重跑同一组输入）。
struct Lcg(u64);
impl Lcg {
    fn next_f64(&mut self) -> f64 {
        self.0 = self.0.wrapping_mul(6364136223846793005).wrapping_add(1);
        ((self.0 >> 11) as f64) / ((1u64 << 53) as f64)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn rejects_invalid_preconditions() {
        assert!(clamp_ratio(f64::NAN, 1.0).is_err());
        assert!(clamp_ratio(1.0, f64::INFINITY).is_err());
        assert!(clamp_ratio(-1.0, 1.0).is_err());
        assert!(clamp_ratio(1.0, 0.0).is_err());
        assert!(clamp_ratio(1.0, -2.0).is_err());
    }

    #[test]
    fn boundary_values() {
        assert_eq!(clamp_ratio(0.0, 10.0).unwrap(), 0.0);
        assert_eq!(clamp_ratio(10.0, 10.0).unwrap(), 1.0);
        assert_eq!(clamp_ratio(99.0, 10.0).unwrap(), 1.0);
        assert_eq!(clamp_ratio(2.5, 10.0).unwrap(), 0.25);
    }

    /// 手写 property-based test：2000 组伪随机输入，逐一检验三条性质。
    #[test]
    fn property_postcondition_and_monotonicity() {
        let mut rng = Lcg(20261213);
        for _ in 0..2000 {
            let d = rng.next_f64() * 100.0 + 0.001; // 恒为正
            let n = rng.next_f64() * 200.0;
            let n2 = n + rng.next_f64() * 50.0;

            let r = clamp_ratio(n, d).unwrap();
            let r2 = clamp_ratio(n2, d).unwrap();

            // 性质 1：后置条件，结果落在 [0, 1]
            assert!((0.0..=1.0).contains(&r), "越界: n={n} d={d} r={r}");
            // 性质 2：单调性
            assert!(r <= r2, "单调性被破坏: {n} -> {r}, {n2} -> {r2}");
            // 性质 3：n >= d 时必为 1
            if n >= d {
                assert_eq!(r, 1.0);
            }
        }
    }
}
