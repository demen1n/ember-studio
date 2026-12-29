// Package update asks GitHub for the latest release of the program. It runs
// only when the user asks: the program sends nothing by itself.
package update

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
)

// LatestURL answers with the latest published release, neither a draft nor a
// pre-release.
const LatestURL = "https://api.github.com/repos/demen1n/ember-studio/releases/latest"

// maxAnswer bounds the answer read into memory.
const maxAnswer = 1 << 20

// ErrBadAnswer is returned for an answer without a version.
var ErrBadAnswer = errors.New("no version in the answer")

// StatusError is an HTTP status other than 200.
type StatusError struct{ Code int }

func (e *StatusError) Error() string { return fmt.Sprintf("http status %d", e.Code) }

// Latest reads the version of the latest release, v1.2.3, from url.
func Latest(ctx context.Context, client *http.Client, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ember-studio") // GitHub refuses requests without it
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("ask for the latest release: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", &StatusError{Code: resp.StatusCode}
	}
	var r struct {
		Tag string `json:"tag_name"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxAnswer)).Decode(&r); err != nil {
		return "", fmt.Errorf("decode the latest release: %w", err)
	}
	if _, ok := parse(r.Tag); !ok {
		return "", ErrBadAnswer
	}
	return r.Tag, nil
}

// versionRe takes the pseudo-versions of local builds too:
// v0.13.1-0.20261229114501-345a2dd0c1f2+dirty.
var versionRe = regexp.MustCompile(`^v(\d{1,9})\.(\d{1,9})\.(\d{1,9})(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)

type version struct {
	major, minor, patch int
	pre                 bool // goes before the release with these numbers
}

func parse(s string) (version, bool) {
	m := versionRe.FindStringSubmatch(s)
	if m == nil {
		return version{}, false
	}
	n := func(s string) int {
		v, _ := strconv.Atoi(s) // up to nine digits
		return v
	}
	return version{major: n(m[1]), minor: n(m[2]), patch: n(m[3]), pre: m[4] != ""}, true
}

// Known tells whether a build has a version to compare: "dev" has none.
func Known(v string) bool {
	_, ok := parse(v)
	return ok
}

// Newer tells whether the release latest is newer than the build current.
func Newer(latest, current string) bool {
	l, okLatest := parse(latest)
	c, okCurrent := parse(current)
	if !okLatest || !okCurrent {
		return false
	}
	if d := cmp.Or(cmp.Compare(l.major, c.major), cmp.Compare(l.minor, c.minor), cmp.Compare(l.patch, c.patch)); d != 0 {
		return d > 0
	}
	return c.pre && !l.pre
}
