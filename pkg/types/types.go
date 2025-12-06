package types

const (
	Version   = "2.329.0"
	UserAgent = "GitHubActionsRunner-linux-x64/2.329.0"
)

// RunnerConfig holds configuration for runner registration
type RunnerConfig struct {
	URL             string
	Token           string
	Name            string
	RunnerGroup     string
	Labels          string
	WorkFolder      string
	Ephemeral       bool
	DisableUpdate   bool
	Replace         bool
	NoDefaultLabels bool
	Unattended      bool
}

// API Types

type RunnerRegistrationRequest struct {
	URL         string `json:"url"`
	RunnerEvent string `json:"runner_event"`
}

type RunnerRegistrationResponse struct {
	URL         string `json:"url"`
	TokenSchema string `json:"token_schema"`
	Token       string `json:"token"`
	UseV2Flow   bool   `json:"use_v2_flow"`
}

type RunnerGroup struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	IsHosted   bool   `json:"hosted,omitempty"`
	IsInternal bool   `json:"is_internal,omitempty"`
}

type RunnerGroupsResponse struct {
	TotalCount   int           `json:"total_count"`
	RunnerGroups []RunnerGroup `json:"runner_groups"`
}

// Legacy API types for pipelines server
type TaskAgentPool struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	IsHosted   bool   `json:"isHosted"`
	IsInternal bool   `json:"isInternal"`
}

type TaskAgentPoolsResponse struct {
	Count int             `json:"count"`
	Value []TaskAgentPool `json:"value"`
}

type TaskAgentPublicKey struct {
	Exponent string `json:"exponent"`
	Modulus  string `json:"modulus"`
}

type TaskAgentAuthorization struct {
	ClientID         string             `json:"clientId,omitempty"`
	AuthorizationURL string             `json:"authorizationUrl,omitempty"`
	PublicKey        TaskAgentPublicKey `json:"publicKey,omitempty"`
}

type TaskAgent struct {
	ID                int                    `json:"id,omitempty"`
	Name              string                 `json:"name"`
	Version           string                 `json:"version"`
	OSDescription     string                 `json:"osDescription,omitempty"`
	Enabled           bool                   `json:"enabled,omitempty"`
	Status            interface{}            `json:"status,omitempty"`
	ProvisioningState string                 `json:"provisioningState,omitempty"`
	Authorization     TaskAgentAuthorization `json:"authorization,omitempty"`
	Labels            []AgentLabel           `json:"labels,omitempty"`
	MaxParallelism    int                    `json:"maxParallelism,omitempty"`
	Ephemeral         bool                   `json:"ephemeral,omitempty"`
	DisableUpdate     bool                   `json:"disableUpdate,omitempty"`
}

type AgentLabel struct {
	ID   int    `json:"id,omitempty"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type RegisterRunnerRequest struct {
	URL           string       `json:"url"`
	GroupID       int          `json:"group_id"`
	Name          string       `json:"name"`
	Version       string       `json:"version"`
	Labels        []AgentLabel `json:"labels"`
	PublicKey     string       `json:"public_key"`
	Ephemeral     bool         `json:"ephemeral"`
	DisableUpdate bool         `json:"updates_disabled"`
	Replace       bool         `json:"replace,omitempty"`
	RunnerID      int          `json:"runner_id,omitempty"`
}

type AuthorizationInfo struct {
	ServerURL        string `json:"server_url"`
	AuthorizationURL string `json:"authorization_url"`
	ClientID         string `json:"client_id"`
}

type RegisterRunnerResponse struct {
	ID            int               `json:"id"`
	Name          string            `json:"name"`
	Authorization AuthorizationInfo `json:"authorization"`
}

// Config file types

type RunnerSettings struct {
	AgentID              int    `json:"agentId"`
	AgentName            string `json:"agentName"`
	PoolID               int    `json:"poolId"`
	PoolName             string `json:"poolName"`
	ServerURL            string `json:"serverUrl"`
	GitHubURL            string `json:"gitHubUrl"`
	WorkFolder           string `json:"workFolder"`
	MonitorSocketAddress string `json:"monitorSocketAddress,omitempty"`
	UseV2Flow            bool   `json:"useV2Flow,omitempty"`
	ServerURLV2          string `json:"serverUrlV2,omitempty"`
	DisableUpdate        bool   `json:"disableUpdate,omitempty"`
	Ephemeral            bool   `json:"ephemeral,omitempty"`
}

type CredentialData struct {
	Scheme string            `json:"scheme"`
	Data   map[string]string `json:"data"`
}

type RSAParametersJSON struct {
	D        string `json:"d"`
	DP       string `json:"dp"`
	DQ       string `json:"dq"`
	Exponent string `json:"exponent"`
	InverseQ string `json:"inverseQ"`
	Modulus  string `json:"modulus"`
	P        string `json:"p"`
	Q        string `json:"q"`
}

// Job-related types for listener

// BrokerSession is used with the broker.actions.githubusercontent.com API
type BrokerSession struct {
	SessionID         string              `json:"sessionId"`
	OwnerName         string              `json:"ownerName"`
	Agent             BrokerAgentRef      `json:"agent"`
	UseFipsEncryption bool                `json:"useFipsEncryption"`
	AssignmentQueued  bool                `json:"assignmentQueued,omitempty"`
	OrchestrationID   string              `json:"orchestrationId,omitempty"`
}

type BrokerAgentRef struct {
	ID                int     `json:"id"`
	Name              string  `json:"name"`
	Version           string  `json:"version"`
	OSDescription     string  `json:"osDescription"`
	Ephemeral         *bool   `json:"ephemeral"`
	Status            int     `json:"status"`
	ProvisioningState *string `json:"provisioningState"`
}

// Legacy session types (Azure DevOps style)
type TaskAgentSession struct {
	SessionID         string                 `json:"sessionId,omitempty"`
	OwnerName         string                 `json:"ownerName"`
	Agent             TaskAgentReference     `json:"agent"`
	UseFipsEncryption bool                   `json:"useFipsEncryption"`
	EncryptionKey     *TaskAgentSessionKey   `json:"encryptionKey,omitempty"`
}

type TaskAgentReference struct {
	ID        int                     `json:"id"`
	Name      string                  `json:"name,omitempty"`
	Version   string                  `json:"version,omitempty"`
	OSDescription string              `json:"osDescription,omitempty"`
	Links     *ReferenceLinks         `json:"_links,omitempty"`
}

type ReferenceLinks struct {
	Self Link `json:"self,omitempty"`
	Web  Link `json:"web,omitempty"`
}

type Link struct {
	Href string `json:"href,omitempty"`
}

type TaskAgentSessionKey struct {
	Encrypted bool   `json:"encrypted"`
	Value     string `json:"value"`
}

type TaskAgentMessage struct {
	MessageID   int64  `json:"messageId"`
	MessageType string `json:"messageType"`
	Body        string `json:"body"`
}

type JobRequestMessage struct {
	MessageType string                 `json:"messageType"`
	Plan        TaskOrchestrationPlan  `json:"plan"`
	Timeline    TimelineReference      `json:"timeline"`
	JobID       string                 `json:"jobId"`
	JobName     string                 `json:"jobDisplayName"`
	Variables   map[string]VariableValue `json:"variables"`
}

type TaskOrchestrationPlan struct {
	PlanID string `json:"planId"`
}

type TimelineReference struct {
	ID string `json:"id"`
}

type VariableValue struct {
	Value    string `json:"value"`
	IsSecret bool   `json:"isSecret"`
}

// Token capture types

type CapturedToken struct {
	Token      string    `json:"token"`
	Label      string    `json:"label"`
	InstanceID string    `json:"instanceId"`
	CapturedAt string    `json:"capturedAt"`
	URL        string    `json:"url"`
}

// Broker message types (broker.actions.githubusercontent.com)

type BrokerMessage struct {
	MessageID   int64  `json:"messageId"`
	MessageType string `json:"messageType"`
	Body        string `json:"body"`
}

// RunnerJobRequestBody is the parsed body from a RunnerJobRequest message
type RunnerJobRequestBody struct {
	RunnerRequestID string `json:"runner_request_id"`
	RunServiceURL   string `json:"run_service_url"`
	BillingOwnerID  string `json:"billing_owner_id"`
	ShouldAcknowledge bool `json:"should_acknowledge"`
}

// AcknowledgeRequest is sent to POST /acknowledge
type AcknowledgeRequest struct {
	RunnerRequestID string `json:"runnerRequestId"`
}

// AcquireJobRequest is sent to POST /{id}/acquirejob
type AcquireJobRequest struct {
	JobMessageID   string `json:"jobMessageId"`
	RunnerOS       string `json:"runnerOS"`
	BillingOwnerID string `json:"billingOwnerId"`
}

// AcquireJobResponse contains the full job details
// Using interface{} for fields that have inconsistent types in GitHub's API
type AcquireJobResponse struct {
	MessageType string                   `json:"messageType"`
	Plan        TaskOrchestrationPlanRef `json:"plan"`
	Timeline    TimelineReference        `json:"timeline"`
	JobID       string                   `json:"jobId"`
	JobName     string                   `json:"jobDisplayName"`
	Variables   map[string]VariableValue `json:"variables"`
	Steps       []map[string]interface{} `json:"steps"`
	Resources   JobResources             `json:"resources"`
	ContextData map[string]interface{}   `json:"contextData"`
}

type TaskOrchestrationPlanRef struct {
	ScopeIdentifier string `json:"scopeIdentifier"`
	PlanID          string `json:"planId"`
	PlanType        string `json:"planType"`
	Version         int    `json:"version"`
}

type JobResources struct {
	Endpoints    []ServiceEndpoint    `json:"endpoints"`
	Repositories []RepositoryResource `json:"repositories"`
}

type ServiceEndpoint struct {
	ID            string                 `json:"id"`
	Name          string                 `json:"name"`
	Type          string                 `json:"type"`
	URL           string                 `json:"url"`
	Authorization EndpointAuth           `json:"authorization"`
	Data          map[string]interface{} `json:"data"`
}

type EndpointAuth struct {
	Scheme     string                 `json:"scheme"`
	Parameters map[string]interface{} `json:"parameters"`
}

type RepositoryResource struct {
	Alias      string `json:"alias"`
	Repository struct {
		ID   string `json:"id"`
		Type string `json:"type"`
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"repository"`
}

// CompleteJobRequest is sent to POST /completejob
type CompleteJobRequest struct {
	PlanID         string                 `json:"planId"`
	JobID          string                 `json:"jobId"`
	Conclusion     string                 `json:"conclusion"` // "succeeded", "failed", "cancelled"
	Outputs        map[string]interface{} `json:"outputs"`
	StepResults    []StepResult           `json:"stepResults"`
	Annotations    []interface{}          `json:"annotations"`
	BillingOwnerID string                 `json:"billingOwnerId"`
}

type StepResult struct {
	ExternalID  string        `json:"external_id"`
	Number      int           `json:"number"`
	Name        string        `json:"name"`
	ActionName  string        `json:"action_name,omitempty"`
	Type        string        `json:"type,omitempty"`
	Status      string        `json:"status"`
	Conclusion  string        `json:"conclusion"`
	StartedAt   string        `json:"started_at"`
	CompletedAt string        `json:"completed_at"`
	Annotations []interface{} `json:"annotations"`
}
