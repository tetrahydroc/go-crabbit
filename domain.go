package crabbit

import "time"

// Torrent represents a torrent in Crabbit
type Torrent struct {
	ID           string       `json:"id"`
	InfoHash     string       `json:"info_hash"`
	Name         string       `json:"name"`
	Size         int64        `json:"size"`
	State        TorrentState `json:"state"`
	Stats        TorrentStats `json:"stats"`
	SavePath     string       `json:"save_path"`
	CategoryID   *int         `json:"category_id,omitempty"`
	CategoryName string       `json:"category_name,omitempty"`
	Tags         []Tag        `json:"tags,omitempty"`
	Trackers     []Tracker    `json:"trackers,omitempty"`
	Rules        []Rule       `json:"rules,omitempty"`
	AddedAt      time.Time    `json:"added_at"`
	CompletedAt  *time.Time   `json:"completed_at,omitempty"`
	Priority     int          `json:"priority"`
	DlLimit      int64        `json:"download_limit"`
	UpLimit      int64        `json:"upload_limit"`
	Sequential   bool         `json:"sequential"`
	ErrorMessage string       `json:"error_message,omitempty"`
	IsPrivate    bool         `json:"is_private"`
}

// TorrentStats holds statistics for a torrent
type TorrentStats struct {
	DownloadSpeed int64   `json:"download_speed"`
	UploadSpeed   int64   `json:"upload_speed"`
	Downloaded    int64   `json:"downloaded"`
	Uploaded      int64   `json:"uploaded"`
	Progress      float64 `json:"progress"`
	Peers         int     `json:"peers"`
	Seeds         int     `json:"seeds"`
	ETA           int64   `json:"eta"`
	Ratio         float64 `json:"ratio"`
	SeedingTime   int64   `json:"seeding_time"`
	ActiveTime    int64   `json:"active_time"`
}

// TorrentState represents the state of a torrent
type TorrentState string

const (
	TorrentStateDownloading TorrentState = "Downloading"
	TorrentStateSeeding     TorrentState = "Seeding"
	TorrentStatePaused      TorrentState = "Paused"
	TorrentStateQueued      TorrentState = "Queued"
	TorrentStateChecking    TorrentState = "Checking"
	TorrentStateError       TorrentState = "Error"
	TorrentStateStopped     TorrentState = "Stopped"
	TorrentStateMoving      TorrentState = "Moving"
)

// Category represents a torrent category
type Category struct {
	ID                 int        `json:"id"`
	Slug               string     `json:"slug"`
	Name               string     `json:"name"`
	DownloadPath       string     `json:"download_path,omitempty"`
	SavePath           string     `json:"save_path,omitempty"`
	InheritGlobalRules bool       `json:"inherit_global_rules"`
	DlLimit            *int64     `json:"download_limit,omitempty"`
	UpLimit            *int64     `json:"upload_limit,omitempty"`
	SeedRatioTarget    *float64   `json:"seed_ratio_target,omitempty"`
	SeedTimeTarget     *int64     `json:"seed_time_target,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// CreateCategoryRequest is the request for creating a category
type CreateCategoryRequest struct {
	Name               string   `json:"name"`
	Slug               string   `json:"slug,omitempty"`
	DownloadPath       string   `json:"download_path,omitempty"`
	SavePath           string   `json:"save_path,omitempty"`
	InheritGlobalRules *bool    `json:"inherit_global_rules,omitempty"`
	DlLimit            *int64   `json:"download_limit,omitempty"`
	UpLimit            *int64   `json:"upload_limit,omitempty"`
	SeedRatioTarget    *float64 `json:"seed_ratio_target,omitempty"`
	SeedTimeTarget     *int64   `json:"seed_time_target,omitempty"`
}

// UpdateCategoryRequest is the request for updating a category
type UpdateCategoryRequest struct {
	Name               *string  `json:"name,omitempty"`
	Slug               *string  `json:"slug,omitempty"`
	DownloadPath       *string  `json:"download_path,omitempty"`
	SavePath           *string  `json:"save_path,omitempty"`
	InheritGlobalRules *bool    `json:"inherit_global_rules,omitempty"`
	DlLimit            *int64   `json:"download_limit,omitempty"`
	UpLimit            *int64   `json:"upload_limit,omitempty"`
	SeedRatioTarget    *float64 `json:"seed_ratio_target,omitempty"`
	SeedTimeTarget     *int64   `json:"seed_time_target,omitempty"`
}

// Tag represents a torrent tag
type Tag struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// CreateTagRequest is the request for creating a tag
type CreateTagRequest struct {
	Name string `json:"name"`
}

// UpdateTagRequest is the request for updating a tag
type UpdateTagRequest struct {
	Name string `json:"name"`
}

// Tracker represents a torrent tracker
type Tracker struct {
	URL    string `json:"url"`
	Status string `json:"status,omitempty"`
}

// Rule represents an automation rule
type Rule struct {
	ID           int        `json:"id"`
	Slug         string     `json:"slug"`
	Name         string     `json:"name"`
	Description  string     `json:"description,omitempty"`
	Enabled      bool       `json:"enabled"`
	Priority     int        `json:"priority"`
	ScopeType    string     `json:"scope_type"` // "global", "category", "torrent"
	ScopeID      *int       `json:"scope_id,omitempty"`
	Trigger      string     `json:"trigger"`
	RunOnce      bool       `json:"run_once"`
	CooldownSecs *int       `json:"cooldown_secs,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// CreateRuleRequest is the request for creating a rule
type CreateRuleRequest struct {
	Name         string `json:"name"`
	Slug         string `json:"slug,omitempty"`
	Description  string `json:"description,omitempty"`
	Enabled      *bool  `json:"enabled,omitempty"`
	Priority     *int   `json:"priority,omitempty"`
	ScopeType    string `json:"scope_type"`
	ScopeID      *int   `json:"scope_id,omitempty"`
	Trigger      string `json:"trigger,omitempty"`
	RunOnce      *bool  `json:"run_once,omitempty"`
	CooldownSecs *int   `json:"cooldown_secs,omitempty"`
}

// UpdateRuleRequest is the request for updating a rule
type UpdateRuleRequest struct {
	Name         *string `json:"name,omitempty"`
	Slug         *string `json:"slug,omitempty"`
	Description  *string `json:"description,omitempty"`
	Enabled      *bool   `json:"enabled,omitempty"`
	Priority     *int    `json:"priority,omitempty"`
	ScopeType    *string `json:"scope_type,omitempty"`
	ScopeID      *int    `json:"scope_id,omitempty"`
	Trigger      *string `json:"trigger,omitempty"`
	RunOnce      *bool   `json:"run_once,omitempty"`
	CooldownSecs *int    `json:"cooldown_secs,omitempty"`
}

// RuleHistory represents a rule execution history entry
type RuleHistory struct {
	ID        int       `json:"id"`
	RuleID    int       `json:"rule_id"`
	TorrentID string    `json:"torrent_id"`
	Action    string    `json:"action"`
	Result    string    `json:"result"`
	CreatedAt time.Time `json:"created_at"`
}

// EvaluateRulesRequest is the request for evaluating rules
type EvaluateRulesRequest struct {
	DryRun bool `json:"dry_run"`
}

// EvaluateRulesResult is the result of rule evaluation
type EvaluateRulesResult struct {
	TorrentID   string `json:"torrent_id"`
	RuleID      int    `json:"rule_id"`
	RuleName    string `json:"rule_name"`
	Action      string `json:"action"`
	WouldExecute bool  `json:"would_execute,omitempty"` // For dry run
}

// TorrentRuleSettings represents rule settings for a torrent
type TorrentRuleSettings struct {
	InheritGlobalRules   bool `json:"inherit_global_rules"`
	InheritCategoryRules bool `json:"inherit_category_rules"`
}

// UpdateTorrentRuleSettingsRequest is the request for updating torrent rule settings
type UpdateTorrentRuleSettingsRequest struct {
	InheritGlobalRules   *bool `json:"inherit_global_rules,omitempty"`
	InheritCategoryRules *bool `json:"inherit_category_rules,omitempty"`
}

// TorrentRuleOverride represents a rule override for a torrent
type TorrentRuleOverride struct {
	RuleID  int  `json:"rule_id"`
	Enabled bool `json:"enabled"`
}

// SetRuleOverrideRequest is the request for setting a rule override
type SetRuleOverrideRequest struct {
	Enabled bool `json:"enabled"`
}

// ServerInfo represents server information
type ServerInfo struct {
	Version  string `json:"version"`
	Engine   string `json:"engine"`
	Platform string `json:"platform"`
}

// ServerStats represents global server statistics
type ServerStats struct {
	DownloadSpeed int64 `json:"download_speed"`
	UploadSpeed   int64 `json:"upload_speed"`
	TotalDownload int64 `json:"total_download"`
	TotalUpload   int64 `json:"total_upload"`
	TorrentCount  int   `json:"torrent_count"`
	Uptime        int64 `json:"uptime"`
	FreeSpace     int64 `json:"free_space"`
}

// TorrentSource represents the source for adding a torrent
type TorrentSource struct {
	Type string `json:"type"` // "magnet", "file", "url"
	URI  string `json:"uri,omitempty"`
	Data string `json:"data,omitempty"` // base64 encoded .torrent file
	URL  string `json:"url,omitempty"`
}

// AddTorrentRequest is the request body for adding a torrent
type AddTorrentRequest struct {
	Source  TorrentSource      `json:"source"`
	Options *AddTorrentOptions `json:"options,omitempty"`
}

// AddTorrentOptions are options for adding a torrent
type AddTorrentOptions struct {
	// Engine settings
	SavePath   string `json:"save_path,omitempty"`
	Paused     *bool  `json:"paused,omitempty"`
	Sequential *bool  `json:"sequential,omitempty"`
	DlLimit    *int64 `json:"download_limit,omitempty"`
	UpLimit    *int64 `json:"upload_limit,omitempty"`
	Priority   *int   `json:"priority,omitempty"`

	// Category & Tags (accepts ID or slug/name)
	CategoryID interface{}   `json:"category_id,omitempty"` // int or string
	AddTags    []interface{} `json:"add_tags,omitempty"`    // []int or []string

	// Rule settings
	InheritGlobalRules   *bool         `json:"inherit_global_rules,omitempty"`
	InheritCategoryRules *bool         `json:"inherit_category_rules,omitempty"`
	EnableRules          []interface{} `json:"enable_rules,omitempty"`  // []int or []string (slug)
	DisableRules         []interface{} `json:"disable_rules,omitempty"` // []int or []string (slug)

	// File priorities
	FilePriorities []FilePriority `json:"file_priorities,omitempty"`
}

// SetTorrentOptions are options for updating a torrent
type SetTorrentOptions struct {
	// Engine settings
	DlLimit    *int64 `json:"download_limit,omitempty"`
	UpLimit    *int64 `json:"upload_limit,omitempty"`
	Sequential *bool  `json:"sequential,omitempty"`
	Priority   *int   `json:"priority,omitempty"`
	Paused     *bool  `json:"paused,omitempty"`
	SavePath   string `json:"save_path,omitempty"`

	// Category & Tags (accepts ID or slug/name)
	CategoryID interface{}   `json:"category_id,omitempty"` // int or string
	AddTags    []interface{} `json:"add_tags,omitempty"`    // []int or []string
	RemoveTags []interface{} `json:"remove_tags,omitempty"` // []int or []string

	// Rule settings
	InheritGlobalRules   *bool         `json:"inherit_global_rules,omitempty"`
	InheritCategoryRules *bool         `json:"inherit_category_rules,omitempty"`
	EnableRules          []interface{} `json:"enable_rules,omitempty"`
	DisableRules         []interface{} `json:"disable_rules,omitempty"`
	ResetRules           []interface{} `json:"reset_rules,omitempty"`

	// File priorities
	FilePriorities []FilePriority `json:"file_priorities,omitempty"`
}

// FilePriority sets the priority for a file in a torrent
type FilePriority struct {
	Index    int `json:"index"`
	Priority int `json:"priority"` // 0=skip, 1=normal, 2=high
}

// SetFilePriorityRequest is the request for setting file priorities
type SetFilePriorityRequest struct {
	Priorities []FilePriority `json:"priorities"`
}

// BulkActionRequest is the request for bulk torrent actions
type BulkActionRequest struct {
	IDs    []string    `json:"ids"`
	Action interface{} `json:"action"` // "Pause", "Resume", "Recheck", or {"Remove": {"delete_files": true}}
}

// RemoveAction is used in BulkActionRequest for removing torrents
type RemoveAction struct {
	Remove RemoveOptions `json:"Remove"`
}

// RemoveOptions are options for the remove action
type RemoveOptions struct {
	DeleteFiles bool `json:"delete_files"`
}

// TorrentFile represents a file within a torrent
type TorrentFile struct {
	Index    int     `json:"index"`
	Name     string  `json:"name"`
	Size     int64   `json:"size"`
	Progress float64 `json:"progress"`
	Priority int     `json:"priority"`
}

// Peer represents a connected peer
type Peer struct {
	IP         string  `json:"ip"`
	Port       int     `json:"port"`
	Client     string  `json:"client"`
	Progress   float64 `json:"progress"`
	DlSpeed    int64   `json:"dl_speed"`
	UpSpeed    int64   `json:"up_speed"`
	Downloaded int64   `json:"downloaded"`
	Uploaded   int64   `json:"uploaded"`
}

// Setting represents a key-value setting
type Setting struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}
