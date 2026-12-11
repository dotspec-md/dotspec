package specdoc

import (
	"testing"

	"github.com/dotspec-md/dotspec/internal/specfile"
	"github.com/dotspec-md/dotspec/internal/speckinds"
)

func TestEveryReportedKindHasAReportType(t *testing.T) {
	classes := []string{"ConceptUse", "Interface", "Synchronization"}
	for _, kind := range speckinds.Definitions() {
		classes = append(classes, specfile.DocumentRootClass(kind.Layout.Kind))
	}
	for _, kind := range classes {
		if family(kind) == "" || specfile.ReportType(kind) == "" {
			t.Errorf("the model declares no report class documenting %s", kind)
		}
	}
}
