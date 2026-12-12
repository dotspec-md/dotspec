package cli

import (
	"io"
	"strings"
	"testing"

	"github.com/dotspec-md/dotspec/internal/guide"
	"github.com/dotspec-md/dotspec/internal/speckinds"
	"github.com/spf13/cobra"
)

func TestHandbookTopicsMatchAuthoredDocumentTypes(t *testing.T) {
	missing := map[string]bool{}
	for _, typ := range speckinds.All() {
		missing[typ.Layout.Kind] = true
	}
	for _, topic := range guide.Topics() {
		forms := map[string]bool{}
		for _, page := range topic.Pages {
			forms[page.Form()] = true
		}
		if missing[topic.Name] {
			delete(missing, topic.Name)
			page := topic.Pages[0]
			if page.Form() != "Specification" || topic.AuthoringSection == "" {
				t.Errorf("topic %q needs a specification page and an authoring section", topic.Name)
			}
			for _, id := range []string{guide.StartingPage(topic.Name), page.ID() + "#format-reference"} {
				if _, err := guide.Read(id); err != nil {
					t.Errorf("topic %s: %s: %v", topic.Name, id, err)
				}
			}
			continue
		}
		// Task and reference topics span kinds and have no draft command.
		if topic.AuthoringSection != "" || forms["Specification"] {
			t.Errorf("handbook topic %q has no authored document type", topic.Name)
		}
		switch topic.Name {
		case "catalog", "quickstart":
			if !forms["Explanation"] || !forms["How-to"] {
				t.Errorf("topic %q needs an explanation and an authoring guide", topic.Name)
			}
		case "foundations":
			if !forms["Explanation"] {
				t.Error("foundations needs an explanation")
			}
		case "reference":
			if !forms["Reference"] {
				t.Error("reference needs a reference page")
			}
		default:
			if !forms["How-to"] {
				t.Errorf("task topic %q needs a guide", topic.Name)
			}
		}
	}
	for kind := range missing {
		t.Errorf("authored document type %q has no handbook topic", kind)
	}
}

// Each Learn more line in command help opens a handbook topic or page offline.
func TestLearnMoreAddressesResolve(t *testing.T) {
	var visit func(*cobra.Command)
	visit = func(cmd *cobra.Command) {
		for _, line := range strings.Split(cmd.Long, "\n") {
			if address, ok := strings.CutPrefix(line, "Learn more: dotspec docs "); ok {
				if _, err := guide.Read(address); err != nil {
					t.Errorf("%s: %v", cmd.CommandPath(), err)
				}
			}
		}
		for _, child := range cmd.Commands() {
			visit(child)
		}
	}
	visit(NewRoot(io.Discard))
}
