package qualitymodel

import (
	"embed"
	"fmt"
	"slices"
	"strings"

	"github.com/dotspec-md/dotspec/internal/specfile"
)

//go:embed specs/quality-models/*.quality-model.md
var models embed.FS

// Bundled returns the source of a bundled model by slug, so the offline
// handbook can publish it as a reference page.
func Bundled(slug string) ([]byte, error) {
	return models.ReadFile("specs/quality-models/" + slug + Layout.Suffix)
}

// BundledSlugs lists the bundled models in source order.
func BundledSlugs() ([]string, error) {
	entries, err := models.ReadDir("specs/quality-models")
	if err != nil {
		return nil, err
	}
	slugs := make([]string, 0, len(entries))
	for _, entry := range entries {
		slugs = append(slugs, strings.TrimSuffix(entry.Name(), Layout.Suffix))
	}
	return slugs, nil
}

func Init(path, slug string) (string, error) {
	bundled, err := BundledSlugs()
	if err != nil {
		return "", err
	}
	if slices.Contains(bundled, slug) {
		return "", fmt.Errorf("%q is a reserved built-in name; choose a project-specific slug", slug)
	}
	return Layout.Create(path, slug, Template)
}

// Show resolves a bundled model, a source path or a unique local slug.
func Show(path, slug string) (*QualityModel, error) {
	bundled, err := BundledSlugs()
	if err != nil {
		return nil, err
	}
	if slices.Contains(bundled, slug) {
		data, err := Bundled(slug)
		if err != nil {
			return nil, err
		}
		m, err := Parse(data)
		if err != nil {
			return nil, fmt.Errorf("built-in %s: %w", slug, err)
		}
		m.Builtin = true
		m.setSource(slug, "builtin:"+slug)
		return m, nil
	}
	dir, err := specfile.Directory(path)
	if err != nil {
		return nil, err
	}
	file, err := Layout.LocalPath(dir, slug)
	if err != nil {
		return nil, err
	}
	return Read(file)
}

func UnknownAttribute(m *QualityModel, id string) error {
	where := "read its terms in " + m.Path
	if m.Builtin {
		where = "read its terms with dotspec docs " + Layout.Collection + "/" + m.Slug
	}
	return fmt.Errorf("unknown attribute ID %q in model %s; %s, or start a blank system attribute with dotspec new quality-attribute %s (dotspec docs quality-attribute)", id, m.Slug, where, id)
}
