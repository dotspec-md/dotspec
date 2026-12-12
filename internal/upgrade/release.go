package upgrade

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed signing-key.txt
var signingKey string

// The standalone installers use system tools. Keep curl confined to
// transport and verify all executable content here before extraction.
func download(ctx context.Context, url string, limit int64) ([]byte, error) {
	name := "curl"
	if runtime.GOOS == "windows" {
		name = "curl.exe"
	}
	// Allow a slow archive transfer to finish while bounding stalled requests.
	timeout := "30"
	if limit > 1<<20 {
		timeout = "600"
	}
	cmd := exec.CommandContext(ctx, name, "--disable", "--proto", "=https", "--proto-redir", "=https",
		"--fail", "--silent", "--show-error", "--location", "--max-redirs", "8",
		"--connect-timeout", "10", "--speed-limit", "100", "--speed-time", "30", "--max-time", timeout, url)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, fmt.Errorf("upgrade requires %s. Install it or add it to PATH and retry", name)
		}
		return nil, fmt.Errorf("cannot run %s to check for upgrades: %w", name, err)
	}
	data, readErr := io.ReadAll(io.LimitReader(out, limit+1))
	_ = out.Close()
	err = cmd.Wait()
	if readErr != nil {
		return nil, readErr
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("download too large: %s", url)
	}
	if err != nil {
		reason := strings.TrimSpace(stderr.String())
		if detail, ok := strings.CutPrefix(reason, "curl: ("); ok {
			_, reason, _ = strings.Cut(detail, ") ")
		}
		if reason == "" {
			reason = err.Error()
		}
		return nil, fmt.Errorf("could not download %s: %s. Check your connection and retry", url, reason)
	}
	return data, nil
}

func fetch(ctx context.Context, tag, dest string) error {
	base := releases + "download/" + tag + "/"
	checksums, err := download(ctx, base+"checksums.txt", 1<<20)
	if err != nil {
		return err
	}
	sig, err := download(ctx, base+"checksums.txt.sig", ed25519.SignatureSize)
	if err != nil {
		return err
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(signingKey))
	if err != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, checksums, sig) {
		return errors.New("release checksum signature verification failed")
	}
	ext := ".tar.gz"
	if runtime.GOOS == "windows" {
		ext = ".zip"
	}
	name := fmt.Sprintf("dotspec_%s_%s_%s%s", tag[1:], runtime.GOOS, runtime.GOARCH, ext)
	var want []byte
	for line := range strings.SplitSeq(string(checksums), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || fields[1] != name {
			continue
		}
		if want != nil {
			return fmt.Errorf("duplicate checksum for %s", name)
		}
		want, err = hex.DecodeString(fields[0])
		if err != nil || len(want) != sha256.Size {
			return fmt.Errorf("invalid checksum for %s", name)
		}
	}
	if want == nil {
		return fmt.Errorf("no signed checksum for %s", name)
	}
	data, err := download(ctx, base+name, 64<<20)
	if err != nil {
		return err
	}
	got := sha256.Sum256(data)
	if !bytes.Equal(got[:], want) {
		return fmt.Errorf("checksum mismatch for %s", name)
	}
	return extract(data, dest)
}

// Only copy the single, regular top-level executable to our own filename.
func extract(data []byte, dest string) error {
	name := filepath.Base(dest)
	var src io.Reader
	if runtime.GOOS == "windows" {
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return err
		}
		for _, file := range z.File {
			if file.Name != name || !file.Mode().IsRegular() {
				continue
			}
			f, err := file.Open()
			if err != nil {
				return err
			}
			defer func() { _ = f.Close() }()
			src = f
			break
		}
	} else {
		gz, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return err
		}
		defer func() { _ = gz.Close() }()
		tr := tar.NewReader(gz)
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			if h.Name == name && h.Typeflag == tar.TypeReg {
				src = tr
				break
			}
		}
	}
	if src == nil {
		return fmt.Errorf("archive contains no regular %s", name)
	}
	file, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0755)
	if err != nil {
		return err
	}
	const maxSize = 128 << 20
	n, err := io.Copy(file, io.LimitReader(src, maxSize+1))
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if n > maxSize {
		return errors.New("release executable too large")
	}
	return closeErr
}
