package config

import (
	"encoding/json"
	"os"
	"runtime"

	"roguerunner/pkg/types"
)

// SaveSettings saves runner settings to disk
func SaveSettings(settings *types.RunnerSettings, path string) error {
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// LoadSettings loads runner settings from disk
func LoadSettings(path string) (*types.RunnerSettings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var settings types.RunnerSettings
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, err
	}

	return &settings, nil
}

// SaveCredentials saves OAuth credentials to disk
func SaveCredentials(creds *types.CredentialData, path string) error {
	data, err := json.MarshalIndent(creds, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// LoadCredentials loads OAuth credentials from disk
func LoadCredentials(path string) (*types.CredentialData, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var creds types.CredentialData
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, err
	}

	return &creds, nil
}

// BuildLabels creates the label set for a runner
func BuildLabels(customLabels string, noDefaultLabels bool) []types.AgentLabel {
	var labels []types.AgentLabel

	if !noDefaultLabels {
		labels = append(labels, types.AgentLabel{Name: "self-hosted", Type: "system"})

		switch runtime.GOOS {
		case "linux":
			labels = append(labels, types.AgentLabel{Name: "Linux", Type: "system"})
		case "darwin":
			labels = append(labels, types.AgentLabel{Name: "macOS", Type: "system"})
		case "windows":
			labels = append(labels, types.AgentLabel{Name: "Windows", Type: "system"})
		}

		switch runtime.GOARCH {
		case "amd64":
			labels = append(labels, types.AgentLabel{Name: "X64", Type: "system"})
		case "arm64":
			labels = append(labels, types.AgentLabel{Name: "ARM64", Type: "system"})
		case "arm":
			labels = append(labels, types.AgentLabel{Name: "ARM", Type: "system"})
		case "386":
			labels = append(labels, types.AgentLabel{Name: "X86", Type: "system"})
		}
	}

	if customLabels != "" {
		for _, label := range splitAndTrim(customLabels, ",") {
			if label != "" {
				labels = append(labels, types.AgentLabel{Name: label, Type: "user"})
			}
		}
	}

	return labels
}

func splitAndTrim(s, sep string) []string {
	var result []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || string(s[i]) == sep {
			part := s[start:i]
			// trim spaces
			for len(part) > 0 && part[0] == ' ' {
				part = part[1:]
			}
			for len(part) > 0 && part[len(part)-1] == ' ' {
				part = part[:len(part)-1]
			}
			if part != "" {
				result = append(result, part)
			}
			start = i + 1
		}
	}
	return result
}

// GetOSDescription returns a description of the current OS
func GetOSDescription() string {
	switch runtime.GOOS {
	case "darwin":
		return "macOS (" + runtime.GOARCH + ")"
	case "linux":
		return "Linux (" + runtime.GOARCH + ")"
	case "windows":
		return "Windows (" + runtime.GOARCH + ")"
	default:
		return runtime.GOOS + " (" + runtime.GOARCH + ")"
	}
}

// Clean removes all runner configuration files
func Clean(workFolder string) {
	os.Remove(".runner")
	os.Remove(".credentials")
	os.Remove(".credentials_rsaparams")
	os.Remove(".env")
	os.Remove(".path")
	if workFolder != "" {
		os.RemoveAll(workFolder)
	}
	os.RemoveAll("_diag")
}
