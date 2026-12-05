package architecture_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// Keep the independent ports usable without pulling transport implementations
// into application models or into the public HTTP adapter.
func TestTransportDependenciesStayInAdapters(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "../..")
	for _, dir := range []string{"gateway/core", "identity/core", "catalog/core", "ordering/core", "payment/core", "gateway/adapters/rest"} {
		t.Run(dir, func(t *testing.T) {
			err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
					return nil
				}
				f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
				if err != nil {
					return err
				}
				for _, im := range f.Imports {
					name, err := strconv.Unquote(im.Path.Value)
					if err != nil {
						return err
					}
					if strings.HasPrefix(name, "google.golang.org/") || strings.HasPrefix(name, "github.com/jackc/") || strings.HasPrefix(name, "musicshop/proto/") || name == "musicshop/internal/platform/rpc" || strings.Contains(name, "/adapters/") && !strings.HasPrefix(name, "musicshop/gateway/adapters/rest/") {
						t.Errorf("%s imports implementation %s", path, name)
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
