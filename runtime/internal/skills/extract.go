package skills

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// extract decompresses and untars r into dest, which must already exist.
// Entries with absolute paths, entries that escape dest, and symlinks are
// rejected to guard against path-traversal attacks from untrusted archives.
func extract(r io.Reader, dest string) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("open gzip stream: %w", err)
	}
	//goland:noinspection GoUnhandledErrorResult
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read tar entry: %w", err)
		}
		target, err := safeJoin(dest, hdr.Name)
		if err != nil {
			return err
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := extractFile(tr, target, hdr.Mode); err != nil {
				return err
			}
		default:
			return fmt.Errorf("tar entry %q: unsupported type %c", hdr.Name, hdr.Typeflag)
		}
	}
}

func extractFile(r io.Reader, target string, mode int64) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, fs.FileMode(mode)&0o777)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, r); err != nil {
		_ = out.Close()
		return fmt.Errorf("write %q: %w", target, err)
	}
	return out.Close()
}

func safeJoin(dest, name string) (string, error) {
	if filepath.IsAbs(name) {
		return "", fmt.Errorf("tar entry %q: absolute path not allowed", name)
	}
	cleaned := filepath.Join(dest, name)
	if cleaned != dest && !strings.HasPrefix(cleaned, dest+string(filepath.Separator)) {
		return "", fmt.Errorf("tar entry %q: escapes destination", name)
	}
	return cleaned, nil
}
