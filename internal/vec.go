// This file is part of a Go port of bevy_mikktspace
// (https://github.com/bevyengine/bevy_mikktspace), which is a Rust
// reimplementation of https://github.com/mmikk/MikkTSpace. It is an altered
// version of the original. The copyright notice below reflects that history,
// and should not be removed.
//
// Copyright (C) 2011 by Morten S. Mikkelsen
//
// This software is provided 'as-is', without any express or implied
// warranty.  In no event will the authors be held liable for any damages
// arising from the use of this software.
//
// Permission is granted to anyone to use this software for any purpose,
// including commercial applications, and to alter it and redistribute it
// freely, subject to the following restrictions:
//
// 1. The origin of this software must not be misrepresented; you must not
//    claim that you wrote the original software. If you use this software
//    in a product, an acknowledgment in the product documentation would be
//    appreciated but is not required.
// 2. Altered source versions must be plainly marked as such, and must not be
//    misrepresented as being the original software.
// 3. This notice may not be removed or altered from any source distribution.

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
