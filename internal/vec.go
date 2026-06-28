package internal

type Vec2 = [2]float32

type Vec3 = [3]float32

type Vec4 = [4]float32

func dot(lhs, rhs Vec3) float32 {
	return float32(lhs[0]*rhs[0]) + float32(lhs[1]*rhs[1]) + float32(lhs[2]*rhs[2])
}

func mul(lhs Vec3, rhs float32) Vec3 {
	return Vec3{lhs[0] * rhs, lhs[1] * rhs, lhs[2] * rhs}
}

func add(lhs, rhs Vec3) Vec3 {
	return Vec3{lhs[0] + rhs[0], lhs[1] + rhs[1], lhs[2] + rhs[2]}
}

func sub(lhs, rhs Vec3) Vec3 {
	return Vec3{lhs[0] - rhs[0], lhs[1] - rhs[1], lhs[2] - rhs[2]}
}

func normalizedOrZero(v Vec3) Vec3 {
	if notZero(v[0]) || notZero(v[1]) || notZero(v[2]) {
		v = mul(v, 1.0/length(v))
	}
	return v
}

func length(v Vec3) float32 {
	return sqrt(lengthSqr(v))
}

func lengthSqr(v Vec3) float32 {
	return dot(v, v)
}
