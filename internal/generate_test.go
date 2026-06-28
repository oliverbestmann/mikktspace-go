package internal

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// objIndex references a position/texcoord/normal triple (zero-based).
type objIndex struct {
	v, vt, vn int
}

type writtenTS struct {
	ts TangentSpace
	ok bool
}

// mesh implements Geometry by reading a parsed wavefront OBJ.
type mesh struct {
	positions [][3]float32
	texcoords [][2]float32
	normals   [][3]float32
	faces     [][]objIndex
	written   map[FaceVertex]writtenTS
}

func (m *mesh) NumFaces() uint32 { return uint32(len(m.faces)) }

func (m *mesh) NumVerticesOfFace(face Face) uint32 {
	return uint32(len(m.faces[face]))
}

func (m *mesh) Position(fv FaceVertex) Vec3 {
	return m.positions[m.faces[fv.Face()][fv.Vertex()].v]
}

func (m *mesh) Normal(fv FaceVertex) Vec3 {
	return m.normals[m.faces[fv.Face()][fv.Vertex()].vn]
}

func (m *mesh) TexCoord(fv FaceVertex) Vec2 {
	return m.texcoords[m.faces[fv.Face()][fv.Vertex()].vt]
}

func (m *mesh) SetTangent(fv FaceVertex, tangentSpace TangentSpace, ok bool) {
	m.written[fv] = writtenTS{ts: tangentSpace, ok: ok}
}

func parseMesh(t testing.TB, path string) *mesh {
	f, err := os.Open(path)
	require.NoError(t, err)
	defer f.Close()

	m := &mesh{written: map[FaceVertex]writtenTS{}}

	parseF32 := func(s string) (float32, bool) {
		v, err := strconv.ParseFloat(s, 32)
		if err != nil {
			return 0, false
		}
		return float32(v), true
	}

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 16*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		switch fields[0] {
		case "v":
			if len(fields) >= 4 {
				x, ok1 := parseF32(fields[1])
				y, ok2 := parseF32(fields[2])
				z, ok3 := parseF32(fields[3])
				if ok1 && ok2 && ok3 {
					m.positions = append(m.positions, [3]float32{x, y, z})
				}
			}
		case "vt":
			if len(fields) >= 3 {
				u, ok1 := parseF32(fields[1])
				v, ok2 := parseF32(fields[2])
				if ok1 && ok2 {
					m.texcoords = append(m.texcoords, [2]float32{u, v})
				}
			}
		case "vn":
			if len(fields) >= 4 {
				x, ok1 := parseF32(fields[1])
				y, ok2 := parseF32(fields[2])
				z, ok3 := parseF32(fields[3])
				if ok1 && ok2 && ok3 {
					m.normals = append(m.normals, [3]float32{x, y, z})
				}
			}
		case "f":
			if len(fields) == 4 || len(fields) == 5 {
				var verts []objIndex
				ok := true
				for _, token := range fields[1:] {
					parts := strings.Split(token, "/")
					if len(parts) < 3 {
						ok = false
						break
					}
					v, e1 := strconv.Atoi(parts[0])
					vt, e2 := strconv.Atoi(parts[1])
					vn, e3 := strconv.Atoi(parts[2])
					if e1 != nil || e2 != nil || e3 != nil || v < 1 || vt < 1 || vn < 1 {
						ok = false
						break
					}
					v--
					vt--
					vn--
					if v >= len(m.positions) || vt >= len(m.texcoords) || vn >= len(m.normals) {
						ok = false
						break
					}
					verts = append(verts, objIndex{v: v, vt: vt, vn: vn})
				}
				if ok {
					m.faces = append(m.faces, verts)
				}
			}
		}
	}
	require.NoError(t, scanner.Err())

	return m
}

// goldenEntry mirrors the Rust `GoldenEntry` (floats decoded as f32).
type goldenEntry struct {
	IsSome                  bool       `json:"is_some"`
	Face                    int        `json:"face"`
	Vert                    int        `json:"vert"`
	Position                [3]float32 `json:"position"`
	Normal                  [3]float32 `json:"normal"`
	TexCoord                [2]float32 `json:"tex_coord"`
	Tangent                 [3]float32 `json:"tangent"`
	BiTangent               [3]float32 `json:"bi_tangent"`
	MagS                    float32    `json:"mag_s"`
	MagT                    float32    `json:"mag_t"`
	IsOrientationPreserving bool       `json:"is_orientation_preserving"`
}

type golden struct {
	Entries []goldenEntry `json:"entries"`
}

func buildGolden(m *mesh) golden {
	var entries []goldenEntry
	for face := range int(m.NumFaces()) {
		for vert := range int(m.NumVerticesOfFace(Face(face))) {
			fv := NewFaceVertex(Face(face), Vertex(vert))
			w, present := m.written[fv]

			isSome := present && w.ok
			ts := defaultTangentSpace()
			if isSome {
				ts = w.ts
			}

			entries = append(entries, goldenEntry{
				IsSome:                  isSome,
				Face:                    face,
				Vert:                    vert,
				Position:                m.Position(fv),
				Normal:                  m.Normal(fv),
				TexCoord:                m.TexCoord(fv),
				Tangent:                 ts.Tangent,
				BiTangent:               ts.BiTangent,
				MagS:                    ts.MagS,
				MagT:                    ts.MagT,
				IsOrientationPreserving: ts.IsOrientationPreserving,
			})
		}
	}
	return golden{Entries: entries}
}

func TestGoldenAgainstReference(t *testing.T) {
	files := []string{
		"cube",
		"crangeract",
		"doomcone_smooth",
		"doomcone",
		"obliterated",
		"rancid_geometry",
		"tangeract",
	}

	dataDir := "testdata"
	goldenDir := filepath.Join("testdata", "golden")

	for _, file := range files {
		t.Run(file, func(t *testing.T) {
			m := parseMesh(t, filepath.Join(dataDir, file+".obj"))

			GenerateTangents(m)

			rawGz, err := os.Open(filepath.Join(goldenDir, file+".json.gz"))
			require.NoError(t, err)

			r, err := gzip.NewReader(rawGz)
			require.NoError(t, err)

			var want golden
			require.NoError(t, json.NewDecoder(r).Decode(&want))

			got := buildGolden(m)

			require.Equal(t, len(want.Entries), len(got.Entries), "entry count")

			for i := range want.Entries {
				w := want.Entries[i]
				g := got.Entries[i]

				require.Equalf(t, w.IsSome, g.IsSome, "entry %d: is_some", i)
				require.Equalf(t, w.Face, g.Face, "entry %d: face", i)
				require.Equalf(t, w.Vert, g.Vert, "entry %d: vert", i)
				require.Equalf(t, w.IsOrientationPreserving, g.IsOrientationPreserving, "entry %d: is_orientation_preserving", i)

				// Geometry is read straight from the f32 input, so it must match exactly.
				require.Equalf(t, w.Position, g.Position, "entry %d: position", i)
				require.Equalf(t, w.Normal, g.Normal, "entry %d: normal", i)
				require.Equalf(t, w.TexCoord, g.TexCoord, "entry %d: tex_coord", i)

				// Computed quantities are compared with a small tolerance to
				// absorb last-ULP differences in the f64 acos backend.
				requireVec3Close(t, w.Tangent, g.Tangent, i, "tangent")
				requireVec3Close(t, w.BiTangent, g.BiTangent, i, "bi_tangent")
				requireClosef(t, w.MagS, g.MagS, "entry %d: mag_s", i)
				requireClosef(t, w.MagT, g.MagT, "entry %d: mag_t", i)
			}
		})
	}
}

const floatTolerance = 1e-5

func absf(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

func requireClosef(t *testing.T, want, got float32, msg string, args ...any) {
	t.Helper()
	if absf(want-got) > floatTolerance {
		require.Failf(t, "values differ", msg+": want %v got %v (diff %v)",
			append(append([]any{}, args...), want, got, absf(want-got))...)
	}
}

func requireVec3Close(t *testing.T, want, got [3]float32, i int, field string) {
	t.Helper()
	for k := range 3 {
		if absf(want[k]-got[k]) > floatTolerance {
			require.Failf(t, "values differ",
				"entry %d: %s[%d]: want %v got %v (diff %v)",
				i, field, k, want[k], got[k], absf(want[k]-got[k]))
		}
	}
}
