package system

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/dotspec-md/dotspec/internal/diagnostic"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

// Governing locates the system for a new specification. A component's
// declared chain determines its system even when the files are siblings.
func Governing(path string) (*System, error) {
	dir, err := specfile.Directory(path)
	if err != nil {
		return nil, err
	}
	spec, err := governing(&specfile.SourceSet{}, dir)
	if err == nil && spec == nil {
		return nil, fmt.Errorf("no system spec found for %s; start a project with dotspec init <system-name>", path)
	}
	return spec, err
}

func governing(files *specfile.SourceSet, owner string) (*System, error) {
	paths, err := subjectChain(files, owner)
	if err != nil || len(paths) == 0 {
		return nil, err
	}
	return ReadFrom(files, paths[len(paths)-1])
}

// Associated selects the explicitly linked system, falling back to directory
// discovery only when no selection was authored. It never fetches external URLs.
func Associated(owner, source string) (*System, error) {
	return associated(&specfile.SourceSet{}, owner, source)
}

func associated(files *specfile.SourceSet, owner, source string) (*System, error) {
	data, err := files.Markdown(source)
	if err != nil {
		return nil, err
	}
	ref, explicit, err := data.SpecificationSystem()
	if err != nil {
		return nil, diagnostic.WithPath(err, source)
	}
	if !explicit {
		return governing(files, owner)
	}
	ref.Location.Path = source
	invalid := func(message string) (*System, error) {
		return nil, diagnostic.Error("relationship.specification_system", message, ref.Location)
	}
	u, err := url.Parse(ref.Destination)
	if err != nil || u.IsAbs() || u.Host != "" || strings.HasPrefix(u.Path, "/") || strings.Contains(u.Path, "\\") || u.RawQuery != "" {
		return invalid("Specification system must link to a repository-local system document.")
	}
	target := filepath.Clean(filepath.Join(filepath.Dir(source), filepath.FromSlash(u.Path)))
	if !Layout.Match(target) {
		return invalid("Specification system must identify a named .system.spec.md document.")
	}
	root, err := specfile.RepositoryRoot(owner)
	if err != nil {
		return nil, err
	}
	info, allowed, err := specfile.ReferenceTarget(target, root)
	if !allowed {
		return invalid("Specification system is outside the permitted repository boundary.")
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return invalid("Specification system must identify a regular file.")
	}
	spec, err := ReadFrom(files, target)
	if err != nil {
		return nil, err
	}
	if u.Fragment != "" && u.Fragment != spec.ID {
		targetData, err := files.Markdown(target)
		if err != nil {
			return nil, err
		}
		if u.Fragment != targetData.TitleAnchor() {
			return invalid("Specification system must identify the system itself, not an entry within it.")
		}
	}
	return spec, nil
}
