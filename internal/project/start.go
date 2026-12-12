package project

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/dotspec-md/dotspec/internal/specdoc"
	"github.com/dotspec-md/dotspec/internal/specfile"
	"github.com/dotspec-md/dotspec/internal/system"
)

type Created struct {
	Name, Manifest, System string
	Enclosing              *specfile.Project
}

// AddAgentInstructions seeds an ordinary project-owned section once, after the
// manifest and system exist. A false result asks the contributor to review it.
func (p Created) AddAgentInstructions() (added bool) {
	report := specdoc.SystemReportPath(filepath.ToSlash(p.System))
	section := "## System specification\n\n" +
		"Start with the [system specification](<" + report + ">) when planning, implementing or reviewing behavior changes. Follow its links to governing sources and verification procedures.\n\n" +
		"The specification may cover only part of the project. Preserve existing authoritative sources and record each decision in the source that owns it.\n\n" +
		"After editing specification sources, run `dotspec build` and `dotspec check` from the project root. Keep generated reports with their sources. Use `dotspec docs` for authoring guidance.\n"
	dir := filepath.Dir(p.Manifest)
	file := filepath.Join(dir, "AGENTS.md")
	info, err := os.Lstat(file)
	if errors.Is(err, os.ErrNotExist) {
		_, err := specfile.Create(dir, "AGENTS.md", section)
		return err == nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0222 == 0 {
		return false
	}
	// Inspect and append through the same handle. Never replace an existing
	// file or follow a symlink that took its place.
	f, err := os.OpenFile(file, os.O_RDWR|os.O_APPEND, 0)
	if err != nil {
		return false
	}
	defer func() {
		if f.Close() != nil {
			added = false
		}
	}()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return false
	}
	data, err := io.ReadAll(f)
	if err != nil || bytes.IndexByte(data, 0) >= 0 || bytes.Contains(data, []byte(report)) {
		return false
	}
	// A lone path may be a symlink checked out as plain text.
	if !bytes.ContainsAny(data, "\r\n") && bytes.HasSuffix(data, []byte(".md")) {
		return false
	}
	md := specfile.NewMarkdown(data)
	if md.InvalidUTF8 || md.MetadataError != nil || md.AnchorReferences().Anchors["system-specification"] {
		return false
	}
	if len(data) != 0 && !bytes.HasSuffix(md.Source, []byte("\n\n")) {
		section = "\n" + section
		if !bytes.HasSuffix(data, []byte("\n")) {
			section = "\n" + section
		}
	}
	if bytes.Contains(data, []byte("\r\n")) {
		section = strings.ReplaceAll(section, "\n", "\r\n")
	}
	// An open code fence or HTML comment can hide an appended section.
	if !specfile.NewMarkdown(append(data, section...)).AnchorReferences().Anchors["system-specification"] {
		return false
	}
	_, err = f.WriteString(section)
	return err == nil
}

func Start(dir, title, name string) (Created, error) {
	if name == "" {
		name = specfile.NameSlug(title)
		if name != "" && !specfile.ValidProjectName(name) {
			return Created{}, fmt.Errorf("invalid project name %q derived from the system name; choose one with --name", name)
		}
	}
	// Inspect the enclosing manifest before creating either file.
	enclosing, err := specfile.EnclosingProject(dir)
	if err != nil {
		return Created{}, err
	}
	manifest, root, err := system.InitProject(dir, title, name)
	if err != nil {
		return Created{}, err
	}
	return Created{Name: name, Manifest: manifest, System: root, Enclosing: enclosing}, nil
}
