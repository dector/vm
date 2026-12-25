package blueprint

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const maxRegistryBytes = 1 << 20

// Load reads a registry from a local path or an explicit HTTPS URL.
func Load(ctx context.Context, source string) (Registry, error) {
	input, err := readSource(ctx, source)
	if err != nil {
		return nil, fmt.Errorf("load blueprint registry: %w", err)
	}
	registry, err := parse(string(input))
	if err != nil {
		return nil, fmt.Errorf("parse blueprint registry: %w", err)
	}
	return registry, nil
}

func readSource(ctx context.Context, source string) ([]byte, error) {
	if !strings.Contains(source, "://") {
		file, err := os.Open(source)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		return readRegistry(file)
	}

	u, err := url.Parse(source)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return nil, errors.New("--from expects a local path or an HTTPS URL without user info")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	client := http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if req.URL.Scheme != "https" || req.URL.User != nil {
				return errors.New("blueprint registry redirects must use HTTPS without user info")
			}
			if len(via) >= 10 {
				return errors.New("too many blueprint registry redirects")
			}
			return nil
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed: HTTP %s", resp.Status)
	}
	return readRegistry(resp.Body)
}

func readRegistry(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, maxRegistryBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxRegistryBytes {
		return nil, fmt.Errorf("registry exceeds %d bytes", maxRegistryBytes)
	}
	return b, nil
}
