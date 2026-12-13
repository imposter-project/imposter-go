package config

// SecurityConfig represents the security configuration block
type SecurityConfig struct {
	Default    string              `yaml:"default"`
	Conditions []SecurityCondition `yaml:"conditions"`
}

// SecurityCondition represents a single security condition
type SecurityCondition struct {
	Effect         string                        `yaml:"effect"`
	QueryParams    map[string]MatcherUnmarshaler `yaml:"queryParams"`
	FormParams     map[string]MatcherUnmarshaler `yaml:"formParams"`
	RequestHeaders map[string]MatcherUnmarshaler `yaml:"requestHeaders"`
}
