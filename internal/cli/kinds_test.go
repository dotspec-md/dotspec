package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dotspec-md/dotspec/internal/project"
	"github.com/dotspec-md/dotspec/internal/speckinds"
)

// Every kind in the table is created with new and found by list through one
// convention: new refuses an existing target and names a missing operand, and
// list returns the shared envelope with each entry's system.
func TestKindTableContracts(t *testing.T) {
	operands := map[string][]string{
		"system":            {"Billing", "-C", "billing", "--part-of", "../specs/new-system.system.spec.md"},
		"component":         {"Intake", "-C", "internal", "--part-of", "../specs/new-system.system.spec.md"},
		"quality-attribute": {"durability"},
	}
	for _, def := range speckinds.Definitions() {
		k := commandKind(def)
		t.Run(k.Layout.Kind, func(t *testing.T) {
			prepareExample(t, "dotspec new")
			if err := os.Mkdir("billing", 0o755); err != nil {
				t.Fatal(err)
			}
			args, ok := operands[k.Layout.Kind]
			if !ok {
				args = []string{"work"}
			}
			if k.Layout.Kind != "system" {
				code, out, errOut := invoke("list", k.Layout.Kind)
				if code != 0 || out != "No "+k.Plural+" found in the enclosing project.\n" || errOut != "" {
					t.Fatalf("empty list: %d %q %q", code, out, errOut)
				}
			}
			code, out, errOut := invoke(append([]string{"new", k.Layout.Kind}, args...)...)
			if code != 0 || errOut != "" || !strings.HasPrefix(out, "Created ") || !strings.Contains(out, "Authoring guide: "+authoringPage(k.Layout.Kind)) {
				t.Fatalf("new: %d %q %q", code, out, errOut)
			}
			if code, out, errOut := invoke(append([]string{"new", k.Layout.Kind}, args...)...); code != 2 || out != "" || !strings.Contains(errOut, "refusing to overwrite") {
				t.Fatalf("existing target: %d %q %q", code, out, errOut)
			}
			missing := strings.TrimSuffix(k.operand, "...")
			if code, out, errOut := invoke("new", k.Layout.Kind); code != 2 || out != "" || !strings.Contains(errOut, "missing "+missing) {
				t.Fatalf("missing operand: %d %q %q", code, out, errOut)
			}
			code, out, errOut = invoke("list", k.Layout.Kind, "--json")
			if code != 0 || errOut != "" {
				t.Fatalf("list: %d %q %q", code, out, errOut)
			}
			assertResultContract(t, []string{"list", k.Layout.Kind}, out)
			var result listResult
			if err := json.Unmarshal([]byte(out), &result); err != nil {
				t.Fatal(err)
			}
			slug := strings.ToLower(args[0])
			var created *project.Entry
			for i, e := range result.Entries {
				if e.Slug == slug {
					created = &result.Entries[i]
				}
			}
			if created == nil || created.Kind != k.Layout.Kind || !filepath.IsAbs(created.Path) {
				t.Fatalf("entry for %s: %+v", slug, result.Entries)
			}
			if k.Layout.Kind == "domain" {
				if created.System != nil {
					t.Fatalf("shared domain has a system owner: %+v", created.System)
				}
			} else if created.System == nil || created.System.Name != "New system" {
				t.Fatalf("wrong system for %s: %+v", slug, created.System)
			}
			code, out, errOut = invoke("list", k.Layout.Kind)
			if code != 0 || errOut != "" || !strings.Contains(out, created.Name+"  (") {
				t.Fatalf("list text: %d %q %q", code, out, errOut)
			}
			if err := os.WriteFile(created.Path, []byte("broken"), 0o644); err != nil {
				t.Fatal(err)
			}
			if code, out, errOut := invoke("list", k.Layout.Kind); code != 1 || out != "" || !strings.Contains(errOut, "metadata.frontmatter") {
				t.Fatalf("malformed: %d %q %q", code, out, errOut)
			}
		})
	}
}

func TestStructuralLists(t *testing.T) {
	prepareExample(t, "dotspec new")
	for _, args := range [][]string{
		{"-C", "internal", "new", "component", "Intake", "--part-of", "../specs/new-system.system.spec.md"},
		{"-C", "internal/parser", "new", "component", "Parser", "--part-of", "../specs/intake.component.spec.md"},
		{"-C", "billing", "new", "system", "Billing", "--part-of", "../specs/new-system.system.spec.md"},
	} {
		if err := os.MkdirAll(args[1], 0o755); err != nil {
			t.Fatal(err)
		}
		if code, out, errOut := invoke(args...); code != 0 {
			t.Fatalf("%v: %d %q %q", args, code, out, errOut)
		}
	}
	data, err := os.ReadFile("billing/specs/billing.system.spec.md")
	if err != nil || !strings.Contains(string(data), "## Part of\n\n[Parent specification](<../../specs/new-system.system.spec.md>)") {
		t.Fatalf("nested system: %s %v", data, err)
	}
	for _, tc := range []struct{ kind, want string }{
		{"system", "Systems by Part of\n└── New system  (specs/new-system.system.spec.md)\n    └── Billing  (billing/specs/billing.system.spec.md)\n"},
		{"component", "Components by Part of\n\nNew system  (specs/new-system.system.spec.md)\n└── Intake  (internal/specs/intake.component.spec.md)\n    └── Parser  (internal/parser/specs/parser.component.spec.md)\n"},
	} {
		if code, out, errOut := invoke("list", tc.kind); code != 0 || out != tc.want || errOut != "" {
			t.Errorf("list %s: %d %q %q", tc.kind, code, out, errOut)
		}
	}
	if code, out, errOut := invoke("new", "system", "Orphan"); code != 2 || out != "" || !strings.Contains(errOut, "missing --part-of <path>") {
		t.Fatalf("root system from new: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := invoke("-C", "billing", "new", "system", "Inner", "--part-of", "../internal/specs/intake.component.spec.md"); code != 2 || !strings.Contains(errOut, "expected a system declaration") {
		t.Fatalf("system part of component: %d %q", code, errOut)
	}
}

func TestInvalidDrafts(t *testing.T) {
	prepareExample(t, "dotspec new")
	for _, args := range [][]string{
		{"new", "quality-attribute", "unused", "--from", ""},
		{"new", "requirement", "Upper"}, {"new", "requirement", "../escape"},
		{"new", "requirement", "one", "two"}, {"new", "requirement", "unused", "--json=text"},
	} {
		if code, out, errOut := invoke(args...); code != 2 || out != "" || errOut == "" {
			t.Errorf("%v: %d %q %q", args, code, out, errOut)
		}
	}
	for _, path := range []string{"specs/requirements", "specs/quality"} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("invalid invocation created %s", path)
		}
	}
}

// Adoption copies a term and its missing parents, reuses parents the system
// already declares and refuses an attribute it already declares.
func TestQualityAttributeAdoption(t *testing.T) {
	prepareExample(t, "dotspec new")
	code, out, errOut := invoke("new", "quality-attribute", "recoverability", "--from", "iso-25010-2023", "--dry-run")
	if code != 0 || errOut != "" || !strings.Contains(out, "Would create reliability") || !strings.Contains(out, "Would create recoverability") {
		t.Fatalf("preview: %d %q %q", code, out, errOut)
	}
	if _, err := os.Stat("specs/quality"); !os.IsNotExist(err) {
		t.Fatal("preview wrote files")
	}
	if code, out, errOut := invoke("new", "quality-attribute", "recoverability", "--from", "iso-25010-2023"); code != 0 || !strings.Contains(out, "Added 2 attributes") {
		t.Fatalf("adopt: %d %q %q", code, out, errOut)
	}
	code, out, errOut = invoke("new", "quality-attribute", "fault-tolerance", "--from", "iso-25010-2023", "--json")
	var result struct {
		Added   []string `json:"added"`
		Entries []struct{ ID, Decision string }
	}
	if err := json.Unmarshal([]byte(out), &result); code != 0 || err != nil || strings.Join(result.Added, ",") != "fault-tolerance" || result.Entries[0].Decision != "reuse" {
		t.Fatalf("reuse parent: %d %q %q %v", code, out, errOut, err)
	}
	if code, out, errOut := invoke("new", "quality-attribute", "reliability", "--from", "iso-25010-2023"); code != 2 || out != "" || !strings.Contains(errOut, "already exists") {
		t.Fatalf("existing attribute: %d %q %q", code, out, errOut)
	}
	if code, out, errOut := invoke("new", "quality-attribute", "speed", "latency"); code != 0 || !strings.Contains(out, "Added 2 attributes") {
		t.Fatalf("blank: %d %q %q", code, out, errOut)
	}
	if data, err := os.ReadFile("specs/quality/latency/latency.quality-attribute.spec.md"); err != nil || !strings.Contains(string(data), "# Latency\n\n## Definition") {
		t.Fatalf("blank attribute: %s %v", data, err)
	}
}

func TestSystemListNeedsOnlyDeclaredStructure(t *testing.T) {
	projectFixture(t)
	const source = "specs/tool.system.spec.md"
	const valid = "---\ntype: system-spec\n---\n# Tool\n## Purpose\nRead the [notes](../absent.md).\n## Scope\nThe CLI.\n"
	writeFixture(t, source, valid)
	if code, out, errs := invoke("list", "system"); code != 0 || !strings.Contains(out, "└── Tool") {
		t.Fatal(code, out, errs)
	}
	for _, body := range []string{"broken", valid + "## Part of\n[Gone](gone.system.spec.md)\n", valid + "## Part of\n[Tool](tool.system.spec.md)\n"} {
		writeFixture(t, source, body)
		if code, out, errs := invoke("list", "system"); code == 0 || out != "" || !strings.Contains(filepath.ToSlash(errs), source) {
			t.Fatal(body, code, out, errs)
		}
	}
}
