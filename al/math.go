package al

// 数论相关

// 最大公约数
func Gcd(a, b int) int {
	if b == 0 {
		return a
	}
	return Gcd(b, a%b)
}

// 最小公倍数
func Lcm(a, b int) int {
	return a * b / Gcd(a, b)
}

// 快速幂
func Pow(x, n int) int {
	if n == 0 {
		return 1
	}
	if n == 1 {
		return x
	}
	if n&1 == 0 {
		return Pow(x*x, n/2)
	}
	return x * Pow(x*x, n/2)
}

// 快速幂取模
func PowMod(x, n, mod int) int {
	if n == 0 {
		return 1
	}
	if n == 1 {
		return x % mod
	}
	if n&1 == 0 {
		return PowMod((x*x)%mod, n/2, mod)
	}
	return (x * PowMod((x*x)%mod, n/2, mod)) % mod
}
