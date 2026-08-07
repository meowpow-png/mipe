package skills

import (
	"context"
	"io"
	"net/http"
	"os"

	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"oras.land/oras-go/v2/registry/remote"
	"oras.land/oras-go/v2/registry/remote/auth"
	"oras.land/oras-go/v2/registry/remote/credentials"
)

// AuthConfigPath is the Docker-format credential file consulted for
// registry authentication. Its absence means anonymous pulls are used.
const AuthConfigPath = "/mipe/config.json"

// Client resolves and fetches OCI skill package artifacts.
type Client interface {
	// Resolve resolves ref (a tag or digest reference) to its manifest escriptor.
	Resolve(ctx context.Context, ref string) (ocispec.Descriptor, error)
	// Fetch fetches the content addressed by desc within the repository identified by ref.
	Fetch(ctx context.Context, ref string, desc ocispec.Descriptor) (io.ReadCloser, error)
}

// NewClient builds a Client backed, authenticating with AuthConfigPath if present.
func NewClient() (Client, error) {
	authClient := &auth.Client{Client: http.DefaultClient, Cache: auth.NewCache()}

	if _, err := os.Stat(AuthConfigPath); err == nil {
		store, err := credentials.NewFileStore(AuthConfigPath)
		if err != nil {
			return nil, err
		}
		authClient.Credential = credentials.Credential(store)
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return &registryClient{authClient: authClient}, nil
}

type registryClient struct {
	authClient *auth.Client
}

func (c *registryClient) Resolve(ctx context.Context, ref string) (ocispec.Descriptor, error) {
	repo, err := c.repository(ref)
	if err != nil {
		return ocispec.Descriptor{}, err
	}
	return repo.Resolve(ctx, ref)
}

func (c *registryClient) Fetch(ctx context.Context, ref string, desc ocispec.Descriptor) (io.ReadCloser, error) {
	repo, err := c.repository(ref)
	if err != nil {
		return nil, err
	}
	return repo.Fetch(ctx, desc)
}

func (c *registryClient) repository(ref string) (*remote.Repository, error) {
	repo, err := remote.NewRepository(ref)
	if err != nil {
		return nil, err
	}
	repo.Client = c.authClient
	return repo, nil
}
