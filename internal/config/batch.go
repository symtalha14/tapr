// Package config handles configuration file parsing and validation.
package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Endpoint represents a single API endpoint to test in batch mode.
type Endpoint struct {
	Name           string            `yaml:"name"`            // Friendly name for the endpoint
	URL            string            `yaml:"url"`             // Full URL to test
	Method         string            `yaml:"method"`          // HTTP method (GET, POST, etc.)
	Headers        map[string]string `yaml:"headers"`         // Optional headers for this endpoint
	Body           string            `yaml:"body"`            // Optional request body
	ExpectedStatus int               `yaml:"expected_status"` // Expected HTTP status code
	Timeout        time.Duration     `yaml:"timeout"`         // Optional timeout override
}

// BatchConfig represents the entire batch configuration file.
type BatchConfig struct {
	Endpoints   []Endpoint    `yaml:"endpoints"`   // List of endpoints to test
	Concurrency int           `yaml:"concurrency"` // Number of concurrent requests
	Timeout     time.Duration `yaml:"timeout"`     // Global timeout
}

// LoadBatchConfig reads and parses a batch configuration YAML file.
func LoadBatchConfig(filepath string) (*BatchConfig, error) {
	// Check if file exists
	if _, err := os.Stat(filepath); os.IsNotExist(err) {
		return nil, fmt.Errorf("batch config file not found: %s", filepath)
	}

	// Read file contents
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read batch config: %w", err)
	}

	// Reject unknown keys
	if err := checkUnknownKeys(data); err != nil {
		return nil, err
	}

	// Parse YAML
	var config BatchConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse batch config YAML: %w", err)
	}

	// Validate
	if len(config.Endpoints) == 0 {
		return nil, fmt.Errorf("no endpoints defined in batch config")
	}

	// Set defaults
	for i := range config.Endpoints {
		endpoint := &config.Endpoints[i]

		// Default method to GET
		if endpoint.Method == "" {
			endpoint.Method = "GET"
		}

		// Default expected status to 200
		if endpoint.ExpectedStatus == 0 {
			endpoint.ExpectedStatus = 200
		}

		// Validate URL
		if endpoint.URL == "" {
			return nil, fmt.Errorf("endpoint '%s' has no URL", endpoint.Name)
		}
	}

	// Default concurrency
	if config.Concurrency == 0 {
		config.Concurrency = 5
	}

	// Default timeout
	if config.Timeout == 0 {
		config.Timeout = 10 * time.Second
	}

	return &config, nil
}

var (
	knownTopLevelKeys = []string{"endpoints", "concurrency", "timeout"}
	knownEndpointKeys = []string{"name", "url", "method", "headers", "body", "expected_status", "timeout"}
)

// checkUnknownKeys walks the YAML document and reports the first key that
// Tapr does not recognise, with its line number and a suggestion if close.
func checkUnknownKeys(data []byte) error {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("failed to parse batch config YAML: %w", err)
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		return nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil
	}
	if err := checkMappingKeys(root, knownTopLevelKeys); err != nil {
		return err
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value != "endpoints" {
			continue
		}
		seq := root.Content[i+1]
		if seq.Kind != yaml.SequenceNode {
			continue
		}
		for _, item := range seq.Content {
			if item.Kind != yaml.MappingNode {
				continue
			}
			if err := checkMappingKeys(item, knownEndpointKeys); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkMappingKeys(m *yaml.Node, known []string) error {
	for i := 0; i < len(m.Content); i += 2 {
		key := m.Content[i]
		if isKnownKey(key.Value, known) {
			continue
		}
		msg := fmt.Sprintf("unknown key %q (line %d)", key.Value, key.Line)
		if s := suggestKey(key.Value, known); s != "" {
			msg += fmt.Sprintf(". Did you mean %q?", s)
		}
		return fmt.Errorf("%s", msg)
	}
	return nil
}

func isKnownKey(key string, known []string) bool {
	for _, k := range known {
		if k == key {
			return true
		}
	}
	return false
}

// suggestKey returns the closest known key within a small edit distance, or "".
func suggestKey(key string, known []string) string {
	best, bestDist := "", 3
	for _, k := range known {
		if d := levenshtein(key, k); d < bestDist && d < len(k) {
			best, bestDist = k, d
		}
	}
	return best
}

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	curr := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		curr[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			curr[j] = min3(prev[j]+1, curr[j-1]+1, prev[j-1]+cost)
		}
		prev, curr = curr, prev
	}
	return prev[len(rb)]
}

func min3(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}
