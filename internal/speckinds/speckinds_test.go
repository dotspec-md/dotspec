package speckinds

import (
	"slices"
	"testing"

	"github.com/dotspec-md/dotspec/internal/specfile"
)

func TestBuiltInDefinitions(t *testing.T) {
	want := append(specfile.EnumValues("SpecificationType"), "quality-model")
	var tags []string
	inspection := All()
	for _, d := range Definitions() {
		name := d.Layout.Kind
		tags = append(tags, specfile.AuthoredType(name))
		if d.precedence < 0 || d.precedence >= len(inspection) || inspection[d.precedence].Layout != d.Layout {
			t.Errorf("%s has no unique position in inspection", name)
		}
		if d.FrontmatterFields == nil || !slices.Contains(d.FrontmatterFields(), "type") || d.References == nil || d.Inspect == nil || (d.Heading == nil) != d.Layout.NamedSubject {
			t.Errorf("%s lacks a reader, a frontmatter definition or a unique listing policy", name)
		}
		if (d.Create == nil) != (name == "quality-attribute") {
			t.Errorf("%s has the wrong draft operation", name)
		}
	}
	slices.Sort(tags)
	slices.Sort(want)
	if !slices.Equal(tags, want) {
		t.Fatalf("registered %v, model declares %v", tags, want)
	}
}
