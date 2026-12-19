package domain

var (
	ReleaseCredentialTypes = []string{"ssh", "kubernetes", "external"}
	ReleaseTaskTypes       = []string{"ansible_host", "kubernetes", "helm", "ansible_role"}
	ReleaseTaskStatuses    = []string{"pending", "running", "success", "failed"}
)

type ReleaseCredential struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	AuthType   string `json:"auth_type,omitempty"`
	Username   string `json:"username,omitempty"`
	Port       int    `json:"port,omitempty"`
	HasSecret  bool   `json:"has_secret"`
	SecretMask string `json:"secret_masked,omitempty"`
	Meta       string `json:"meta_json,omitempty"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

type ReleaseTask struct {
	ID             int64   `json:"id"`
	Name           string  `json:"name"`
	Type           string  `json:"type"`
	Status         string  `json:"status"`
	CredentialID   int64   `json:"credential_id"`
	ResourceID     int64   `json:"resource_id,omitempty"`
	ResourceIDs    []int64 `json:"resource_ids,omitempty"`
	Config         string  `json:"config"`
	LogText        string  `json:"log_text,omitempty"`
	CreatedBy      string  `json:"created_by"`
	StartedAt      string  `json:"started_at,omitempty"`
	FinishedAt     string  `json:"finished_at,omitempty"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
	WebhookEnabled bool    `json:"webhook_enabled"`
	WebhookToken   string  `json:"webhook_token,omitempty"`
}

type ReleaseTaskRun struct {
	ID         int64  `json:"id"`
	TaskID     int64  `json:"task_id"`
	TaskName   string `json:"task_name"`
	Status     string `json:"status"`
	LogText    string `json:"log_text,omitempty"`
	CreatedBy  string `json:"created_by"`
	StartedAt  string `json:"started_at,omitempty"`
	FinishedAt string `json:"finished_at,omitempty"`
	CreatedAt  string `json:"created_at"`
}
