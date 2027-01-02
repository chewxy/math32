//go:build !tinygo
// +build !tinygo

package math32

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"testing"
)

func TestNoFloat64(t *testing.T) {
	// Legacy thin wrappers over stdlib math (and Float64bits helpers in unsafe.go).
	// Do not add new files here: math32 targets microcontrollers and single-precision FPUs
	// where float64 arithmetic is emulated in software.
	allowedFiles := map[string]bool{
		"cbrt.go":   true,
		"erf.go":    true,
		"erfc.go":   true,
		"gamma.go":  true,
		"j0.go":     true,
		"j1.go":     true,
		"jn.go":     true,
		"lgamma.go": true,
		"log10.go":  true,
		"log1p.go":  true,
		"log2.go":   true,
		"logb.go":   true,
		"unsafe.go": true,
		"y0.go":     true,
		"y1.go":     true,
	}
	// Function-level exemptions for otherwise pure-float32 files.
	allowedFuncs := map[string]map[string]bool{
		"pow.go": {"Pow10": true},
	}

	tagSets := [][]string{
		nil,
		{"noasm"},
		{"tinygo"},
	}

	for _, tags := range tagSets {
		name := "default"
		if len(tags) > 0 {
			name = tags[0]
		}
		t.Run(name, func(t *testing.T) {
			ctx := build.Default
			ctx.BuildTags = tags
			pkg, err := ctx.ImportDir(".", 0)
			if err != nil {
				t.Fatal(err)
			}
			fset := token.NewFileSet()
			type span struct{ start, end token.Pos }
			var exemptSpans []span
			var files []*ast.File
			for _, fname := range pkg.GoFiles {
				f, err := parser.ParseFile(fset, fname, nil, 0)
				if err != nil {
					t.Fatalf("parse %s: %v", fname, err)
				}
				files = append(files, f)
				if funcs := allowedFuncs[fname]; funcs != nil {
					for _, decl := range f.Decls {
						if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && funcs[fn.Name.Name] {
							exemptSpans = append(exemptSpans, span{fn.Pos(), fn.End()})
						}
					}
				}
			}

			info := &types.Info{
				Types: make(map[ast.Expr]types.TypeAndValue),
				Defs:  make(map[*ast.Ident]types.Object),
			}
			conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
			if _, err := conf.Check("math32", fset, files, info); err != nil {
				t.Fatalf("typecheck: %v", err)
			}

			isExempt := func(pos token.Pos) bool {
				p := fset.Position(pos)
				if allowedFiles[p.Filename] {
					return true
				}
				for _, s := range exemptSpans {
					if pos >= s.start && pos <= s.end {
						return true
					}
				}
				return false
			}

			seen := make(map[string]bool)
			report := func(pos token.Pos, desc string) {
				if isExempt(pos) {
					return
				}
				p := fset.Position(pos)
				key := fmt.Sprintf("%s:%d", p.Filename, p.Line)
				if !seen[key] {
					seen[key] = true
					t.Errorf("%s: unexpected float64 usage (%s)", key, desc)
				}
			}

			for expr, tv := range info.Types {
				if tv.Type == types.Typ[types.Float64] {
					report(expr.Pos(), "float64 expression")
				}
			}
			for id, obj := range info.Defs {
				if obj != nil && obj.Type() == types.Typ[types.Float64] {
					report(id.Pos(), "float64 definition")
				}
			}
		})
	}
}

func TestVetMath32(t *testing.T) {
	linuxArches := []string{"amd64", "arm", "arm64", "s390x", "ppc64le", "riscv64", "386", "mips", "mips64", "mipsle", "mips64le"}

	// Linux architectures
	for _, GOARCH := range linuxArches {
		GOOS := "linux"
		t.Run(fmt.Sprintf("GOOS=%s GOARCH=%s", GOOS, GOARCH), func(t *testing.T) {
			goVet(t, GOOS, GOARCH)
			goBuildVet(t, GOOS, GOARCH)
		})
	}
	// WASM
	t.Run("GOOS=js GOARCH=wasm", func(t *testing.T) {
		goVet(t, "js", "wasm")
		goBuildVet(t, "js", "wasm")
	})

	// AIX
	t.Run("GOOS=aix GOARCH=ppc64", func(t *testing.T) {
		goVet(t, "aix", "ppc64")
		goBuildVet(t, "aix", "ppc64")
	})
}

func goVet(t *testing.T, GOOS, GOARCH string) {
	env := append(os.Environ(), "GOOS="+GOOS, "GOARCH="+GOARCH)
	cmd := exec.Command("go", "vet", ".")
	cmd.Env = env
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Error(string(output), err)
	}
}

func goBuildVet(t *testing.T, GOOS, GOARCH string) {
	env := append(os.Environ(), "GOOS="+GOOS, "GOARCH="+GOARCH)
	const buildname = "math32.test"
	defer os.Remove(buildname)
	cmd := exec.Command("go", "test", "-c", "-o="+buildname)
	cmd.Env = env
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Error(string(output), err)
	}
}
