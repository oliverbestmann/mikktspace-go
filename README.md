# mikktspace-go

mikktspace-go computes per-vertex tangents for triangle and quad meshes using
the MikkTSpace algorithm. It is a Go port of the Rust crate
[bevy_mikktspace](https://github.com/bevyengine/bevy_mikktspace) 1.0.0.

## What it does

A normal map stores surface directions relative to each vertex, not in world
space. To decode it, a renderer needs three vectors per vertex: the normal, a
tangent (the direction in which the texture's U coordinate grows), and a
bitangent (the direction of V). Your mesh already has normals and texture
coordinates. This library computes the tangents and bitangents from them.

Programs that bake normal maps and programs that render them must compute
tangents the same way, or the lighting shows seams and wrong shading.
MikkTSpace is the common choice for this. The
[glTF 2.0 specification](https://registry.khronos.org/glTF/specs/2.0/glTF-2.0.html)
(section 3.7.2.1) says that a viewer should compute missing tangents with
MikkTSpace.

The output matches bevy_mikktspace 1.0.0 bit for bit on all test meshes. The
tests in `internal` check this on amd64 and arm64.

## Install

```sh
go get github.com/oliverbestmann/mikktspace-go
```

## Usage

Implement the `mikktspace.Geometry` interface for your mesh. The library reads
positions, normals, and texture coordinates through it, and returns one
`TangentSpace` per face corner through `SetTangent`. Faces with 3 or 4 vertices
are supported. The library skips faces with any other vertex count.

This example computes tangents for an indexed triangle list:

```go
package main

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

func main() {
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
}
```

It prints `[1 0 0 1]` for every vertex. The tangent points along +X because U
grows along X. The fourth value is the sign of the bitangent, which is the
format glTF and most shaders expect: `bitangent = sign * cross(normal, tangent)`.
The same code runs as `Example` in `example_test.go`.

Notes on the interface:

- **`FaceVertex`** identifies one corner of one face. Use `Face()` and
  `Vertex()` to get the face index and the corner index (0 to 3).
- **`ok`** in `SetTangent` is false when the library could not compute a tangent
  for that corner, for example on a face whose vertices all sit at one point.
  The `TangentSpace` then holds a default value (tangent +X, bitangent +Y).
- **Shared vertices**: MikkTSpace can give two corners that share a vertex index
  different tangents, for example along a UV seam. The example above keeps the
  last value written. If that matters for your mesh, give those corners their own
  vertices.
- **`GenerateTangentsWithThreshold`** takes a threshold between -1 and 1. Faces
  around a vertex share one tangent only if the cosine of the angle between
  their tangents is greater than the threshold. `GenerateTangents` uses -1, so
  faces never split for this reason.

## Differences from upstream

bevy_mikktspace reproduces two bugs of the original C implementation by default,
and has the optional features `corrected-edge-sorting` and
`corrected-vertex-welding` to fix them. This port always uses the corrected
behavior. On the test meshes both variants produce the same output.

## License

This repository follows the licensing of bevy_mikktspace and has three parts:

- **Code**: MIT, see [LICENSE](LICENSE). bevy_mikktspace offers MIT or
  Apache-2.0, and this port uses MIT.
- **Algorithm files**: the files ported from Morten S. Mikkelsen's MikkTSpace
  are also under the Zlib license, see [LICENSE-ZLIB](LICENSE-ZLIB). These files
  carry the original notice at the top.
- **Test meshes**: the `.obj` files in `internal/testdata` come from
  bevy_mikktspace and are CC0 (public domain), see
  [internal/testdata/LICENSE.txt](internal/testdata/LICENSE.txt).
