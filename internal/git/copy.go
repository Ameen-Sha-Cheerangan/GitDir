package git

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// place copies src to dest, creating parent directories. If dest did not
// exist, a failed copy is removed again.
func place(ctx context.Context, src, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	_, statErr := os.Lstat(dest)
	isNew := errors.Is(statErr, os.ErrNotExist)

	// The user may have pointed dest at a symlink to a directory on purpose.
	// Symlinks further down are never followed.
	if !isNew {
		if resolved, err := filepath.EvalSymlinks(dest); err == nil {
			if info, err := os.Stat(resolved); err == nil && info.IsDir() {
				dest = resolved
			}
		}
	}

	err := copyTree(ctx, src, dest, true)
	if err != nil && isNew {
		os.RemoveAll(dest)
	}
	return err
}

// copyTree copies a file, symlink or directory, merging into directories that
// already exist. At the root it skips git's own .git directory.
func copyTree(ctx context.Context, src, dest string, root bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	existing, err := os.Lstat(dest)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	if !info.IsDir() {
		if existing != nil && existing.IsDir() {
			return fmt.Errorf("cannot replace directory '%s' with a file", dest)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return copySymlink(src, dest, existing != nil)
		}
		return copyFile(src, dest, info.Mode().Perm())
	}

	if existing == nil {
		if err := os.Mkdir(dest, 0o755); err != nil {
			return err
		}
	} else if !existing.IsDir() {
		// This includes symlinks: following one planted by an earlier
		// download could write outside the destination.
		return fmt.Errorf("cannot replace '%s' with a directory", dest)
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if root && e.Name() == ".git" {
			continue
		}
		if err := copyTree(ctx, filepath.Join(src, e.Name()), filepath.Join(dest, e.Name()), false); err != nil {
			return err
		}
	}
	return nil
}

func copySymlink(src, dest string, replace bool) error {
	target, err := os.Readlink(src)
	if err != nil {
		return err
	}
	if replace {
		if err := os.Remove(dest); err != nil {
			return err
		}
	}
	return os.Symlink(target, dest)
}

// copyFile writes to a temporary file and renames it, so an existing file is
// replaced whole or not at all, and an existing symlink is not followed.
func copyFile(src, dest string, perm os.FileMode) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.CreateTemp(filepath.Dir(dest), ".gitdir-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			out.Close()
			os.Remove(out.Name())
		}
	}()
	if _, err = io.Copy(out, in); err != nil {
		return err
	}
	if err = out.Close(); err != nil {
		return err
	}
	if err = os.Chmod(out.Name(), perm); err != nil {
		return err
	}
	return os.Rename(out.Name(), dest)
}
