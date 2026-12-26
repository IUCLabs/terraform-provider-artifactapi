package provider

type remoteAPI struct {
	Name                 string   `json:"name"`
	PackageType          string   `json:"package_type"`
	RepoType             string   `json:"repo_type,omitempty"`
	BaseURL              string   `json:"base_url"`
	Mirrorlist           []string `json:"mirrorlist,omitempty"`
	MirrorStrategy       string   `json:"mirror_strategy,omitempty"`
	Description          string   `json:"description,omitempty"`
	Username             string   `json:"username,omitempty"`
	Password             string   `json:"password,omitempty"`
	ImmutableTTL         int64    `json:"immutable_ttl"`
	MutableTTL           int64    `json:"mutable_ttl"`
	CheckMutable         bool     `json:"check_mutable"`
	Patterns             []string `json:"patterns"`
	Blocklist            []string `json:"blocklist"`
	MutablePatterns      []string `json:"mutable_patterns"`
	ImmutablePatterns    []string `json:"immutable_patterns"`
	BanTagsEnabled       bool     `json:"ban_tags_enabled"`
	BanTags              []string `json:"ban_tags"`
	QuarantineEnabled    bool     `json:"quarantine_enabled"`
	QuarantineDays       int64    `json:"quarantine_days"`
	StaleOnError         bool     `json:"stale_on_error"`
	ServeStale           bool     `json:"serve_stale"`
	CacheRepodata        bool     `json:"cache_repodata"`
	SyncInterval         int64    `json:"sync_interval"`
	ReleasesRemote       string   `json:"releases_remote,omitempty"`
	GithubApp            string   `json:"github_app,omitempty"`
	VaultCredentialsPath string   `json:"vault_credentials_path,omitempty"`
	ManagedBy            string   `json:"managed_by,omitempty"`

	UpstreamDialTimeout           int64 `json:"upstream_dial_timeout"`
	UpstreamTLSTimeout            int64 `json:"upstream_tls_timeout"`
	UpstreamResponseHeaderTimeout int64 `json:"upstream_response_header_timeout"`
}

type virtualAPI struct {
	Name          string   `json:"name"`
	PackageType   string   `json:"package_type"`
	Description   string   `json:"description,omitempty"`
	Members       []string `json:"members"`
	ManagedBy     string   `json:"managed_by,omitempty"`
	ParallelFetch bool     `json:"parallel_fetch"`
}

type settingsAPI struct {
	S3HealthUpThreshold     *int64 `json:"s3_health_up_threshold"`
	S3HealthDownThreshold   *int64 `json:"s3_health_down_threshold"`
	S3HealthIntervalMs      *int64 `json:"s3_health_interval_ms"`
	S3HealthTimeoutMs       *int64 `json:"s3_health_timeout_ms"`
	VaultHealthTransitProbe *bool  `json:"vault_health_transit_probe"`
	VaultHealthIntervalMs   *int64 `json:"vault_health_interval_ms"`
}

type settingsResponseAPI struct {
	settingsAPI
	Overrides settingsAPI `json:"overrides"`
	Valid     bool        `json:"valid"`
	Error     string      `json:"error"`
}

type githubAppAPI struct {
	Name                  string `json:"name,omitempty"`
	AppID                 int64  `json:"app_id"`
	InstallationID        int64  `json:"installation_id"`
	PrivateKey            string `json:"private_key,omitempty"`
	APIBaseURL            string `json:"api_base_url,omitempty"`
	Description           string `json:"description"`
	PrivateKeyFingerprint string `json:"private_key_fingerprint,omitempty"`
	CreatedAt             string `json:"created_at,omitempty"`
	UpdatedAt             string `json:"updated_at,omitempty"`
}
