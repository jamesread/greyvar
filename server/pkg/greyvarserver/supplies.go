package greyvarserver

// Teaching the workshop (GDD 2.1.7): where each supply item comes from
// (server/dat/supplies.yml), told on the portal's preview and when a
// cleared rift's next level will need supplies.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	common "github.com/jamesread/greyvar/datlib/common"
	"github.com/jamesread/greyvar/world-generator/pkg/puzzlegen"
	"gopkg.in/yaml.v3"
)

func (s *serverInterface) supplySources() map[string]string {
	if s.sources == nil {
		var file struct {
			Sources map[string]string `yaml:"sources"`
		}
		if data, err := os.ReadFile(filepath.Join(common.DatDir(), "supplies.yml")); err == nil {
			_ = yaml.Unmarshal(data, &file)
		}
		s.sources = file.Sources
		if s.sources == nil {
			s.sources = map[string]string{}
		}
	}
	return s.sources
}

// supplyLine is "3 Planks: workbench in the carpenter's workshop (2.2), from wood (...)".
func (s *serverInterface) supplyLine(item string, n int) string {
	line := itemAmount(item, n)
	if src := s.supplySources()[item]; src != "" {
		line += ": " + src
	}
	return line
}

// supplyLineFor is supplyLine with the amount green or red by what the
// player carries (carts take carried supplies).
func (s *serverInterface) supplyLineFor(item string, n int, have int32) string {
	line := itemNeed(item, n, have)
	if src := s.supplySources()[item]; src != "" {
		line += ": " + src
	}
	return line
}

// nextLevelNote: what the next level will need, and where it comes from.
func (s *serverInterface) nextLevelNote(level int) string {
	needs := puzzlegen.Curve(level+1, 1, nil).Needs()
	if len(needs) == 0 {
		return ""
	}
	var lines []string
	for _, it := range sortedKeys(needs) {
		lines = append(lines, s.supplyLine(it, needs[it]))
	}
	return fmt.Sprintf(" Level %d has a supply cart. Bring %s.", level+1, strings.Join(lines, "; "))
}
