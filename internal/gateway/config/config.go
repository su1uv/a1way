package config

type ProviderConfig struct {
	BaseURL                  string `yaml:"base_url" json:"base_url"`
	Model                    string `yaml:"model" json:"model"`
	APIKeyEnv                string `yaml:"api_key_env" json:"api_key_env,omitempty"`
	Type                     string `yaml:"type" json:"type"` // openai, anthropic, gemini.
	ReasoningEffort          string `yaml:"reasoning_effort" json:"reasoning_effort,omitempty"`
	InitialResponseTimeoutMs int    `yaml:"initial_response_timeout_ms" json:"initial_response_timeout_ms,omitempty"`
	TimeoutSeconds           int    `yaml:"timeout_seconds" json:"timeout_seconds,omitempty"`
	APIKey                   string `yaml:"api_key" json:"api_key,omitempty"`
}
