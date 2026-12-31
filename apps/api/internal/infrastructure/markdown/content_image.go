package markdown

import (
	"regexp"
	"strings"

	"kun-galgame-api/pkg/imageclient"
)

var (
	contentImageRefRe  = regexp.MustCompile(`^/image/([0-9a-f]{64})(?:_([a-z0-9]+))?$`)
	contentImageScanRe = regexp.MustCompile(`/image/[0-9a-f]{64}`)
)

func ParseContentImageRef(dest string) (hash, variant string, ok bool) {
	m := contentImageRefRe.FindStringSubmatch(dest)
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

func ExtractCoverImages(content string, limit int) []string {
	if limit <= 0 {
		return nil
	}
	seen := make(map[string]struct{})
	out := make([]string, 0, limit)
	for _, tk := range contentImageScanRe.FindAllString(content, -1) {
		if _, dup := seen[tk]; dup {
			continue
		}
		seen[tk] = struct{}{}
		if IsSticker(strings.TrimPrefix(tk, "/image/")) {
			continue
		}
		out = append(out, tk)
		if len(out) >= limit {
			break
		}
	}
	return out
}

var contentImageMetaResolve func(hashes []string) map[string]imageclient.ImageMeta

func SetContentImageMetaResolver(fn func(hashes []string) map[string]imageclient.ImageMeta) {
	contentImageMetaResolve = fn
}

func ResolveContentImageMeta(tokens []string) map[string]imageclient.ImageMeta {
	resolve := contentImageMetaResolve
	if resolve == nil {
		return nil
	}
	hashByToken := make(map[string]string, len(tokens))
	hashes := make([]string, 0, len(tokens))
	for _, tk := range tokens {
		if h, _, ok := ParseContentImageRef(tk); ok {
			hashByToken[tk] = h
			hashes = append(hashes, h)
		}
	}
	if len(hashes) == 0 {
		return nil
	}
	metas := resolve(hashes)
	out := make(map[string]imageclient.ImageMeta, len(hashByToken))
	for tk, h := range hashByToken {
		if m, ok := metas[h]; ok {
			out[tk] = m
		}
	}
	return out
}
