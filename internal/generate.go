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

import (
	"slices"
	"sort"
)

// This file is a Go port of `bevy_mikktspace/src/mikktspace.rs` (1.0.0), using
// the behavior of the optional corrected-edge-sorting and
// corrected-vertex-welding features (upstream defaults to the legacy C variants).

// GenerateTangents generates tangent spaces for the provided geometry with the
// grouping threshold disabled.
func GenerateTangents(ctx Geometry) {
	GenerateTangentsWithThreshold(ctx, -1)
}

// GenerateTangentsWithThreshold generates tangent spaces for the provided
// geometry using a linear threshold for vertex grouping.
func GenerateTangentsWithThreshold(ctx Geometry, threshold float32) {
	facesTotal := int(ctx.NumFaces())
	tangentSpaces := generateTangentSpace(ctx, threshold)

	idx := 0
	for f := range facesTotal {
		verts := int(ctx.NumVerticesOfFace(Face(f)))
		if verts == 3 || verts == 4 {
			for v := range verts {
				ot := tangentSpaces[idx]
				idx++
				if ot.set {
					ctx.SetTangent(NewFaceVertex(Face(f), Vertex(v)), ot.space.toPublic(), true)
				} else {
					ctx.SetTangent(NewFaceVertex(Face(f), Vertex(v)), defaultTangentSpace(), false)
				}
			}
		}
	}
}

// rawTangentSpace mirrors `RawTangentSpace`.
type rawTangentSpace struct {
	s          Vec3
	t          Vec3
	sMagnitude float32
	tMagnitude float32
}

func (a rawTangentSpace) equal(b rawTangentSpace) bool {
	return a.s == b.s && a.t == b.t && a.sMagnitude == b.sMagnitude && a.tMagnitude == b.tMagnitude
}

func (a rawTangentSpace) combine(b rawTangentSpace) rawTangentSpace {
	// This guard is important. Due to floating point precision, averaging when
	// a == b would cause a slight difference which results in tangent space
	// splits later on.
	if a.equal(b) {
		return a
	}
	return rawTangentSpace{
		sMagnitude: 0.5 * (a.sMagnitude + b.sMagnitude),
		tMagnitude: 0.5 * (a.tMagnitude + b.tMagnitude),
		s:          normalizedOrZero(add(a.s, b.s)),
		t:          normalizedOrZero(add(a.t, b.t)),
	}
}

// tangentSpace mirrors the internal `TangentSpace`.
type tangentSpace struct {
	value                 rawTangentSpace
	isCombined            bool
	orientationPreserving bool
}

func (t tangentSpace) toPublic() TangentSpace {
	return TangentSpace{
		Tangent:                 t.value.s,
		BiTangent:               t.value.t,
		MagS:                    t.value.sMagnitude,
		MagT:                    t.value.tMagnitude,
		IsOrientationPreserving: t.orientationPreserving,
	}
}

// optTangentSpace models `Option<TangentSpace>`.
type optTangentSpace struct {
	space tangentSpace
	set   bool
}

// triangleInfo mirrors `TriangleInfo`.
type triangleInfo struct {
	faceNeighbors                 [3]OptionInt
	assignedGroup                 [3]OptionInt
	tangent                       rawTangentSpace
	originalFaceIndex             Face
	tangentSpacesOffset           uint32
	missingVertex                 OptionInt // OptionNone, or 0..=3
	isDegenerate                  bool
	quadWithOneDegenerateTriangle bool
	groupWithAny                  bool
	orientationPreserving         bool
}

func (t *triangleInfo) vertexIndices() [3]Vertex {
	switch t.missingVertex {
	case OptionNone, OptionInt(3):
		return [3]Vertex{0, 1, 2}
	case OptionInt(0):
		return [3]Vertex{1, 2, 3}
	case OptionInt(1):
		return [3]Vertex{0, 2, 3}
	case OptionInt(2):
		return [3]Vertex{0, 1, 3}
	}
	panic("unreachable")
}

type group struct {
	id                    int
	faceIndices           []Face
	vertexRepresentative  FaceVertex
	orientationPreserving bool
}

// --- helpers for reading geometry ---

func posAt(ctx Geometry, face Face, vert Vertex) Vec3 {
	return ctx.Position(NewFaceVertex(face, vert))
}

func texAt(ctx Geometry, face Face, vert Vertex) Vec2 {
	return ctx.TexCoord(NewFaceVertex(face, vert))
}

// generateTangentSpace mirrors the orchestration of `generate_tangent_space`.
func generateTangentSpace(ctx Geometry, linearThreshold float32) []optTangentSpace {
	facesTotal := ctx.NumFaces()
	list := generateTriangleInfoList(ctx, facesTotal)

	// Partition by degeneracy, keeping the offset order stable within partitions.
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].isDegenerate != list[j].isDegenerate {
			return !list[i].isDegenerate && list[j].isDegenerate
		}
		return list[i].tangentSpacesOffset < list[j].tangentSpacesOffset
	})

	partition := 0
	for partition < len(list) && !list[partition].isDegenerate {
		partition++
	}
	good := list[:partition]
	degenerate := list[partition:]

	// Build the (yet unwelded) triangle vertex list, segregated good then
	// degenerate.
	tvl := make([]FaceVertex, 0, len(list)*3)
	appendVerts := func(infos []triangleInfo) {
		for i := range infos {
			for _, t := range infos[i].vertexIndices() {
				tvl = append(tvl, NewFaceVertex(Face(infos[i].originalFaceIndex), Vertex(t)))
			}
		}
	}
	appendVerts(good)
	appendVerts(degenerate)

	WeldVertices(ctx, tvl)

	return generateTangentSpaces(good, degenerate, tvl, linearThreshold, ctx)
}

// generateTriangleInfoList mirrors `generate_triangle_info_list`.
func generateTriangleInfoList(ctx Geometry, facesTotal uint32) []triangleInfo {
	var result []triangleInfo
	tangentSpaceOffset := uint32(0)

	for f := range Face(facesTotal) {
		verts := int(ctx.NumVerticesOfFace(f))
		if verts != 3 && verts != 4 {
			continue
		}

		offset := tangentSpaceOffset
		tangentSpaceOffset += uint32(verts)

		base := triangleInfo{
			faceNeighbors:       [3]OptionInt{OptionNone, OptionNone, OptionNone},
			assignedGroup:       [3]OptionInt{OptionNone, OptionNone, OptionNone},
			tangent:             rawTangentSpace{},
			originalFaceIndex:   f,
			tangentSpacesOffset: offset,
			missingVertex:       OptionNone,
		}

		var chunk [2]*triangleInfo

		if verts == 3 {
			c := base
			chunk[0] = &c
		} else {
			a := base
			b := base

			// Need an order independent way to evaluate tspace on quads. This is
			// done by splitting along the shortest diagonal.
			var tx [4]Vec2
			for i := range Vertex(4) {
				tx[i] = texAt(ctx, f, i)
			}
			d0 := [2]float32{tx[2][0] - tx[0][0], tx[2][1] - tx[0][1]}
			d1 := [2]float32{tx[3][0] - tx[1][0], tx[3][1] - tx[1][1]}
			l0 := float32(d0[0]*d0[0]) + float32(d0[1]*d0[1])
			l1 := float32(d1[0]*d1[0]) + float32(d1[1]*d1[1])

			var quadDiagonalIs02 bool
			if l0 < l1 {
				quadDiagonalIs02 = true
			} else if l0 > l1 {
				quadDiagonalIs02 = false
			} else {
				var p [4]Vec3
				for i := range Vertex(4) {
					p[i] = posAt(ctx, f, i)
				}
				da := lengthSqr(sub(p[2], p[0]))
				db := lengthSqr(sub(p[3], p[1]))
				quadDiagonalIs02 = db >= da
			}

			if quadDiagonalIs02 {
				a.missingVertex = OptionInt(3)
				b.missingVertex = OptionInt(1)
			} else {
				a.missingVertex = OptionInt(2)
				b.missingVertex = OptionInt(0)
			}

			chunk[0] = &a
			chunk[1] = &b
		}

		// Mark degenerate triangles.
		for _, face := range chunk {
			if face == nil {
				continue
			}
			vi := face.vertexIndices()
			var p [3]Vec3
			for k := range 3 {
				p[k] = posAt(ctx, face.originalFaceIndex, vi[k])
			}
			if p[0] == p[1] || p[1] == p[2] || p[2] == p[0] {
				face.isDegenerate = true
			}
		}

		// Mark quads with exactly one degenerate triangle.
		if chunk[0] != nil && chunk[1] != nil && chunk[0].isDegenerate != chunk[1].isDegenerate {
			chunk[0].quadWithOneDegenerateTriangle = true
			chunk[1].quadWithOneDegenerateTriangle = true
		}

		// Compute a first-order solution for the tangent.
		for _, face := range chunk {
			if face == nil || face.isDegenerate {
				continue
			}
			vi := face.vertexIndices()
			var v [3]Vec3
			var tx [3]Vec2
			for k := range 3 {
				v[k] = posAt(ctx, face.originalFaceIndex, vi[k])
				tx[k] = texAt(ctx, face.originalFaceIndex, vi[k])
			}

			dTx0 := [2]float32{tx[1][0] - tx[0][0], tx[1][1] - tx[0][1]}
			dTx1 := [2]float32{tx[2][0] - tx[0][0], tx[2][1] - tx[0][1]}
			dV0 := sub(v[1], v[0])
			dV1 := sub(v[2], v[0])

			signedAreaDouble := float32(dTx0[0]*dTx1[1]) - float32(dTx0[1]*dTx1[0])
			areaDouble := fabs(signedAreaDouble)

			sVec := sub(mul(dV0, dTx1[1]), mul(dV1, dTx0[1]))  // eq 18
			tVec := add(mul(dV0, -dTx1[0]), mul(dV1, dTx0[0])) // eq 19

			// Assumed bad.
			face.groupWithAny = true

			if signedAreaDouble > 0 {
				face.orientationPreserving = true
			}

			if !notZero(areaDouble) {
				continue
			}

			// Multiplying by `sign` ensures NaN byte compatibility with the C
			// implementation, compared to conditional negation.
			var sign float32 = -1
			if face.orientationPreserving {
				sign = 1
			}

			face.tangent = rawTangentSpace{
				s:          mul(normalizedOrZero(sVec), sign),
				t:          mul(normalizedOrZero(tVec), sign),
				sMagnitude: length(sVec) / areaDouble,
				tMagnitude: length(tVec) / areaDouble,
			}

			if notZero(face.tangent.sMagnitude) && notZero(face.tangent.tMagnitude) {
				// This is a good triangle.
				face.groupWithAny = false
			}
		}

		// Force otherwise healthy quads to a fixed orientation.
		if chunk[0] != nil && chunk[1] != nil {
			a := chunk[0]
			b := chunk[1]
			if !(a.isDegenerate || b.isDegenerate) && a.orientationPreserving != b.orientationPreserving {
				txAreaA := calculateTextureArea(ctx, a)
				txAreaB := calculateTextureArea(ctx, b)

				// Force match.
				if b.groupWithAny || txAreaA >= txAreaB {
					b.orientationPreserving = a.orientationPreserving
				} else {
					a.orientationPreserving = b.orientationPreserving
				}
			}
		}

		for _, face := range chunk {
			if face != nil {
				result = append(result, *face)
			}
		}
	}

	return result
}

// calculateTextureArea returns the texture area times 2.
func calculateTextureArea(ctx Geometry, info *triangleInfo) float32 {
	vi := info.vertexIndices()
	var tx [3]Vec2
	for k := range 3 {
		tx[k] = texAt(ctx, info.originalFaceIndex, vi[k])
	}
	dTx0 := [2]float32{tx[1][0] - tx[0][0], tx[1][1] - tx[0][1]}
	dTx1 := [2]float32{tx[2][0] - tx[0][0], tx[2][1] - tx[0][1]}
	signedAreaDouble := float32(dTx0[0]*dTx1[1]) - float32(dTx0[1]*dTx1[0])
	return fabs(signedAreaDouble)
}

// build4RuleGroups mirrors `build_4_rule_groups`.
func build4RuleGroups(infos []triangleInfo, vertices []FaceVertex) []group {
	tvl := vertices[:len(infos)*3]

	var groups []group
	nextID := 0

	for f := range infos {
		chunk := tvl[f*3 : f*3+3]
		for i := range 3 {
			info := &infos[f]
			if info.groupWithAny || info.assignedGroup[i] != OptionNone {
				continue
			}

			g := group{
				id:                    nextID,
				vertexRepresentative:  chunk[i],
				orientationPreserving: info.orientationPreserving,
				faceIndices:           []Face{Face(f)},
			}
			nextID++

			info.assignedGroup[i] = OptionInt(g.id)

			for _, t := range [2]int{2, 0} {
				neighbor := info.faceNeighbors[(i+t)%3]
				if neighbor != OptionNone {
					assignToGroupRecursive(tvl, infos, Face(neighbor.Get()), &g)
				}
			}

			groups = append(groups, g)
		}
	}

	return groups
}

func assignToGroupRecursive(tvl []FaceVertex, infos []triangleInfo, triangleIndex Face, g *group) bool {
	info := &infos[triangleIndex]

	// Track down vertex.
	chunk := tvl[triangleIndex*3 : triangleIndex*3+3]
	i := -1
	for k := range 3 {
		if chunk[k] == g.vertexRepresentative {
			i = k
			break
		}
	}

	// Early out.
	if info.assignedGroup[i] != OptionNone {
		return info.assignedGroup[i] == OptionInt(g.id)
	}

	if info.groupWithAny &&
		info.assignedGroup[0] == OptionNone &&
		info.assignedGroup[1] == OptionNone &&
		info.assignedGroup[2] == OptionNone {
		// First to group with a group-with-anything triangle determines its
		// orientation. This is the only existing order dependency in the code.
		info.orientationPreserving = false
		if g.orientationPreserving {
			info.orientationPreserving = true
		}
	}

	if info.orientationPreserving != g.orientationPreserving {
		return false
	}

	g.faceIndices = append(g.faceIndices, triangleIndex)
	info.assignedGroup[i] = OptionInt(g.id)

	for _, t := range [2]int{2, 0} {
		neighbor := info.faceNeighbors[(i+t)%3]
		if neighbor != OptionNone {
			assignToGroupRecursive(tvl, infos, Face(neighbor.Get()), g)
		}
	}

	return true
}

// generateTangentSpaces mirrors `generate_tangent_spaces`.
func generateTangentSpaces(
	good []triangleInfo,
	degenerate []triangleInfo,
	vertices []FaceVertex,
	linearThreshold float32,
	ctx Geometry,
) []optTangentSpace {
	total := 0
	for i := range good {
		e := int(good[i].tangentSpacesOffset) + int(ctx.NumVerticesOfFace(Face(good[i].originalFaceIndex)))
		if e > total {
			total = e
		}
	}
	for i := range degenerate {
		e := int(degenerate[i].tangentSpacesOffset) + int(ctx.NumVerticesOfFace(Face(degenerate[i].originalFaceIndex)))
		if e > total {
			total = e
		}
	}

	buildNeighbors(good, vertices)

	groups := build4RuleGroups(good, vertices)

	tangentSpaces := make([]optTangentSpace, total)
	if len(groups) == 0 {
		return tangentSpaces
	}

	var subGroupTangentSpaces []rawTangentSpace
	var unifiedSubGroups [][]Face

	for g := range groups {
		grp := &groups[g]
		subGroupTangentSpaces = subGroupTangentSpaces[:0]
		unifiedSubGroups = unifiedSubGroups[:0]

		for _, f := range grp.faceIndices {
			a := &good[f]

			index := OptionNone
			for k := range 3 {
				if a.assignedGroup[k] == OptionInt(grp.id) {
					index = OptionInt(k)
					break
				}
			}

			vertexIndex := vertices[f*3+Face(index.Get())]

			// Is normalized already.
			n := ctx.Normal(vertexIndex)

			// Project.
			sA := normalizedOrZero(sub(a.tangent.s, mul(n, dot(n, a.tangent.s))))
			tA := normalizedOrZero(sub(a.tangent.t, mul(n, dot(n, a.tangent.t))))

			var tmp []Face
			for _, ti := range grp.faceIndices {
				b := &good[ti]

				sB := normalizedOrZero(sub(b.tangent.s, mul(n, dot(n, b.tangent.s))))
				tB := normalizedOrZero(sub(b.tangent.t, mul(n, dot(n, b.tangent.t))))

				meetsThreshold := dot(sA, sB) > linearThreshold && dot(tA, tB) > linearThreshold
				any := a.groupWithAny || b.groupWithAny
				sameOriginalFace := a.originalFaceIndex == b.originalFaceIndex

				if any || sameOriginalFace || meetsThreshold {
					tmp = append(tmp, ti)
				}
			}

			sort.Slice(tmp, func(i, j int) bool {
				return tmp[i] < tmp[j]
			})

			// Look for an existing match.
			l := -1
			for idx := range unifiedSubGroups {
				if slices.Equal(unifiedSubGroups[idx], tmp) {
					l = idx
					break
				}
			}
			if l < 0 {
				l = len(subGroupTangentSpaces)
				subGroupTangentSpaces = append(subGroupTangentSpaces, evaluateTangentSpace(
					tmp, vertices, good, ctx, grp.vertexRepresentative,
				))
				unifiedSubGroups = append(unifiedSubGroups, tmp)
			}

			outIdx := a.tangentSpacesOffset + uint32(a.vertexIndices()[index])
			if tangentSpaces[outIdx].set {
				tangentSpaces[outIdx].space = tangentSpace{
					value:                 tangentSpaces[outIdx].space.value.combine(subGroupTangentSpaces[l]),
					isCombined:            true,
					orientationPreserving: grp.orientationPreserving,
				}
			} else {
				tangentSpaces[outIdx] = optTangentSpace{
					set: true,
					space: tangentSpace{
						value:                 subGroupTangentSpaces[l],
						isCombined:            false,
						orientationPreserving: grp.orientationPreserving,
					},
				}
			}
		}
	}

	generateTangentSpacesForDegenerateTriangles(tangentSpaces, good, degenerate, vertices)
	generateTangentSpacesForPartiallyDegenerateQuads(tangentSpaces, good, ctx)

	return tangentSpaces
}

func evaluateTangentSpace(
	faceIndices []Face,
	vertices []FaceVertex,
	infos []triangleInfo,
	ctx Geometry,
	vertexRepresentative FaceVertex,
) rawTangentSpace {
	var angleSum float32
	res := rawTangentSpace{}

	for _, f := range faceIndices {
		info := &infos[f]
		// Only valid triangles get to add their contribution.
		if info.groupWithAny {
			continue
		}

		chunk := vertices[3*f : 3*f+3]
		i := -1
		for k := range 3 {
			if chunk[k] == vertexRepresentative {
				i = k
				break
			}
		}

		n := ctx.Normal(chunk[i])

		// p = [1, 0, 2].map(|j| (i + j) % 3)
		p0 := ctx.Position(chunk[(i+1)%3])
		p1 := ctx.Position(chunk[(i+0)%3])
		p2 := ctx.Position(chunk[(i+2)%3])

		e0 := sub(p0, p1)
		e1 := sub(p2, p1)
		v0 := normalizedOrZero(sub(e0, mul(n, dot(n, e0))))
		v1 := normalizedOrZero(sub(e1, mul(n, dot(n, e1))))

		// Weight contribution by the angle between the two edge vectors.
		cos := dot(v0, v1)
		if cos < -1 {
			cos = -1
		} else if cos > 1 {
			cos = 1
		}
		angle := acos(cos)

		ts0 := mul(normalizedOrZero(sub(info.tangent.s, mul(n, dot(n, info.tangent.s)))), angle)
		ts1 := mul(normalizedOrZero(sub(info.tangent.t, mul(n, dot(n, info.tangent.t)))), angle)

		res.s = add(res.s, ts0)
		res.t = add(res.t, ts1)
		res.sMagnitude += float32(angle * info.tangent.sMagnitude)
		res.tMagnitude += float32(angle * info.tangent.tMagnitude)

		angleSum += angle
	}

	res.s = normalizedOrZero(res.s)
	res.t = normalizedOrZero(res.t)
	if angleSum > 0 {
		res.sMagnitude /= angleSum
		res.tMagnitude /= angleSum
	}

	return res
}

type edge struct {
	i0 FaceVertex
	i1 FaceVertex
	f  int
}

// buildNeighbors mirrors `build_neighbors`.
func buildNeighbors(triangles []triangleInfo, vertices []FaceVertex) {
	vts := vertices[:len(triangles)*3]

	edges := make([]edge, 0, len(triangles)*3)
	for f := range triangles {
		chunk := vts[f*3 : f*3+3]
		for k := range 3 {
			a := chunk[k]
			b := chunk[(k+1)%3]
			i0, i1 := a, b
			if b < a {
				i0, i1 = b, a
			}
			edges = append(edges, edge{i0: i0, i1: i1, f: f})
		}
	}

	// Sort over all edges by i0, i1, then f.
	sort.Slice(edges, func(x, y int) bool {
		if edges[x].i0 != edges[y].i0 {
			return edges[x].i0 < edges[y].i0
		}
		if edges[x].i1 != edges[y].i1 {
			return edges[x].i1 < edges[y].i1
		}
		return edges[x].f < edges[y].f
	})

	for index := range edges {
		a := edges[index]

		nA, i0A, i1A, _ := getEdge(vts[a.f*3:a.f*3+3], a.i0, a.i1)
		if triangles[a.f].faceNeighbors[nA] != OptionNone {
			continue
		}

		foundF := -1
		foundNB := -1
		for j := index + 1; j < len(edges); j++ {
			b := edges[j]
			// take_while (a.i0, a.i1) == (b.i0, b.i1)
			if a.i0 != b.i0 || a.i1 != b.i1 {
				break
			}

			// Flip i0_B and i1_B.
			nB, b0, b1, _ := getEdge(vts[b.f*3:b.f*3+3], b.i0, b.i1)
			i1B := b0
			i0B := b1
			unassignedB := triangles[b.f].faceNeighbors[nB] == OptionNone

			if i0A == i0B && i1A == i1B && unassignedB {
				foundF = b.f
				foundNB = nB
				break
			}
		}

		if foundF < 0 {
			continue
		}

		triangles[a.f].faceNeighbors[nA] = OptionInt(uint32(foundF))
		triangles[foundF].faceNeighbors[foundNB] = OptionInt(uint32(a.f))
	}
}

// getEdge finds the index of the edge (i0, i1) within indices, additionally
// returning i0 and i1 in the same order as they are stored within indices.
func getEdge(indices []FaceVertex, i0, i1 FaceVertex) (int, FaceVertex, FaceVertex, bool) {
	lo, hi := i0, i1
	if i1 < i0 {
		lo, hi = i1, i0
	}
	for k := range 3 {
		a := indices[k]
		b := indices[(k+1)%3]
		clo, chi := a, b
		if b < a {
			clo, chi = b, a
		}
		if clo == lo && chi == hi {
			return k, a, b, true
		}
	}
	return 0, 0, 0, false
}

// generateTangentSpacesForDegenerateTriangles mirrors the same-named function.
func generateTangentSpacesForDegenerateTriangles(
	tangentSpaces []optTangentSpace,
	good []triangleInfo,
	degenerate []triangleInfo,
	vertices []FaceVertex,
) {
	verticesGood := vertices[:len(good)*3]
	verticesDegenerate := vertices[len(good)*3:]

	for di := range degenerate {
		a := &degenerate[di]
		// Degenerate triangles on a quad with one good triangle are skipped here
		// but processed in the next loop.
		if a.quadWithOneDegenerateTriangle {
			continue
		}

		chunkA := verticesDegenerate[di*3 : di*3+3]
		for i := range 3 {
			av := chunkA[i]

			// Search through the good triangles for the first match.
			found := false
			for bj := 0; bj < len(good) && !found; bj++ {
				chunkB := verticesGood[bj*3 : bj*3+3]
				for j := range 3 {
					if chunkB[j] == av {
						b := &good[bj]
						dst := a.tangentSpacesOffset + uint32(a.vertexIndices()[i])
						src := b.tangentSpacesOffset + uint32(b.vertexIndices()[j])
						tangentSpaces[dst] = tangentSpaces[src]
						found = true
						break
					}
				}
			}
		}
	}
}

// generateTangentSpacesForPartiallyDegenerateQuads mirrors the same-named function.
func generateTangentSpacesForPartiallyDegenerateQuads(
	tangentSpaces []optTangentSpace,
	infos []triangleInfo,
	ctx Geometry,
) {
	for k := range infos {
		info := &infos[k]
		if !info.quadWithOneDegenerateTriangle {
			continue
		}

		dst := Vertex(info.missingVertex.Get())
		offset := Vertex(info.tangentSpacesOffset)
		face := info.originalFaceIndex
		missingPosition := posAt(ctx, face, dst)

		src := Vertex(0xffffffff)
		for _, vertex := range info.vertexIndices() {
			if posAt(ctx, face, vertex) == missingPosition {
				src = vertex
				break
			}
		}

		if src != 0xffffffff {
			tangentSpaces[dst+offset] = tangentSpaces[src+offset]
		}
	}
}
