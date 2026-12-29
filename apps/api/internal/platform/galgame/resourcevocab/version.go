package resourcevocab

// VersionTokens reads the labels the version column stores as wire tokens, and
// StoredVersions the other way round.
var VersionTokens = map[string]string{
	"官方最新": "official_latest",
	"稳定版":  "stable",
	"镜像版":  "mirror",
	"汉化版":  "localized",
	"未知版本": "unknown",
}

var StoredVersions = map[string]string{
	"official_latest": "官方最新",
	"stable":          "稳定版",
	"mirror":          "镜像版",
	"localized":       "汉化版",
	"unknown":         "未知版本",
}
