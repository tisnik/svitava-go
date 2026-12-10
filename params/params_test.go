package params

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeParameterFile(t *testing.T, content string) string {
	t.Helper()

	filename := filepath.Join(t.TempDir(), "parameters.toml")
	if err := os.WriteFile(filename, []byte(content), 0o600); err != nil {
		t.Fatalf("write parameter file: %v", err)
	}
	return filename
}

func TestLoadFractalParameters(t *testing.T) {
	filename := writeParameterFile(t, `
[[fractal]]
name = "mandelbrot"
type = "mandelbrot"
class = "standard"
cx0 = -0.5
cy0 = 0.0
maxiter = 100
bailout = 4
xmin = -2.0
ymin = -1.5
xmax = 1.0
ymax = 1.5
scale = 1.0
x_offset = 0.25
y_offset = -0.25

[fractal.palette]
shift = 3

[[fractal]]
name = "julia"
type = "julia"

[fractal.palette]
name = "spectrum"
shift = 2
slope = 4
`)

	got, err := LoadFractalParameters(filename)
	if err != nil {
		t.Fatalf("LoadFractalParameters() error = %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("LoadFractalParameters() returned %d parameters; want 2", len(got))
	}

	mandelbrot, ok := got["mandelbrot"]
	if !ok {
		t.Fatal(`LoadFractalParameters() missing parameter "mandelbrot"`)
	}
	if mandelbrot.Type != "mandelbrot" {
		t.Errorf("mandelbrot.Type = %q; want %q", mandelbrot.Type, "mandelbrot")
	}
	if mandelbrot.Cx0 != -0.5 {
		t.Errorf("mandelbrot.Cx0 = %v; want -0.5", mandelbrot.Cx0)
	}
	if mandelbrot.Palette.Slope != 1 {
		t.Errorf("mandelbrot.Palette.Slope = %d; want default 1", mandelbrot.Palette.Slope)
	}

	julia, ok := got["julia"]
	if !ok {
		t.Fatal(`LoadFractalParameters() missing parameter "julia"`)
	}
	if julia.Palette.Name != "spectrum" {
		t.Errorf("julia.Palette.Name = %q; want %q", julia.Palette.Name, "spectrum")
	}
	if julia.Palette.Slope != 4 {
		t.Errorf("julia.Palette.Slope = %d; want 4", julia.Palette.Slope)
	}
}

func TestLoadFractalParametersDuplicateName(t *testing.T) {
	filename := writeParameterFile(t, `
[[fractal]]
name = "duplicate"

[[fractal]]
name = "duplicate"
`)

	got, err := LoadFractalParameters(filename)
	if err == nil {
		t.Fatal("LoadFractalParameters() error = nil; want duplicate-name error")
	}
	if !strings.Contains(err.Error(), `duplicate parameter name "duplicate"`) {
		t.Errorf("LoadFractalParameters() error = %q; want duplicate-name error", err)
	}
	if _, ok := got["duplicate"]; !ok {
		t.Error(`LoadFractalParameters() result should contain the first "duplicate" entry`)
	}
}

func TestLoadFractalParametersMissingFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "missing.toml")

	got, err := LoadFractalParameters(filename)
	if err == nil {
		t.Fatal("LoadFractalParameters() error = nil; want missing-file error")
	}
	if !strings.Contains(err.Error(), "Parameter file does not exist") {
		t.Errorf("LoadFractalParameters() error = %q; want missing-file error", err)
	}
	if len(got) != 0 {
		t.Errorf("LoadFractalParameters() returned %d parameters; want an empty map", len(got))
	}
}
