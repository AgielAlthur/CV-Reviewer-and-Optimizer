package config

import (
	"strings"

	"github.com/kelseyhightower/envconfig"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Port       string `envconfig:"PORT" default:"8080"`
	LogLevel   string `envconfig:"LOG_LEVEL" default:"info"`
	CORSOrigin string `envconfig:"CORS_ORIGIN" default:"http://localhost:5173"`

	OpenAIAPIKey         string `envconfig:"OPENAI_API_KEY"`
	OpenAIBaseURL        string `envconfig:"OPENAI_BASE_URL"`
	OpenAIModel          string `envconfig:"OPENAI_MODEL" default:"gpt-4o"`
	OpenAITimeoutSeconds int    `envconfig:"OPENAI_TIMEOUT_SECONDS" default:"60"`

	MaxUploadMB       int `envconfig:"MAX_UPLOAD_MB" default:"5"`
	MaxPages          int `envconfig:"MAX_PAGES" default:"5"`
	MinExtractedChars int `envconfig:"MIN_EXTRACTED_CHARS" default:"200"`

	ReviewTTLMinutes int `envconfig:"REVIEW_TTL_MINUTES" default:"30"`
	RateLimitPerHour int `envconfig:"RATE_LIMIT_PER_HOUR" default:"30"`
}

// Load reads configuration from environment.
func Load() (*Config, error) {
	var c Config
	if err := envconfig.Process("", &c); err != nil {
		return nil, err
	}
	return &c, nil
}

// CORSOrigins returns the comma-separated CORS origin list as a slice.
func (c *Config) CORSOrigins() []string {
	parts := strings.Split(c.CORSOrigin, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
