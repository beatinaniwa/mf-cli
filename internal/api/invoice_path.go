package api

import (
	"fmt"
	"net/url"
	"strings"
)

// requireNonBlankPathID rejects empty or whitespace-only path segments.
//
// Invoice resources accept opaque string IDs that may legitimately
// contain reserved characters; those are handled by url.PathEscape.
// What we must guard against is silently building a URL like
// `/api/v3/billings/` (empty) or `/api/v3/partners//departments` (blank
// in the middle) because the upstream API returns generic 404s for
// those, which is hard to debug.
func requireNonBlankPathID(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required and must not be blank", name)
	}
	return nil
}

// invoicePath builds an Invoice API request path by joining the
// "/api/v3" prefix with the given path segments. Each ID-bearing
// segment must be passed through url.PathEscape *by the caller*; this
// helper only performs concatenation so call sites stay explicit about
// which segments are user input.
func invoicePath(parts ...string) string {
	return "/api/v3" + strings.Join(parts, "")
}

// escapeID is a thin wrapper around url.PathEscape kept colocated with
// requireNonBlankPathID so the two are easy to use together at every
// call site.
func escapeID(id string) string {
	return url.PathEscape(id)
}
