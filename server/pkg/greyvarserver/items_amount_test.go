package greyvarserver

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Item amounts in dialog, menu and HUD text use itemAmount ({item:id:n},
// shown as "6x" and the item's icon), never "Planks x6" or "6 Planks".
func TestItemAmountsUseTheIconToken(t *testing.T) {
	if itemAmount("planks", int32(6)) != "{item:planks:6}" || itemRef("rope") != "{item:rope}" {
		t.Fatal("token format")
	}
	old := regexp.MustCompile(`Sprintf\("[^"]*(%s x%d|%d %s)[^"]*",[^\n]*itemTitle`)
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, _ := os.ReadFile(f)
		for _, m := range old.FindAll(src, -1) {
			t.Errorf("%s: item amount as words: %s", f, m)
		}
	}
}
