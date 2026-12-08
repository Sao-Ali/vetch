package modelcatalog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCatalogMatchesPackagedGuest(t *testing.T) {
	nix, err := os.ReadFile(filepath.Join("..", "..", "guest", "nixos.nix"))
	if err != nil {
		t.Fatal(err)
	}
	for _, model := range List() {
		if !model.Packaged {
			continue
		}
		if !strings.Contains(string(nix), model.File) || !strings.Contains(string(nix), model.SHA256) {
			t.Fatalf("catalog model %s does not match guest package", model.ID)
		}
	}
}
