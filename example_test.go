package mikktspace_test

import (
	"fmt"

	"github.com/oliverbestmann/mikktspace-go"
)

// mesh is an indexed triangle list. It implements mikktspace.Geometry.
type mesh struct {
	positions []mikktspace.Vec3
	normals   []mikktspace.Vec3
	uvs       []mikktspace.Vec2
	indices   []uint32 // three per triangle

	tangents []mikktspace.Vec4 // output, one per vertex
}

func (m *mesh) NumFaces() uint32 { return uint32(len(m.indices) / 3) }

func (m *mesh) NumVerticesOfFace(mikktspace.Face) uint32 { return 3 }

func (m *mesh) index(fv mikktspace.FaceVertex) uint32 {
	return m.indices[uint32(fv.Face())*3+uint32(fv.Vertex())]
}

func (m *mesh) Position(fv mikktspace.FaceVertex) mikktspace.Vec3 { return m.positions[m.index(fv)] }

func (m *mesh) Normal(fv mikktspace.FaceVertex) mikktspace.Vec3 { return m.normals[m.index(fv)] }

func (m *mesh) TexCoord(fv mikktspace.FaceVertex) mikktspace.Vec2 { return m.uvs[m.index(fv)] }

func (m *mesh) SetTangent(fv mikktspace.FaceVertex, ts mikktspace.TangentSpace, ok bool) {
	m.tangents[m.index(fv)] = ts.EncodedTangent()
}

func Example() {
	// A unit square in the XY plane, facing +Z, made of two triangles.
	m := &mesh{
		positions: []mikktspace.Vec3{{0, 0, 0}, {1, 0, 0}, {1, 1, 0}, {0, 1, 0}},
		normals:   []mikktspace.Vec3{{0, 0, 1}, {0, 0, 1}, {0, 0, 1}, {0, 0, 1}},
		uvs:       []mikktspace.Vec2{{0, 0}, {1, 0}, {1, 1}, {0, 1}},
		indices:   []uint32{0, 1, 2, 0, 2, 3},
		tangents:  make([]mikktspace.Vec4, 4),
	}

	mikktspace.GenerateTangents(m)

	for i, t := range m.tangents {
		fmt.Println(i, t)
	}

	// Output:
	// 0 [1 0 0 1]
	// 1 [1 0 0 1]
	// 2 [1 0 0 1]
	// 3 [1 0 0 1]
}
