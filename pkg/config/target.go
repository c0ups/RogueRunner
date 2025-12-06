package config

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	"roguerunner/pkg/types"
)

const TargetConfigFile = ".roguerunner.json"

// ParseConfigCommand parses a legitimate runner config command and extracts parameters
// Supports {VAR} placeholders for dynamic fields
// Example: ./config.sh --url https://github.com/org/repo --token {TOKEN} --labels {LABELS} --name {NAME} --ephemeral
func ParseConfigCommand(cmd string) (*types.TargetConfig, error) {
	cfg := &types.TargetConfig{
		RawCommand: cmd,
	}

	// Check if this is a template with placeholders
	hasPlaceholders := strings.Contains(cmd, "{")
	if hasPlaceholders {
		cfg.CommandTemplate = cmd
		cfg.DynamicFields = extractPlaceholders(cmd)
	}

	// Extract URL (or mark as dynamic)
	urlRegex := regexp.MustCompile(`--url\s+["']?([^\s"']+)["']?`)
	if matches := urlRegex.FindStringSubmatch(cmd); len(matches) > 1 {
		if strings.Contains(matches[1], "{") {
			// URL is dynamic placeholder
		} else {
			cfg.URL = matches[1]
			cfg.StaticURL = matches[1]
		}
	}

	// Extract labels (if not a placeholder)
	labelsRegex := regexp.MustCompile(`--labels\s+["']?([^\s"']+)["']?`)
	if matches := labelsRegex.FindStringSubmatch(cmd); len(matches) > 1 {
		if !strings.Contains(matches[1], "{") {
			cfg.Labels = strings.Split(matches[1], ",")
		}
	}

	// Extract runner group
	groupRegex := regexp.MustCompile(`--runnergroup\s+["']?([^\s"']+)["']?`)
	if matches := groupRegex.FindStringSubmatch(cmd); len(matches) > 1 {
		if !strings.Contains(matches[1], "{") {
			cfg.RunnerGroup = matches[1]
		}
	}

	// Extract work folder
	workRegex := regexp.MustCompile(`--work\s+["']?([^\s"']+)["']?`)
	if matches := workRegex.FindStringSubmatch(cmd); len(matches) > 1 {
		if !strings.Contains(matches[1], "{") {
			cfg.WorkFolder = matches[1]
		}
	}

	// Check for flags (these are always static)
	cfg.Ephemeral = strings.Contains(cmd, "--ephemeral")
	cfg.DisableUpdate = strings.Contains(cmd, "--disableupdate")
	cfg.NoDefaultLabels = strings.Contains(cmd, "--no-default-labels")

	// Extract static flags
	flagsRegex := regexp.MustCompile(`--(ephemeral|unattended|replace|disableupdate|no-default-labels)`)
	cfg.StaticFlags = flagsRegex.FindAllString(cmd, -1)

	// URL can be a placeholder
	if cfg.URL == "" && !hasPlaceholders {
		return nil, fmt.Errorf("could not extract --url from command (use {URL} for dynamic)")
	}

	return cfg, nil
}

// extractPlaceholders finds all {VAR} placeholders in a string
func extractPlaceholders(s string) []string {
	re := regexp.MustCompile(`\{([A-Z_]+)\}`)
	matches := re.FindAllStringSubmatch(s, -1)
	var placeholders []string
	for _, m := range matches {
		if len(m) > 1 {
			placeholders = append(placeholders, m[1])
		}
	}
	return placeholders
}

// ParseUserData extracts runner configuration from EC2 UserData
func ParseUserData(userData string, instanceID string) *types.UserDataPattern {
	pattern := &types.UserDataPattern{
		InstanceID:  instanceID,
		RawUserData: userData,
	}

	// Look for config.sh or Runner.Listener configure command
	configRegex := regexp.MustCompile(`(?m)(\.?/?(?:config\.sh|Runner\.Listener\s+configure)[^\n\r]*(?:--[^\n\r]+)*)`)
	if matches := configRegex.FindStringSubmatch(userData); len(matches) > 0 {
		pattern.ConfigCommand = strings.TrimSpace(matches[0])
	}

	// Extract URL
	urlRegex := regexp.MustCompile(`--url\s+["']?(https?://[^\s"']+)["']?`)
	if matches := urlRegex.FindStringSubmatch(userData); len(matches) > 1 {
		pattern.URL = matches[1]
	}

	// Extract token (just the pattern/prefix for identification)
	tokenRegex := regexp.MustCompile(`--token\s+["']?([A-Z0-9]+)["']?`)
	if matches := tokenRegex.FindStringSubmatch(userData); len(matches) > 1 {
		token := matches[1]
		if len(token) > 10 {
			pattern.TokenPattern = token[:10] + "..."
		} else {
			pattern.TokenPattern = token
		}
	}

	// Extract labels
	labelsRegex := regexp.MustCompile(`--labels\s+["']?([^\s"']+)["']?`)
	if matches := labelsRegex.FindStringSubmatch(userData); len(matches) > 1 {
		pattern.Labels = matches[1]
	}

	// Extract name
	nameRegex := regexp.MustCompile(`--name\s+["']?([^\s"']+)["']?`)
	if matches := nameRegex.FindStringSubmatch(userData); len(matches) > 1 {
		pattern.Name = matches[1]
	}

	// Extract flags
	flagsRegex := regexp.MustCompile(`--(ephemeral|unattended|replace|disableupdate|no-default-labels)`)
	flags := flagsRegex.FindAllString(userData, -1)
	pattern.Flags = flags

	return pattern
}

// SaveTargetConfig saves the target configuration to disk
func SaveTargetConfig(cfg *types.TargetConfig) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(TargetConfigFile, data, 0644)
}

// LoadTargetConfig loads the target configuration from disk
func LoadTargetConfig() (*types.TargetConfig, error) {
	data, err := os.ReadFile(TargetConfigFile)
	if err != nil {
		return nil, err
	}

	var cfg types.TargetConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// AddUserDataPattern adds a learned UserData pattern to the config
func AddUserDataPattern(cfg *types.TargetConfig, pattern *types.UserDataPattern) {
	// Check if we already have this pattern (by instance ID)
	for i, existing := range cfg.UserDataPatterns {
		if existing.InstanceID == pattern.InstanceID {
			// Update existing
			cfg.UserDataPatterns[i] = *pattern
			return
		}
	}
	// Add new
	cfg.UserDataPatterns = append(cfg.UserDataPatterns, *pattern)
}

// LearnFromPatterns compares two UserDataPatterns to identify static vs dynamic fields
// and generates a command template
func LearnFromPatterns(cfg *types.TargetConfig, p1, p2 *types.UserDataPattern) {
	var dynamicFields []string

	// Compare URLs
	if p1.URL == p2.URL {
		cfg.StaticURL = p1.URL
		cfg.URL = p1.URL
	} else {
		dynamicFields = append(dynamicFields, "URL")
	}

	// Compare labels
	if p1.Labels != p2.Labels {
		dynamicFields = append(dynamicFields, "LABELS")
	}

	// Compare names
	if p1.Name != p2.Name {
		dynamicFields = append(dynamicFields, "NAME")
	}

	// Token is always dynamic
	dynamicFields = append(dynamicFields, "TOKEN")

	// Compare flags - find common flags
	flagSet := make(map[string]int)
	for _, f := range p1.Flags {
		flagSet[f]++
	}
	for _, f := range p2.Flags {
		flagSet[f]++
	}
	var staticFlags []string
	for f, count := range flagSet {
		if count == 2 {
			// Present in both
			staticFlags = append(staticFlags, f)
		}
	}
	cfg.StaticFlags = staticFlags

	// Set boolean flags based on static flags
	for _, f := range staticFlags {
		switch f {
		case "--ephemeral":
			cfg.Ephemeral = true
		case "--disableupdate":
			cfg.DisableUpdate = true
		case "--no-default-labels":
			cfg.NoDefaultLabels = true
		}
	}

	cfg.DynamicFields = dynamicFields
	cfg.LearnedFromInstances = 2

	// Build command template from first pattern's command
	template := p1.ConfigCommand
	if template == "" {
		// Build a generic template
		template = "./config.sh"
		if cfg.StaticURL != "" {
			template += " --url " + cfg.StaticURL
		} else {
			template += " --url {URL}"
		}
		template += " --token {TOKEN}"
		if contains(dynamicFields, "LABELS") {
			template += " --labels {LABELS}"
		} else if p1.Labels != "" {
			template += " --labels " + p1.Labels
		}
		if contains(dynamicFields, "NAME") {
			template += " --name {NAME}"
		} else if p1.Name != "" {
			template += " --name " + p1.Name
		}
		for _, f := range staticFlags {
			template += " " + f
		}
	} else {
		// Replace dynamic values with placeholders in the actual command
		if contains(dynamicFields, "URL") && p1.URL != "" {
			template = strings.Replace(template, p1.URL, "{URL}", 1)
		}
		if contains(dynamicFields, "LABELS") && p1.Labels != "" {
			template = strings.Replace(template, p1.Labels, "{LABELS}", 1)
		}
		if contains(dynamicFields, "NAME") && p1.Name != "" {
			template = strings.Replace(template, p1.Name, "{NAME}", 1)
		}
		// Always replace token
		tokenRegex := regexp.MustCompile(`--token\s+["']?([A-Z0-9]+)["']?`)
		template = tokenRegex.ReplaceAllString(template, "--token {TOKEN}")
	}

	cfg.CommandTemplate = template
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// BuildConfigFromPattern creates a RunnerConfig from a captured token and learned pattern
func BuildConfigFromPattern(token, label string, pattern *types.UserDataPattern, targetCfg *types.TargetConfig) *types.RunnerConfig {
	cfg := &types.RunnerConfig{
		Token: token,
	}

	// Use pattern URL if available, otherwise fall back to target config
	if pattern != nil && pattern.URL != "" {
		cfg.URL = pattern.URL
	} else if targetCfg != nil && targetCfg.URL != "" {
		cfg.URL = targetCfg.URL
	}

	// Use pattern labels or target labels
	if pattern != nil && pattern.Labels != "" {
		cfg.Labels = pattern.Labels
	} else if targetCfg != nil && len(targetCfg.Labels) > 0 {
		cfg.Labels = strings.Join(targetCfg.Labels, ",")
	}

	// Use pattern name or label as name
	if pattern != nil && pattern.Name != "" {
		cfg.Name = pattern.Name
	} else if label != "" {
		cfg.Name = label
	}

	// Apply flags from pattern or target config
	if pattern != nil {
		for _, flag := range pattern.Flags {
			switch flag {
			case "--ephemeral":
				cfg.Ephemeral = true
			case "--disableupdate":
				cfg.DisableUpdate = true
			case "--no-default-labels":
				cfg.NoDefaultLabels = true
			}
		}
	}

	// Override with target config if set
	if targetCfg != nil {
		if targetCfg.Ephemeral {
			cfg.Ephemeral = true
		}
		if targetCfg.DisableUpdate {
			cfg.DisableUpdate = true
		}
		if targetCfg.NoDefaultLabels {
			cfg.NoDefaultLabels = true
		}
		if targetCfg.RunnerGroup != "" {
			cfg.RunnerGroup = targetCfg.RunnerGroup
		}
	}

	return cfg
}

// ExtractTokenFromUserData extracts the full token from UserData
func ExtractTokenFromUserData(userData string) string {
	tokenRegex := regexp.MustCompile(`--token\s+["']?([A-Z0-9]+)["']?`)
	if matches := tokenRegex.FindStringSubmatch(userData); len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// ExtractURLFromUserData extracts the URL from UserData
func ExtractURLFromUserData(userData string) string {
	urlRegex := regexp.MustCompile(`--url\s+["']?(https?://[^\s"']+)["']?`)
	if matches := urlRegex.FindStringSubmatch(userData); len(matches) > 1 {
		return matches[1]
	}
	return ""
}
