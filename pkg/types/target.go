package types

// TargetConfig stores the learned configuration format from a legitimate runner setup
type TargetConfig struct {
	// Parsed from the config command
	URL           string   `json:"url"`
	RunnerGroup   string   `json:"runnerGroup,omitempty"`
	Labels        []string `json:"labels,omitempty"`
	WorkFolder    string   `json:"workFolder,omitempty"`
	Ephemeral     bool     `json:"ephemeral,omitempty"`
	DisableUpdate bool     `json:"disableUpdate,omitempty"`
	NoDefaultLabels bool   `json:"noDefaultLabels,omitempty"`

	// Raw command template (with {VAR} placeholders)
	RawCommand    string   `json:"rawCommand,omitempty"`

	// Learned command template with placeholders for dynamic fields
	// e.g., "./config.sh --url {URL} --token {TOKEN} --labels {LABELS} --name {NAME} --ephemeral"
	CommandTemplate string `json:"commandTemplate,omitempty"`

	// Which fields are dynamic (learned from comparing instances)
	DynamicFields []string `json:"dynamicFields,omitempty"` // e.g., ["TOKEN", "LABELS", "NAME"]

	// Static values (same across all instances)
	StaticURL    string   `json:"staticUrl,omitempty"`
	StaticFlags  []string `json:"staticFlags,omitempty"`

	// AWS monitoring config
	AWSRegion     string   `json:"awsRegion,omitempty"`
	AWSTagFilters map[string]string `json:"awsTagFilters,omitempty"`

	// Learned UserData patterns (raw captured data)
	UserDataPatterns []UserDataPattern `json:"userDataPatterns,omitempty"`

	// Learning complete flag
	LearnedFromInstances int `json:"learnedFromInstances,omitempty"`
}

// UserDataPattern represents a detected pattern in EC2 UserData
type UserDataPattern struct {
	InstanceID  string `json:"instanceId"`
	DetectedAt  string `json:"detectedAt"`
	RawUserData string `json:"rawUserData,omitempty"`

	// Extracted components
	ConfigCommand string `json:"configCommand"`
	URL           string `json:"url"`
	TokenPattern  string `json:"tokenPattern"` // e.g., "AXXXX..." prefix pattern
	Labels        string `json:"labels,omitempty"`
	Name          string `json:"name,omitempty"`
	Flags         []string `json:"flags,omitempty"` // e.g., ["--ephemeral", "--unattended"]
}

// InterceptResult stores the result of an intercept operation
type InterceptResult struct {
	InstanceID    string            `json:"instanceId"`
	Token         string            `json:"token"`
	Label         string            `json:"label"`
	URL           string            `json:"url"`
	RegisteredAs  string            `json:"registeredAs"`
	AgentID       int               `json:"agentId"`
	JobReceived   bool              `json:"jobReceived"`
	JobID         string            `json:"jobId,omitempty"`
	JobName       string            `json:"jobName,omitempty"`
	Secrets       map[string]string `json:"secrets,omitempty"`
	Variables     map[string]VariableValue     `json:"variables,omitempty"`
	Steps         []map[string]interface{}     `json:"steps,omitempty"`
	ContextData   map[string]interface{}       `json:"contextData,omitempty"`
	Resources     *JobResources                `json:"resources,omitempty"`
	Timestamp     string            `json:"timestamp"`
}
