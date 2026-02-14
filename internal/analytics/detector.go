package analytics

import (
	"net/url"
	"strings"
)

var trackerDomains = []string{
	"google-analytics.com",
	"googletagmanager.com",
	"facebook.com/tr",
	"connect.facebook.net",
	"doubleclick.net",
	"analytics.twitter.com",
	"stats.g.doubleclick.net",
	"www.googleadservices.com",
	"googlesyndication.com",
	"amazon-adsystem.com",
	"clarity.ms",
	"hotjar.com",
	"mouseflow.com",
	"quantserve.com",
	"scorecardresearch.com",
	"pixel.adsafeprotected.com",
}

func IsTracker(requestURL string) bool {
	parsedURL, err := url.Parse(requestURL)
	if err != nil {
		return false
	}
	
	host := strings.ToLower(parsedURL.Host)
	
	for _, tracker := range trackerDomains {
		if strings.Contains(host, tracker) {
			return true
		}
	}
	
	return false
}

func IsAnalyticsRequest(requestURL string) bool {
	parsedURL, err := url.Parse(requestURL)
	if err != nil {
		return false
	}
	
	path := strings.ToLower(parsedURL.Path)
	query := strings.ToLower(parsedURL.RawQuery)
	
	patterns := []string{
		"/collect",
		"/analytics",
		"/tracking",
		"/beacon",
		"/pixel",
		"/event",
		"/track",
		"/__utm.gif",
		"/ga.js",
		"/gtag/js",
		"google-analytics",
		"_ga=",
	}
	
	for _, pattern := range patterns {
		if strings.Contains(path, pattern) || strings.Contains(query, pattern) {
			return true
		}
	}
	
	return false
}

func GetTrackerType(requestURL string) string {
	parsedURL, err := url.Parse(requestURL)
	if err != nil {
		return "Unknown"
	}
	
	host := strings.ToLower(parsedURL.Host)
	
	if strings.Contains(host, "google-analytics") || strings.Contains(host, "googletagmanager") {
		return "Google Analytics"
	}
	if strings.Contains(host, "facebook") {
		return "Facebook Pixel"
	}
	if strings.Contains(host, "doubleclick") || strings.Contains(host, "googleadservices") {
		return "Google Ads"
	}
	if strings.Contains(host, "hotjar") || strings.Contains(host, "mouseflow") {
		return "Session Recording"
	}
	if strings.Contains(host, "amazon-adsystem") {
		return "Amazon Ads"
	}
	if strings.Contains(host, "clarity.ms") {
		return "Microsoft Clarity"
	}
	
	return "Generic Tracker"
}