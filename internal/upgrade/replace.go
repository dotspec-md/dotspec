package upgrade

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func verify(ctx context.Context, path, tag string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "--version").Output()
	if err != nil {
		return fmt.Errorf("cannot run %s: %w", path, err)
	}
	if !strings.HasPrefix(string(out), "dotspec "+tag[1:]+" (") {
		return fmt.Errorf("%s did not report the expected version %s", path, tag)
	}
	return nil
}

func replace(ctx context.Context, exe string, original os.FileInfo, tag string) error {
	dir := filepath.Dir(exe)
	// Exclusive staging also serializes concurrent upgrades on the same volume.
	stage := filepath.Join(dir, ".upgrade")
	if err := os.Mkdir(stage, 0700); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("another upgrade is in progress or was interrupted. Check %s before retrying", stage)
		}
		return err
	}
	defer func() { _ = os.RemoveAll(stage) }()
	candidate := filepath.Join(stage, filepath.Base(exe))
	if err := fetch(ctx, tag, candidate); err != nil {
		return err
	}
	if err := verify(ctx, candidate, tag); err != nil {
		return err
	}
	sum, err := digest(candidate)
	if err != nil {
		return err
	}
	next := filepath.Join(stage, receipt)
	if err = os.WriteFile(next, []byte(sum+"\n"), 0600); err != nil {
		return err
	}
	if info, ok := standalone(exe); !ok || !os.SameFile(info, original) {
		return errors.New("installation changed during upgrade. Run the command again")
	}

	// Keep the backup outside staging in case rollback itself fails. Windows
	// permits renaming the running image but can retain it until process exit.
	backup := filepath.Join(dir, ".dotspec.previous")
	if runtime.GOOS == "windows" {
		if err = os.Remove(backup); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err = os.Rename(exe, backup); err != nil {
			return err
		}
	} else if err = os.Link(exe, backup); err != nil {
		return err
	}
	if err = os.Rename(candidate, exe); err != nil {
		if runtime.GOOS != "windows" {
			_ = os.Remove(backup)
			return err
		}
	} else if err = verify(ctx, exe, tag); err == nil {
		err = os.Rename(next, filepath.Join(dir, receipt))
	}
	if err != nil {
		if restore := os.Rename(backup, exe); restore != nil {
			return fmt.Errorf("upgrade failed: %w. Cannot restore %s from %s: %v", err, exe, backup, restore)
		}
		return fmt.Errorf("restored the previous version after upgrade failed: %w", err)
	}
	_ = os.Remove(backup)
	return nil
}
