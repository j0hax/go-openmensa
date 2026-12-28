// Package openmensa provides a Go client for the OpenMensa API.
//
// OpenMensa (https://openmensa.org) aggregates the menus of canteens and
// cafeterias, mostly in Germany. This client covers the read-only parts of
// the public v2 API: canteens, their opening days, and the meals served on
// those days.
//
// The entry point is [NewClient], which returns a [Client] exposing three
// services: [Client.Canteens], [Client.Days], and [Client.Meals]. Every
// method takes a [context.Context] and is safe for concurrent use.
//
//	client := openmensa.NewClient()
//	canteen, err := client.Canteens.Get(ctx, 7)
//	if err != nil {
//		return err
//	}
//	menu, err := client.Meals.List(ctx, canteen.ID, time.Now())
package openmensa

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	json "encoding/json/v2"
)

// modulePath is the module path of this library, used to find its own
// entry in the build information embedded in a binary.
const modulePath = "github.com/j0hax/go-openmensa/v2"

// fallbackVersion is the version reported when a binary carries no other
// version information, such as in tests and untagged source builds.
const fallbackVersion = "2.0.0"

// version is rewritten with the release tag by GoReleaser via
// -ldflags -X. It stays empty in ordinary source builds.
var version string

const (
	defaultEndpoint = "https://openmensa.org/api/v2"
	defaultTimeout  = 10 * time.Second

	// userAgentPrefix is the User-Agent prefix, without the version.
	userAgentPrefix = "go-openmensa/"
)

// resolvedVersion reports the version of this library in the running
// binary. The result is computed once and cached.
var resolvedVersion = sync.OnceValue(func() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		if v := versionFromBuildInfo(bi); v != "" {
			return v
		}
	}
	return fallbackVersion
})

// ResolvedVersion returns the version of this library as reported by the
// running binary: the release tag for binaries built by GoReleaser, the
// dependency version for library consumers, or the source default
// otherwise.
func ResolvedVersion() string {
	return resolvedVersion()
}

// versionFromBuildInfo extracts this library's version from the
// dependency list embedded in a binary, returning "" when the library is
// not a recorded dependency — which is the case when building the
// library or its CLI themselves.
func versionFromBuildInfo(bi *debug.BuildInfo) string {
	// The Go toolchain records every dependency, including this one,
	// with its exact module version.
	for _, dep := range bi.Deps {
		if dep.Path == modulePath && validBuildVersion(dep.Version) {
			return strings.TrimPrefix(dep.Version, "v")
		}
	}
	return ""
}

// validBuildVersion reports whether v is a real module version, as
// opposed to the "(devel)" placeholder used for untagged source builds.
func validBuildVersion(v string) bool {
	return v != "" && v != "(devel)"
}

// Client is the entry point for all OpenMensa API calls.
//
// Create one with [NewClient] and reuse it; a Client is safe for concurrent
// use by multiple goroutines. The zero Client is not usable.
type Client struct {
	http      *http.Client
	endpoint  string
	userAgent string

	// Canteens provides access to canteen data.
	Canteens *CanteensService
	// Days provides access to canteen opening days.
	Days *DaysService
	// Meals provides access to meal data.
	Meals *MealsService
}

// Option configures a [Client] during construction.
type Option func(*Client)

// WithHTTPClient sets the underlying HTTP client.
// Use this to supply a custom transport, proxy, or timeout.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.http = hc }
}

// WithEndpoint overrides the API base URL.
// The default is https://openmensa.org/api/v2.
func WithEndpoint(endpoint string) Option {
	return func(c *Client) { c.endpoint = endpoint }
}

// WithUserAgent overrides the User-Agent header sent with every request.
// The default is "go-openmensa/<version>".
func WithUserAgent(ua string) Option {
	return func(c *Client) { c.userAgent = ua }
}

// NewClient creates a [Client] with the given options applied.
func NewClient(opts ...Option) *Client {
	c := &Client{
		http:      &http.Client{Timeout: defaultTimeout},
		endpoint:  defaultEndpoint,
		userAgent: userAgentPrefix + resolvedVersion(),
	}
	for _, opt := range opts {
		opt(c)
	}
	c.Canteens = &CanteensService{client: c}
	c.Days = &DaysService{client: c}
	c.Meals = &MealsService{client: c}
	return c
}

// buildURL joins endpoint and path segments into a URL, optionally
// appending the given query parameters.
func buildURL(endpoint string, query url.Values, path ...string) (string, error) {
	u, err := url.JoinPath(endpoint, path...)
	if err != nil {
		return "", fmt.Errorf("build URL: %w", err)
	}
	if len(query) > 0 {
		parsed, err := url.Parse(u)
		if err != nil {
			return "", fmt.Errorf("parse URL: %w", err)
		}
		parsed.RawQuery = query.Encode()
		return parsed.String(), nil
	}
	return u, nil
}

// request performs a GET request against rawURL and returns the response.
// The caller is responsible for closing the response body. Responses with
// a status >= 400 are converted into an [*Error].
func (c *Client) request(ctx context.Context, rawURL string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", req.Method, req.URL, err)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		return nil, newError(req, resp)
	}

	return resp, nil
}

// get fetches a single JSON value from path (relative to the endpoint,
// with optional query parameters) and decodes it into out.
func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	u, err := buildURL(c.endpoint, query, path)
	if err != nil {
		return err
	}
	resp, err := c.request(ctx, u)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decodeJSON(resp, out)
}

// getPage fetches one page of a paginated list from the absolute URL
// rawURL and decodes the items into out. It returns the URL of the next
// page, or "" if this was the last page.
func (c *Client) getPage(ctx context.Context, rawURL string, out any) (string, error) {
	resp, err := c.request(ctx, rawURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if err := decodeJSON(resp, out); err != nil {
		return "", err
	}
	return nextPageURL(resp.Header.Get("Link")), nil
}

// decodeJSON verifies that resp carries JSON and decodes its body into out.
// It does not close the response body.
func decodeJSON(resp *http.Response, out any) error {
	contentType := resp.Header.Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		return fmt.Errorf("response does not appear to be JSON (content-type is %q)", contentType)
	}
	if err := json.UnmarshalRead(resp.Body, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
