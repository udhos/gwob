package gwob

import (
	"fmt"
	"strings"
	"testing"
)

func TestPolygonWithMoreThanFourVertices(t *testing.T) {
	objText := strings.Join([]string{
		"v 0 0 0",
		"v 2 0 0",
		"v 3 1 0",
		"v 1 2 0",
		"v -1 1 0",
		"f 1 2 3 4 5",
	}, "\n")

	o, err := NewObjFromReader("pentagon", strings.NewReader(objText), &ObjParserOptions{})
	if err != nil {
		t.Fatalf("unexpected fatal error: %v", err)
	}

	const expectedTriangleCount = 3
	if got := len(o.Indices) / 3; got != expectedTriangleCount {
		t.Fatalf("expected %d triangles for a five-vertex face, got %d (indices: %v)",
			expectedTriangleCount, got, o.Indices)
	}
}

func TestPolygonTriangulationPreservesClockwiseOrientation(t *testing.T) {
	objText := strings.Join([]string{
		"v 0 0 0",
		"v 0 1 0",
		"v 1 1 0",
		"v 1 0 0",
		"f 1 2 3 4",
	}, "\n")

	o, err := NewObjFromReader("clockwise_quad", strings.NewReader(objText), &ObjParserOptions{})
	if err != nil {
		t.Fatalf("unexpected fatal error: %v", err)
	}
	if len(o.Indices) == 0 || len(o.Indices)%3 != 0 {
		t.Fatalf("expected triangulated indices, got %v", o.Indices)
	}

	for i := 0; i < len(o.Indices); i += 3 {
		x0, y0, _ := o.VertexCoordinates(o.Indices[i])
		x1, y1, _ := o.VertexCoordinates(o.Indices[i+1])
		x2, y2, _ := o.VertexCoordinates(o.Indices[i+2])
		signedArea := (x1-x0)*(y2-y0) - (y1-y0)*(x2-x0)
		if signedArea >= 0 {
			t.Errorf("triangle %d inverted clockwise face orientation: signed area %g",
				i/3, signedArea)
		}
	}
}

func TestPolygonTriangulationForThreeToSixSides(t *testing.T) {
	tests := []struct {
		name     string
		vertices [][2]float32
	}{
		{
			name: "triangle",
			vertices: [][2]float32{
				{0, 0}, {2, 0}, {1, 2},
			},
		},
		{
			name: "quadrilateral",
			vertices: [][2]float32{
				{0, 0}, {2, 0}, {2, 2}, {0, 2},
			},
		},
		{
			name: "pentagon",
			vertices: [][2]float32{
				{0, 0}, {2, 0}, {3, 1}, {1.5, 3}, {-1, 1},
			},
		},
		{
			name: "hexagon",
			vertices: [][2]float32{
				{0, 0}, {2, 0}, {3, 1}, {2, 2}, {0, 2}, {-1, 1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := make([]string, 0, len(tt.vertices)+1)
			for _, vertex := range tt.vertices {
				lines = append(lines, fmt.Sprintf("v %g %g 0", vertex[0], vertex[1]))
			}
			face := "f"
			for i := range tt.vertices {
				face += fmt.Sprintf(" %d", i+1)
			}
			lines = append(lines, face)

			o, err := NewObjFromReader(tt.name, strings.NewReader(strings.Join(lines, "\n")), &ObjParserOptions{})
			if err != nil {
				t.Fatalf("unexpected fatal error: %v", err)
			}

			expectedTriangleCount := len(tt.vertices) - 2
			if got := len(o.Indices) / 3; got != expectedTriangleCount {
				t.Fatalf("expected %d triangles, got %d (indices: %v)",
					expectedTriangleCount, got, o.Indices)
			}

			var triangleArea float64
			for i := 0; i < len(o.Indices); i += 3 {
				x0, y0, _ := o.VertexCoordinates(o.Indices[i])
				x1, y1, _ := o.VertexCoordinates(o.Indices[i+1])
				x2, y2, _ := o.VertexCoordinates(o.Indices[i+2])
				signedDoubleArea := float64((x1-x0)*(y2-y0) - (y1-y0)*(x2-x0))
				if signedDoubleArea <= 0 {
					t.Errorf("triangle %d does not preserve counterclockwise orientation (signed double area %g)",
						i/3, signedDoubleArea)
				}
				triangleArea += signedDoubleArea / 2
			}

			var polygonDoubleArea float64
			for i, vertex := range tt.vertices {
				next := tt.vertices[(i+1)%len(tt.vertices)]
				polygonDoubleArea += float64(vertex[0]*next[1] - vertex[1]*next[0])
			}
			polygonArea := polygonDoubleArea / 2
			if difference := triangleArea - polygonArea; difference < -1e-5 || difference > 1e-5 {
				t.Errorf("triangles cover area %g, want polygon area %g", triangleArea, polygonArea)
			}
		})
	}
}
