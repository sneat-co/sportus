package backend_test

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoSiblingConcreteBackendImports keeps Sportus independently deployable.
// Integration belongs in a consumer/host and must use contracts or ports.
func TestNoSiblingConcreteBackendImports(t *testing.T) {
	const ownModule = "github.com/sneat-co/sportus/backend"
	files, err := filepath.Glob("**/*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", file, err)
		}
		for _, imp := range parsed.Imports {
			path := strings.Trim(imp.Path.Value, "\"")
			if strings.HasPrefix(path, "github.com/sneat-co/") &&
				strings.Contains(path, "/backend") &&
				!strings.HasPrefix(path, ownModule) {
				t.Errorf("%s imports sibling concrete backend %q; depend on a contract or a host-owned port", file, path)
			}
		}
	}
}
