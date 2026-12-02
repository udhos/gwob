package gwob

import (
	"strings"
	"testing"
)

func TestFaceOutOfBoundsIndicesNoPanicAndAtomicTriangles(t *testing.T) {
	cases := []struct {
		name string
		obj  string
	}{
		{
			name: "negative vertex index out of bounds",
			obj: strings.Join([]string{
				"v 0 0 0",
				"v 1 0 0",
				"v 0 1 0",
				"f -99 2 3",
			}, "\n"),
		},
		{
			name: "positive normal index out of bounds",
			obj: strings.Join([]string{
				"v 0 0 0",
				"v 1 0 0",
				"v 0 1 0",
				"vn 0 0 1",
				"f 1//99 2//1 3//1",
			}, "\n"),
		},
		{
			name: "negative normal index out of bounds",
			obj: strings.Join([]string{
				"v 0 0 0",
				"v 1 0 0",
				"v 0 1 0",
				"vn 0 0 1",
				"f 1//-99 2//1 3//1",
			}, "\n"),
		},
		{
			name: "trailing vertex out of bounds preserves triangle alignment",
			obj: strings.Join([]string{
				"v 0 0 0",
				"v 1 0 0",
				"v 0 1 0",
				"f 1 2 99",
			}, "\n"),
		},
		{
			name: "quad fourth vertex out of bounds keeps first triangle intact",
			obj: strings.Join([]string{
				"v 0 0 0",
				"v 1 0 0",
				"v 1 1 0",
				"f 1 2 3 99",
			}, "\n"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			o, err := NewObjFromReader("oob_test", strings.NewReader(tc.obj), &ObjParserOptions{})
			if err != nil {
				t.Fatalf("unexpected fatal error: %v", err)
			}
			if len(o.Indices)%3 != 0 {
				t.Fatalf("expected index count to be a multiple of 3, got %d", len(o.Indices))
			}
			if tc.name == "quad fourth vertex out of bounds keeps first triangle intact" && len(o.Indices) != 3 {
				t.Fatalf("expected 3 indices from valid first triangle, got %d", len(o.Indices))
			}
			if tc.name == "trailing vertex out of bounds preserves triangle alignment" && len(o.Indices) != 0 {
				t.Fatalf("expected partial triangle indices to be rolled back to 0, got %d", len(o.Indices))
			}
		})
	}
}
