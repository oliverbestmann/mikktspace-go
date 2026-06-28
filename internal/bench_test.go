package internal

import (
	"testing"
)

func BenchmarkGenerateTangents(b *testing.B) {
	m := parseMesh(b, "testdata/crangeract.obj")

	for b.Loop() {
		GenerateTangents(m)
	}
}
