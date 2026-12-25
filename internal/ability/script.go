package ability

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	maxScriptRequests = 10
	maxScriptBytes    = 1 << 20
	scriptTimeout     = 30 * time.Second
)

// Only unwrap a standalone curl-to-bash command with download-only options.
var curlBashWrapper = regexp.MustCompile(`^curl[ \t]+(?:(?:-[fsSL]+|--(?:fail|silent|show-error|location))[ \t]+)*(?:--[ \t]+)?(?:"([^"\s]+)"|'([^'\s]+)'|([^\s"'|]+))[ \t]*\|[ \t]*bash$`)

// ResolveScript downloads a script from a URL or a standalone curl-to-bash
// wrapper. HTTP redirects and further wrappers share one request limit.
// The result is returned unchanged and is not executed or verified as Bash.
func ResolveScript(ctx context.Context, source string) ([]byte, error) {
	source = strings.TrimSpace(source)
	if wrapped, ok := wrappedURL(source); ok {
		source = wrapped
	}
	current, err := parseScriptURL(source)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, scriptTimeout)
	defer cancel()
	client := http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	seen := make(map[string]bool)
	for range maxScriptRequests {
		address := current.String()
		if seen[address] {
			return nil, fmt.Errorf("script resolution loop at %s", address)
		}
		seen[address] = true
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
		if err != nil {
			return nil, err
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("download script: %w", err)
		}

		switch resp.StatusCode {
		case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
			http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
			resp.Body.Close()
			location, err := resp.Location()
			if err != nil {
				return nil, fmt.Errorf("script redirect from %s: %w", address, err)
			}
			current, err = parseScriptURL(location.String())
			if err != nil {
				return nil, fmt.Errorf("script redirect from %s: %w", address, err)
			}
			continue
		case http.StatusOK:
		default:
			resp.Body.Close()
			return nil, fmt.Errorf("download script from %s: HTTP %s", address, resp.Status)
		}

		body, err := io.ReadAll(io.LimitReader(resp.Body, maxScriptBytes+1))
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("read script from %s: %w", address, err)
		}
		if len(body) > maxScriptBytes {
			return nil, fmt.Errorf("script from %s exceeds %d bytes", address, maxScriptBytes)
		}
		text := strings.TrimSpace(string(body))
		if text == "" {
			return nil, fmt.Errorf("empty script from %s", address)
		}
		wrapped, ok := wrappedURL(text)
		if !ok {
			return body, nil
		}
		current, err = parseScriptURL(wrapped)
		if err != nil {
			return nil, fmt.Errorf("script wrapper from %s: %w", address, err)
		}
	}
	return nil, fmt.Errorf("script resolution exceeded %d HTTP requests", maxScriptRequests)
}

func wrappedURL(text string) (string, bool) {
	match := curlBashWrapper.FindStringSubmatch(text)
	if match == nil {
		return "", false
	}
	switch {
	case match[1] != "" && !strings.ContainsAny(match[1], "$`\\"):
		return match[1], true
	case match[2] != "":
		return match[2], true
	case match[3] != "" && !strings.ContainsAny(match[3], "$`\\;&<>()"):
		return match[3], true
	default:
		return "", false
	}
}

func parseScriptURL(source string) (*url.URL, error) {
	bare := !strings.Contains(source, "://") && !strings.HasPrefix(source, "//")
	address := source
	if bare {
		address = "https://" + source
	} else if strings.HasPrefix(source, "//") {
		address = "https:" + source
	}
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, fmt.Errorf("expected an HTTP(S) script URL, got %q", source)
	}
	if bare && !strings.ContainsAny(u.Hostname(), ".:") && !strings.EqualFold(u.Hostname(), "localhost") {
		return nil, fmt.Errorf("expected a fully qualified script URL, got %q", source)
	}
	u.Host = strings.ToLower(u.Host)
	u.Fragment = ""
	u.RawFragment = ""
	if u.Path == "" {
		u.Path = "/"
	}
	return u, nil
}
