package skills

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	spec "github.com/opencontainers/image-spec/specs-go"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"oras.land/oras-go/v2/content"
)

type fakeClient struct {
	resolve func(ctx context.Context, ref string) (ocispec.Descriptor, error)
	fetch   func(ctx context.Context, ref string, desc ocispec.Descriptor) (io.ReadCloser, error)
}

func (f *fakeClient) Resolve(ctx context.Context, ref string) (ocispec.Descriptor, error) {
	return f.resolve(ctx, ref)
}

func (f *fakeClient) Fetch(ctx context.Context, ref string, desc ocispec.Descriptor) (io.ReadCloser, error) {
	return f.fetch(ctx, ref, desc)
}

// buildTarGzBytes builds gzip+tar bytes containing the given files.
func buildTarGzBytes(t *testing.T, files map[string]string) []byte {
	t.Helper()

	var tarBuf bytes.Buffer
	gz := gzip.NewWriter(&tarBuf)
	tw := tar.NewWriter(gz)
	for name, contents := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(contents))}); err != nil {
			t.Fatalf("WriteHeader() error = %v", err)
		}
		if _, err := tw.Write([]byte(contents)); err != nil {
			t.Fatalf("Write() error = %v", err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("tar Close() error = %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("gzip Close() error = %v", err)
	}
	return tarBuf.Bytes()
}

func buildPackage(t *testing.T, files map[string]string) (manifestDesc ocispec.Descriptor, blobs map[string][]byte) {
	t.Helper()

	layerBytes := buildTarGzBytes(t, files)
	layerDesc := content.NewDescriptorFromBytes("application/vnd.mipe.skill.layer.v1.tar+gzip", layerBytes)

	manifest := ocispec.Manifest{
		Versioned: spec.Versioned{SchemaVersion: 2},
		MediaType: ocispec.MediaTypeImageManifest,
		Config:    content.NewDescriptorFromBytes(ocispec.MediaTypeImageConfig, []byte("{}")),
		Layers:    []ocispec.Descriptor{layerDesc},
	}
	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	manifestDesc = content.NewDescriptorFromBytes(ocispec.MediaTypeImageManifest, manifestBytes)

	blobs = map[string][]byte{
		manifestDesc.Digest.String(): manifestBytes,
		layerDesc.Digest.String():    layerBytes,
	}
	return manifestDesc, blobs
}

func fetchFromBlobs(blobs map[string][]byte) func(ctx context.Context, ref string, desc ocispec.Descriptor) (io.ReadCloser, error) {
	return func(_ context.Context, _ string, desc ocispec.Descriptor) (io.ReadCloser, error) {
		data, ok := blobs[desc.Digest.String()]
		if !ok {
			return nil, errors.New("blob not found")
		}
		return io.NopCloser(bytes.NewReader(data)), nil
	}
}

func TestPull_SkipsFetchOnCacheHit(t *testing.T) {
	t.Parallel()

	manifestDesc, _ := buildPackage(t, map[string]string{"skills/foo/SKILL.md": "hello"})
	cacheRoot := t.TempDir()
	dir := filepath.Join(cacheRoot, "sha256", manifestDesc.Digest.Encoded())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	client := &fakeClient{
		resolve: func(context.Context, string) (ocispec.Descriptor, error) { return manifestDesc, nil },
		fetch: func(context.Context, string, ocispec.Descriptor) (io.ReadCloser, error) {
			t.Fatal("Fetch was called on cache hit")
			return nil, nil
		},
	}
	got, err := Pull(context.Background(), client, cacheRoot, "example.test/org/pkg:v1")
	if err != nil {
		t.Fatalf("Pull() error = %v, want nil", err)
	}
	if got != dir {
		t.Fatalf("Pull() = %q, want %q", got, dir)
	}
}

func TestPull_FetchesAndExtractsOnCacheMiss(t *testing.T) {
	t.Parallel()

	manifestDesc, blobs := buildPackage(t, map[string]string{
		"skills/foo/SKILL.md": "# Foo",
		"skills/bar/SKILL.md": "# Bar",
	})
	cacheRoot := t.TempDir()

	client := &fakeClient{
		resolve: func(context.Context, string) (ocispec.Descriptor, error) { return manifestDesc, nil },
		fetch:   fetchFromBlobs(blobs),
	}
	dir, err := Pull(context.Background(), client, cacheRoot, "example.test/org/pkg:v1")
	if err != nil {
		t.Fatalf("Pull() error = %v, want nil", err)
	}
	wantDir := filepath.Join(cacheRoot, "sha256", manifestDesc.Digest.Encoded())
	if dir != wantDir {
		t.Fatalf("Pull() = %q, want %q", dir, wantDir)
	}
	data, err := os.ReadFile(filepath.Join(dir, "skills", "foo", "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(data) != "# Foo" {
		t.Fatalf("content = %q, want %q", data, "# Foo")
	}
}

func TestPull_ReturnsResolveError(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("registry unreachable")
	client := &fakeClient{
		resolve: func(context.Context, string) (ocispec.Descriptor, error) { return ocispec.Descriptor{}, sentinel },
	}
	_, err := Pull(context.Background(), client, t.TempDir(), "example.test/org/pkg:v1")
	var resolveErr *ResolveError
	if !errors.As(err, &resolveErr) {
		t.Fatalf("Pull() error = %T, want *ResolveError", err)
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("Pull() error = %v, want wrapping %v", err, sentinel)
	}
}

func TestPull_ReturnsFetchErrorForManifestFetchFailure(t *testing.T) {
	t.Parallel()

	manifestDesc, _ := buildPackage(t, map[string]string{"skills/foo/SKILL.md": "hello"})
	sentinel := errors.New("blob fetch failed")
	client := &fakeClient{
		resolve: func(context.Context, string) (ocispec.Descriptor, error) { return manifestDesc, nil },
		fetch: func(context.Context, string, ocispec.Descriptor) (io.ReadCloser, error) {
			return nil, sentinel
		},
	}
	_, err := Pull(context.Background(), client, t.TempDir(), "example.test/org/pkg:v1")
	var fetchErr *FetchError
	if !errors.As(err, &fetchErr) {
		t.Fatalf("Pull() error = %T, want *FetchError", err)
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("Pull() error = %v, want wrapping %v", err, sentinel)
	}
}

func TestPull_ReturnsFetchErrorOnDigestMismatch(t *testing.T) {
	t.Parallel()

	manifestDesc, blobs := buildPackage(t, map[string]string{"skills/foo/SKILL.md": "hello"})
	tampered := make(map[string][]byte, len(blobs))
	for digest, data := range blobs {
		if digest == manifestDesc.Digest.String() {
			tampered[digest] = data
			continue
		}
		tampered[digest] = append(append([]byte(nil), data...), 'X')
	}
	cacheRoot := t.TempDir()

	client := &fakeClient{
		resolve: func(context.Context, string) (ocispec.Descriptor, error) { return manifestDesc, nil },
		fetch:   fetchFromBlobs(tampered),
	}
	_, err := Pull(context.Background(), client, cacheRoot, "example.test/org/pkg:v1")
	var fetchErr *FetchError
	if !errors.As(err, &fetchErr) {
		t.Fatalf("Pull() error = %T, want *FetchError", err)
	}
	dir := filepath.Join(cacheRoot, "sha256", manifestDesc.Digest.Encoded())
	if _, statErr := os.Stat(dir); !os.IsNotExist(statErr) {
		t.Fatalf("cache dir %q should not exist after digest mismatch", dir)
	}
}

func TestPull_ReturnsFetchErrorForUnexpectedLayerCount(t *testing.T) {
	t.Parallel()

	manifest := ocispec.Manifest{
		Versioned: spec.Versioned{SchemaVersion: 2},
		MediaType: ocispec.MediaTypeImageManifest,
		Config:    content.NewDescriptorFromBytes(ocispec.MediaTypeImageConfig, []byte("{}")),
		Layers:    nil,
	}
	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	manifestDesc := content.NewDescriptorFromBytes(ocispec.MediaTypeImageManifest, manifestBytes)
	blobs := map[string][]byte{manifestDesc.Digest.String(): manifestBytes}

	client := &fakeClient{
		resolve: func(context.Context, string) (ocispec.Descriptor, error) { return manifestDesc, nil },
		fetch:   fetchFromBlobs(blobs),
	}
	_, err = Pull(context.Background(), client, t.TempDir(), "example.test/org/pkg:v1")
	var fetchErr *FetchError
	if !errors.As(err, &fetchErr) {
		t.Fatalf("Pull() error = %T, want *FetchError", err)
	}
}
