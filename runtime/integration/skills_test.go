package integration_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"oras.land/oras-go/v2"
	"oras.land/oras-go/v2/registry/remote"
	"oras.land/oras-go/v2/registry/remote/auth"
)

var skillsSequence atomic.Uint64

// skillsFixtureCert generates a self-signed certificate valid for the
// registry's docker network alias, and for loopback access from the host,
// returning the PEM-encoded cert and key plus a pool trusting it.
func skillsFixtureCert(t *testing.T) (certPEM, keyPEM []byte, pool *x509.CertPool) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey() error = %v", err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "registry"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"registry", "localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("CreateCertificate() error = %v", err)
	}
	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyBytes, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatalf("MarshalECPrivateKey() error = %v", err)
	}
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyBytes})

	pool = x509.NewCertPool()
	if !pool.AppendCertsFromPEM(certPEM) {
		t.Fatal("failed to add fixture certificate to pool")
	}
	return certPEM, keyPEM, pool
}

func skillsNetworkName(t *testing.T) string {
	t.Helper()

	pid := strconv.Itoa(os.Getpid())
	tag := strconv.FormatUint(skillsSequence.Add(1), 10)
	name := "mipe-skills-integration-" + pid + "-" + tag
	if output, err := exec.Command("docker", "network", "create", name).CombinedOutput(); err != nil {
		t.Fatalf("docker network create: %v\n%s", err, output)
	}
	t.Cleanup(func() {
		if output, err := exec.Command("docker", "network", "rm", name).CombinedOutput(); err != nil {
			t.Errorf("docker network rm: %v\n%s", err, output)
		}
	})
	return name
}

// startSkillsRegistry starts a TLS-enabled OCI registry container,
// aliased as "registry" on network, and returns the host-mapped
// port for pushing fixtures from the test process.
func startSkillsRegistry(t *testing.T, network string, certPEM, keyPEM []byte) string {
	t.Helper()

	pid := strconv.Itoa(os.Getpid())
	tag := strconv.FormatUint(skillsSequence.Add(1), 10)
	name := "mipe-skills-registry-" + pid + "-" + tag

	args := []string{
		"create", "--pull=never", "--name", name,
		"--network", network, "--network-alias", "registry",
		"-p", "127.0.0.1::5000",
		"-e", "REGISTRY_HTTP_TLS_CERTIFICATE=/registry.crt",
		"-e", "REGISTRY_HTTP_TLS_KEY=/registry.key",
		"registry:2",
	}
	if output, err := exec.Command("docker", args...).CombinedOutput(); err != nil {
		t.Fatalf("docker %s: %v\n%s", strings.Join(args, " "), err, output)
	}
	t.Cleanup(func() {
		if output, err := exec.Command("docker", "rm", "--force", name).CombinedOutput(); err != nil {
			t.Errorf("docker rm registry: %v\n%s", err, output)
		}
	})
	copyFileToContainer(t, name, "/registry.crt", string(certPEM))
	copyFileToContainer(t, name, "/registry.key", string(keyPEM))

	if output, err := exec.Command("docker", "start", name).CombinedOutput(); err != nil {
		t.Fatalf("docker start registry: %v\n%s", err, output)
	}
	output, err := exec.Command("docker", "port", name, "5000/tcp").CombinedOutput()
	if err != nil {
		t.Fatalf("docker port registry: %v\n%s", err, output)
	}
	_, port, err := net.SplitHostPort(strings.TrimSpace(strings.Split(string(output), "\n")[0]))
	if err != nil {
		t.Fatalf("parse published port from %q: %v", output, err)
	}
	return port
}

func waitForSkillsRegistry(t *testing.T, addr string, pool *x509.CertPool) {
	t.Helper()

	deadline := time.Now().Add(15 * time.Second)
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}}}
	for time.Now().Before(deadline) {
		resp, err := client.Get("https://" + addr + "/v2/")
		if err == nil {
			_ = resp.Body.Close()
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("registry at %s did not become ready in time", addr)
}

// buildSkillsFixtureLayer builds gzip+tar bytes for a single-skill package.
func buildSkillsFixtureLayer(t *testing.T) []byte {
	t.Helper()

	var tarBuf bytes.Buffer
	gz := gzip.NewWriter(&tarBuf)
	tw := tar.NewWriter(gz)
	files := map[string]string{"skills/foo/SKILL.md": "# Foo\n"}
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

// pushSkillsFixture pushes a single-layer skill package to the registry
// reachable at hostAddr (e.g. "127.0.0.1:<port>"), tagged "v1".
func pushSkillsFixture(t *testing.T, hostAddr string, pool *x509.CertPool) {
	t.Helper()

	repo, err := remote.NewRepository(hostAddr + "/org/pkg")
	if err != nil {
		t.Fatalf("NewRepository() error = %v", err)
	}
	repo.Client = &auth.Client{
		Client: &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}}},
	}
	ctx := context.Background()
	layerBytes := buildSkillsFixtureLayer(t)
	layerDesc, err := oras.PushBytes(ctx, repo, "application/vnd.mipe.skill.layer.v1.tar+gzip", layerBytes)
	if err != nil {
		t.Fatalf("PushBytes() error = %v", err)
	}
	manifestDesc, err := oras.PackManifest(ctx, repo, oras.PackManifestVersion1_0, "application/vnd.mipe.skill.package.v1+json", oras.PackManifestOptions{
		Layers: []ocispec.Descriptor{layerDesc},
		ManifestAnnotations: map[string]string{
			ocispec.AnnotationCreated: time.Now().UTC().Format(time.RFC3339),
		},
	})
	if err != nil {
		t.Fatalf("PackManifest() error = %v", err)
	}
	if _, err := oras.Tag(ctx, repo, manifestDesc.Digest.String(), "v1"); err != nil {
		t.Fatalf("Tag() error = %v", err)
	}
}

func TestSkillPackageInstalledDuringPrepare(t *testing.T) {
	certPEM, keyPEM, pool := skillsFixtureCert(t)
	network := skillsNetworkName(t)
	port := startSkillsRegistry(t, network, certPEM, keyPEM)
	waitForSkillsRegistry(t, "127.0.0.1:"+port, pool)
	pushSkillsFixture(t, "127.0.0.1:"+port, pool)

	finalScript := `
		test -f "$AGENT_HOME/skills/foo/SKILL.md"
		test "$(stat -c %u:%g "$AGENT_HOME/skills/foo/SKILL.md")" = 1000:1000
		grep -q '# Foo' "$AGENT_HOME/skills/foo/SKILL.md"
		echo skill-package-installed
	`
	command := mipeCommand(defaultConfigPath(), finalScript)
	result := runContainer(t, containerSpec{
		network: network,
		files: map[string]string{
			"/usr/local/share/ca-certificates/mipe-skills-test.crt": string(certPEM),
			"/tmp/mipe.yml": "skills:\n  - registry:5000/org/pkg:v1\n",
		},
		command: rootSetup(`
			update-ca-certificates >/dev/null
			install -d -m 0755 -o 1000 -g 1000 /workspace/.mipe
			install -m 0644 /tmp/mipe.yml /workspace/.mipe/mipe.yml
		`, command),
	})
	result.requireSuccess(t)
	result.requireOutput(t, "skill-package-installed")
}
