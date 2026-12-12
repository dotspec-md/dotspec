// Package upgrade updates the running standalone installation of dotspec.
package upgrade

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/mod/semver"
)

const (
	installGuide = "https://dotspec.md/get-started/install"
	versionURL   = "https://dotspec.md/cli-version"
	releases     = "https://github.com/dotspec-md/dotspec/releases/"
)

type Result struct {
	Status       string  `json:"status"`
	Method       string  `json:"method"`
	Executable   string  `json:"executable"`
	Current      string  `json:"current"`
	Target       *string `json:"target"`
	Guidance     string  `json:"guidance,omitempty"`
	ReleaseNotes string  `json:"release_notes,omitempty"`
}

// Method hints can only decline an upgrade. Only an installer receipt at
// the standalone location grants permission to replace a particular binary.
func Run(ctx context.Context, current, method string, preview bool) (Result, error) {
	exe, err := os.Executable()
	if err != nil {
		return Result{}, err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return Result{}, err
	}
	r := Result{Current: current, Executable: exe, Method: method, Status: "external"}
	switch method {
	case "homebrew":
		r.Guidance = "Homebrew manages this installation.\n  brew upgrade dotspec"
	case "npm":
		tag := "latest"
		if pre := semver.Prerelease("v" + current); pre != "" {
			tag, _, _ = strings.Cut(pre[1:], ".")
			if strings.Trim(tag, "0123456789") == "" {
				tag = "next"
			}
		}
		r.Guidance = fmt.Sprintf("npm manages this copy. Update project dependencies with the project package manager.\nFor a global installation, run npm install --global dotspec@%s\nFor one-time use, run npx dotspec@%s", tag, tag)
	case "go":
		r.Guidance = "Choose a release tag from " + installGuide + ". Replace TAG with that version.\n  go install github.com/dotspec-md/dotspec@TAG"
	case "development":
		r.Guidance = "This is a development build. Rebuild it from source."
	default:
		r.Method = "manual"
		r.Guidance = "Use your original installation method or download a verified archive from " + installGuide
		if release("v"+current) && !strings.Contains(current, "-SNAPSHOT-") {
			if info, ok := standalone(exe); ok {
				return r.upgrade(ctx, info, preview)
			} else if info != nil {
				r.Method = "unknown"
				r.Guidance = "The standalone installation receipt is missing or does not match this executable. To repair a standalone installation, rerun the installer from " + installGuide
			}
		}
	}
	if !preview {
		return r, fmt.Errorf("cannot self-upgrade %s\n%s", exe, r.Guidance)
	}
	return r, nil
}

func release(tag string) bool {
	return semver.IsValid(tag) && semver.Canonical(tag) == tag
}

func (r Result) upgrade(ctx context.Context, info os.FileInfo, preview bool) (Result, error) {
	r.Method, r.Guidance = "standalone", ""
	data, err := download(ctx, versionURL, 256)
	if err != nil {
		return r, err
	}
	tag := strings.TrimSpace(string(data))
	if !release(tag) {
		return r, errors.New("invalid public release tag from " + versionURL)
	}
	current := "v" + r.Current
	if semver.Prerelease(current) == "" && semver.Prerelease(tag) != "" {
		return r, errors.New("the public release is a prerelease. Keeping the installed stable version")
	}
	target := tag[1:]
	r.Target = &target
	switch semver.Compare(current, tag) {
	case 0:
		r.Status = "current"
	case 1:
		r.Status = "ahead"
	default:
		r.Status = "available"
		r.ReleaseNotes = releases + "tag/" + tag
		if !preview {
			if err := replace(ctx, r.Executable, info, tag); err != nil {
				return r, err
			}
			r.Status = "upgraded"
		}
	}
	return r, nil
}

const receipt = ".dotspec.sha256"

// Return file identity for the expected standalone path even if its receipt
// no longer matches. Only a verified receipt allows replacement.
func standalone(exe string) (os.FileInfo, bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, false
	}
	root := filepath.Join(home, ".dotspec")
	name := "dotspec"
	if runtime.GOOS == "windows" {
		base := os.Getenv("LOCALAPPDATA")
		if !filepath.IsAbs(base) {
			return nil, false
		}
		root = filepath.Join(base, "dotspec")
		name += ".exe"
	}
	dir := filepath.Join(root, "bin")
	if !filepath.IsAbs(dir) {
		return nil, false
	}
	for _, d := range []string{root, dir} {
		if info, err := os.Lstat(d); err != nil || !info.IsDir() {
			return nil, false
		}
	}
	dest := filepath.Join(dir, name)
	info, err := os.Lstat(dest)
	if err != nil || !info.Mode().IsRegular() {
		return nil, false
	}
	resolved, err := filepath.EvalSymlinks(dest)
	if err != nil || resolved != exe {
		return nil, false
	}
	path := filepath.Join(dir, receipt)
	if file, err := os.Lstat(path); err != nil || !file.Mode().IsRegular() || file.Size() > 128 {
		return info, false
	}
	want, err := os.ReadFile(path)
	if err != nil {
		return info, false
	}
	got, err := digest(exe)
	return info, err == nil && strings.EqualFold(strings.TrimSpace(string(want)), got)
}

func digest(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	hash := sha256.New()
	_, err = io.Copy(hash, file)
	return hex.EncodeToString(hash.Sum(nil)), err
}
