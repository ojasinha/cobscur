package scrub

import (
	"net/http"
	"strings"
)

func StripUserAgent(req *http.Request) string {
	original := req.Header.Get("User-Agent")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Privacy)")
	return original
}

func RemoveTrackingHeaders(req *http.Request) {
	req.Header.Del("Cookie")
	req.Header.Del("Referer")
	req.Header.Del("Origin")
	req.Header.Del("X-Forwarded-For")
	req.Header.Del("X-Real-IP")
}

// GeneralizeAcceptLanguage converts Accept-Language to just the 
// primary language (e.g. "en-US" -> "en").
// Returns the original Accept-Language value.
func GeneralizeAcceptLanguage(req *http.Request) string {
	original := req.Header.Get("Accept-Language")
	if original == "" {
		return ""
	}

	parts := strings.Split(original, ",")
	if len(parts) > 0 {
		lang := strings.Split(parts[0], "-")[0]
		req.Header.Set("Accept-Language", lang)
	}

	return original
}

func SimplifyAcceptEncoding(req *http.Request) string {
	original := req.Header.Get("Accept-Encoding")
	req.Header.Set("Accept-Encoding", "gzip")
	return original
}