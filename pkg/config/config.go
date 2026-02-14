package config

type PrivacyLevel string

const (
	PrivacyLow PrivacyLevel = "low"
	PrivacyMedium PrivacyLevel = "medium"
	PrivacyHigh PrivacyLevel = "high"
)

type Config struct {
	Port string
	PrivacyLevel PrivacyLevel

	StripUserAgent bool
	RemoveTrackingHeaders bool
	GeneralizeLanguage bool
	SimplifyEncoding bool

	BlockTrackers bool
}

func Default() *Config {
	return &Config{
		Port: ":8080",
		PrivacyLevel: PrivacyMedium,
		StripUserAgent: true,
		RemoveTrackingHeaders: true,
		GeneralizeLanguage: true,
		SimplifyEncoding: true,
		BlockTrackers: true,
	}
}

func FromPrivacyLevel(level PrivacyLevel) *Config {
	cfg := Default()
	cfg.PrivacyLevel = level
	
	switch level {
	case PrivacyLow:
		cfg.StripUserAgent = false
		cfg.RemoveTrackingHeaders = false
		cfg.GeneralizeLanguage = false
		cfg.SimplifyEncoding = false
		cfg.BlockTrackers = false
		
	case PrivacyMedium:
		cfg.StripUserAgent = true
		cfg.RemoveTrackingHeaders = false
		cfg.GeneralizeLanguage = true
		cfg.SimplifyEncoding = true
		cfg.BlockTrackers = true

	case PrivacyHigh:
		cfg.StripUserAgent = true
		cfg.RemoveTrackingHeaders = true
		cfg.GeneralizeLanguage = true
		cfg.SimplifyEncoding = true
		cfg.BlockTrackers = true
	}
	
	return cfg
}