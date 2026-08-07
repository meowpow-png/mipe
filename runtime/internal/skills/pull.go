package skills

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"oras.land/oras-go/v2/content"
)

// CacheRoot is the fixed, content-addressed
// cache directory for extracted skill packages.
const CacheRoot = "/opt/mipe/cache/skills"

// Pull resolves ref and, fetches, verifies, decompresses,
// and extracts it into CacheRoot's digest-addressed cache directory.
// It returns the cache directory path. A cache hit skips network entirely.
func Pull(ctx context.Context, client Client, cacheRoot, ref string) (string, error) {
	manifestDesc, err := client.Resolve(ctx, ref)
	if err != nil {
		return "", &ResolveError{Reference: ref, Err: err}
	}
	digestsDir := filepath.Join(cacheRoot, "sha256")
	dir := filepath.Join(digestsDir, manifestDesc.Digest.Encoded())
	if _, err := os.Stat(dir); err == nil {
		return dir, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	manifest, err := fetchManifest(ctx, client, ref, manifestDesc)
	if err != nil {
		return "", &FetchError{Reference: ref, Err: err}
	}
	if len(manifest.Layers) != 1 {
		return "", &FetchError{Reference: ref, Err: fmt.Errorf("expected exactly one layer, got %d", len(manifest.Layers))}
	}
	layerDesc := manifest.Layers[0]

	layerReader, err := client.Fetch(ctx, ref, layerDesc)
	if err != nil {
		return "", &FetchError{Reference: ref, Err: err}
	}
	//goland:noinspection GoUnhandledErrorResult
	defer layerReader.Close()
	verified := content.NewVerifyReader(layerReader, layerDesc)

	if err := os.MkdirAll(digestsDir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(digestsDir, "pull-*")
	if err != nil {
		return "", err
	}
	//goland:noinspection GoUnhandledErrorResult
	defer os.RemoveAll(tmp)

	if err := extract(verified, tmp); err != nil {
		return "", &FetchError{Reference: ref, Err: err}
	}
	if err := verified.Verify(); err != nil {
		return "", &FetchError{Reference: ref, Err: err}
	}
	if err := os.Rename(tmp, dir); err != nil {
		if _, statErr := os.Stat(dir); statErr == nil {
			return dir, nil
		}
		return "", err
	}
	return dir, nil
}

func fetchManifest(ctx context.Context, client Client, ref string, desc ocispec.Descriptor) (ocispec.Manifest, error) {
	rc, err := client.Fetch(ctx, ref, desc)
	if err != nil {
		return ocispec.Manifest{}, err
	}
	//goland:noinspection GoUnhandledErrorResult
	defer rc.Close()

	verified := content.NewVerifyReader(rc, desc)
	var manifest ocispec.Manifest
	if err := json.NewDecoder(verified).Decode(&manifest); err != nil {
		return ocispec.Manifest{}, err
	}
	if err := verified.Verify(); err != nil {
		return ocispec.Manifest{}, err
	}
	return manifest, nil
}
