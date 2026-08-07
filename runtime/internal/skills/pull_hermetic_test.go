package skills

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	spec "github.com/opencontainers/image-spec/specs-go"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"oras.land/oras-go/v2/content"
	"oras.land/oras-go/v2/registry/remote/auth"
)

const (
	hermeticRepoName = "org/pkg"
	hermeticTag      = "v1"
	hermeticUsername = "skills-user"
	hermeticPassword = "skills-pass"
)

// hermeticContent bundles a single-layer skill package manifest and its
// blob content for use as fixtures in hermeticServer.
type hermeticContent struct {
	manifestDesc  ocispec.Descriptor
	layerDesc     ocispec.Descriptor
	manifestBytes []byte
	layerBytes    []byte
}

func hermeticManifest(t *testing.T) hermeticContent {
	t.Helper()

	layerBytes := buildTarGzBytes(t, map[string]string{"skills/foo/SKILL.md": "# Foo"})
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
	manifestDesc := content.NewDescriptorFromBytes(ocispec.MediaTypeImageManifest, manifestBytes)

	return hermeticContent{
		manifestDesc:  manifestDesc,
		layerDesc:     layerDesc,
		manifestBytes: manifestBytes,
		layerBytes:    layerBytes,
	}
}

// hermeticServer starts a TLS test server implementing OCI distribution
// API to resolve and fetch a single tagged skill package, requiring
// Basic auth. It reports whether an authenticated request was observed.
func hermeticServer(t *testing.T, pkg hermeticContent) (server *httptest.Server, authObserved *bool) {
	t.Helper()

	observed := false
	server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != hermeticUsername || pass != hermeticPassword {
			w.Header().Set("WWW-Authenticate", `Basic realm="skills-test"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		observed = true

		isManifestPath := r.URL.Path == fmt.Sprintf("/v2/%s/manifests/%s", hermeticRepoName, hermeticTag) ||
			r.URL.Path == fmt.Sprintf("/v2/%s/manifests/%s", hermeticRepoName, pkg.manifestDesc.Digest.String())
		isBlobPath := r.URL.Path == fmt.Sprintf("/v2/%s/blobs/%s", hermeticRepoName, pkg.layerDesc.Digest.String())

		switch {
		case isManifestPath && r.Method == http.MethodHead:
			w.Header().Set("Content-Type", ocispec.MediaTypeImageManifest)
			w.Header().Set("Docker-Content-Digest", pkg.manifestDesc.Digest.String())
			w.Header().Set("Content-Length", fmt.Sprint(len(pkg.manifestBytes)))
		case isManifestPath && r.Method == http.MethodGet:
			w.Header().Set("Content-Type", ocispec.MediaTypeImageManifest)
			w.Header().Set("Docker-Content-Digest", pkg.manifestDesc.Digest.String())
			_, _ = w.Write(pkg.manifestBytes)
		case isBlobPath && r.Method == http.MethodGet:
			w.Header().Set("Content-Type", pkg.layerDesc.MediaType)
			w.Header().Set("Docker-Content-Digest", pkg.layerDesc.Digest.String())
			_, _ = w.Write(pkg.layerBytes)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	return server, &observed
}

func hermeticHost(t *testing.T, serverURL string) string {
	t.Helper()

	u, err := url.Parse(serverURL)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}
	return u.Host
}

func TestPull_HermeticRegistryRoundTrip(t *testing.T) {
	t.Parallel()

	pkg := hermeticManifest(t)
	server, authObserved := hermeticServer(t, pkg)
	defer server.Close()

	host := hermeticHost(t, server.URL)
	client := &registryClient{authClient: &auth.Client{
		Client:     server.Client(),
		Credential: auth.StaticCredential(host, auth.Credential{Username: hermeticUsername, Password: hermeticPassword}),
	}}
	cacheRoot := t.TempDir()
	ref := fmt.Sprintf("%s/%s:%s", host, hermeticRepoName, hermeticTag)

	dir, err := Pull(context.Background(), client, cacheRoot, ref)
	if err != nil {
		t.Fatalf("Pull() error = %v, want nil", err)
	}
	wantDir := filepath.Join(cacheRoot, "sha256", pkg.manifestDesc.Digest.Encoded())
	if dir != wantDir {
		t.Fatalf("Pull() = %q, want %q", dir, wantDir)
	}
	if !*authObserved {
		t.Fatal("no authenticated request observed; credentials were not sent")
	}
	data, err := os.ReadFile(filepath.Join(dir, "skills", "foo", "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(data) != "# Foo" {
		t.Fatalf("content = %q, want %q", data, "# Foo")
	}
}

func TestPull_HermeticRegistryDigestMismatchSurfacesError(t *testing.T) {
	t.Parallel()

	pkg := hermeticManifest(t)
	pkg.layerBytes = append(append([]byte(nil), pkg.layerBytes...), 'X')
	server, _ := hermeticServer(t, pkg)
	defer server.Close()

	host := hermeticHost(t, server.URL)
	client := &registryClient{authClient: &auth.Client{
		Client:     server.Client(),
		Credential: auth.StaticCredential(host, auth.Credential{Username: hermeticUsername, Password: hermeticPassword}),
	}}

	ref := fmt.Sprintf("%s/%s:%s", host, hermeticRepoName, hermeticTag)
	_, err := Pull(context.Background(), client, t.TempDir(), ref)
	var fetchErr *FetchError
	if !errors.As(err, &fetchErr) {
		t.Fatalf("Pull() error = %T, want *FetchError", err)
	}
}
