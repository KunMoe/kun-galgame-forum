package utils

import (
	"net/url"
	"regexp"
	"strings"
)

// A download link is rendered straight into a KunLink `to`, so the scheme is an
// allowlist rather than "anything net/url accepts": javascript: and data: both
// parse, both carry a non-empty Opaque, and both passed the url tag this
// replaced.
var downloadLinkSchemes = map[string]bool{
	"http": true, "https": true,
	"ftp": true, "ftps": true,
	"magnet": true, "ed2k": true, "thunder": true,
}

// net/url refuses every ed2k file link (invalid character "|" in host name),
// so the ed2k the spec advertised was never accepted; it is matched by its
// own format instead.
var ed2kFileLink = regexp.MustCompile(`(?i)^ed2k://\|file\|[^|\r\n]+\|[0-9]+\|[0-9a-f]{32}\|(?:[^|\s]+\|)*/?$`)

// go-playground's url tag rejects a URI whose Host, Opaque and Fragment are all
// empty. A magnet URI is exactly that shape — everything lives in the query.
// Uploaders substituted a full-width ？, which makes the tail Opaque and
// validates, and produces a link no torrent client can use.
func IsDownloadLink(raw string) bool {
	value := strings.TrimSpace(raw)
	if value == "" || strings.HasPrefix(value, "#") {
		return false
	}
	if ed2kFileLink.MatchString(value) {
		return true
	}
	u, err := url.Parse(value)
	if err != nil {
		return false
	}
	if !downloadLinkSchemes[strings.ToLower(u.Scheme)] {
		return false
	}
	return u.Host != "" || u.Opaque != "" || u.RawQuery != "" || u.Fragment != ""
}

var miniProgramHosts = map[string]bool{"wxaurl.cn": true, "wxmpurl.cn": true}

var imageExtensions = []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".avif", ".heic", ".heif", ".svg"}

// Every image link among the 53k galgame resource links on 2026-10 was a
// picture of a QR code, and every one decoded to a plain pan.baidu.com share.
func IsQRCodeShareLink(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	if miniProgramHosts[strings.ToLower(u.Hostname())] {
		return true
	}
	path := strings.ToLower(u.Path)
	for _, ext := range imageExtensions {
		if strings.HasSuffix(path, ext) {
			return true
		}
	}
	return false
}
