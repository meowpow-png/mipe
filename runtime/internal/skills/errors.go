package skills

import "fmt"

// ResolveError indicates a skill package reference
// could not be resolved to a manifest digest.
type ResolveError struct {
	Reference string
	Err       error
}

func (err *ResolveError) Error() string {
	return fmt.Sprintf("resolve skill package %q: %v", err.Reference, err.Err)
}

func (err *ResolveError) Unwrap() error {
	return err.Err
}

// FetchError indicates a resolved skill package
// could not be fetched, verified, or extracted.
type FetchError struct {
	Reference string
	Err       error
}

func (err *FetchError) Error() string {
	return fmt.Sprintf("fetch skill package %q: %v", err.Reference, err.Err)
}

func (err *FetchError) Unwrap() error {
	return err.Err
}
