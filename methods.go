package crabbit

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
)

// --- Server Methods ---

// Ping checks if the server is reachable (no auth required)
func (c *Client) Ping() error {
	return c.PingCtx(context.Background())
}

func (c *Client) PingCtx(ctx context.Context) error {
	_, err := c.get(ctx, "ping", nil)
	return err
}

// GetInfo returns server version, engine, and platform info
func (c *Client) GetInfo() (*ServerInfo, error) {
	return c.GetInfoCtx(context.Background())
}

func (c *Client) GetInfoCtx(ctx context.Context) (*ServerInfo, error) {
	resp, err := c.get(ctx, "info", nil)
	if err != nil {
		return nil, err
	}

	var info ServerInfo
	if err := json.Unmarshal(resp.Data, &info); err != nil {
		return nil, fmt.Errorf("failed to parse server info: %w", err)
	}

	return &info, nil
}

// GetStats returns global server statistics
func (c *Client) GetStats() (*ServerStats, error) {
	return c.GetStatsCtx(context.Background())
}

func (c *Client) GetStatsCtx(ctx context.Context) (*ServerStats, error) {
	resp, err := c.get(ctx, "stats", nil)
	if err != nil {
		return nil, err
	}

	var stats ServerStats
	if err := json.Unmarshal(resp.Data, &stats); err != nil {
		return nil, fmt.Errorf("failed to parse server stats: %w", err)
	}

	return &stats, nil
}

// Shutdown initiates a graceful server shutdown
func (c *Client) Shutdown() error {
	return c.ShutdownCtx(context.Background())
}

func (c *Client) ShutdownCtx(ctx context.Context) error {
	_, err := c.post(ctx, "shutdown", nil)
	return err
}

// --- Torrent Methods ---

// GetTorrents returns all torrents
func (c *Client) GetTorrents() ([]Torrent, error) {
	return c.GetTorrentsCtx(context.Background())
}

func (c *Client) GetTorrentsCtx(ctx context.Context) ([]Torrent, error) {
	resp, err := c.get(ctx, "torrents", nil)
	if err != nil {
		return nil, err
	}

	var torrents []Torrent
	if err := json.Unmarshal(resp.Data, &torrents); err != nil {
		return nil, fmt.Errorf("failed to parse torrents: %w", err)
	}

	return torrents, nil
}

// GetTorrent returns a specific torrent by info_hash
func (c *Client) GetTorrent(infoHash string) (*Torrent, error) {
	return c.GetTorrentCtx(context.Background(), infoHash)
}

func (c *Client) GetTorrentCtx(ctx context.Context, infoHash string) (*Torrent, error) {
	resp, err := c.get(ctx, fmt.Sprintf("torrents/%s", infoHash), nil)
	if err != nil {
		return nil, err
	}

	var torrent Torrent
	if err := json.Unmarshal(resp.Data, &torrent); err != nil {
		return nil, fmt.Errorf("failed to parse torrent: %w", err)
	}

	return &torrent, nil
}

// AddTorrentMagnet adds a torrent from a magnet link
func (c *Client) AddTorrentMagnet(magnetURI string, opts *AddTorrentOptions) (*Torrent, error) {
	return c.AddTorrentMagnetCtx(context.Background(), magnetURI, opts)
}

func (c *Client) AddTorrentMagnetCtx(ctx context.Context, magnetURI string, opts *AddTorrentOptions) (*Torrent, error) {
	req := AddTorrentRequest{
		Source: TorrentSource{
			Type: "magnet",
			URI:  magnetURI,
		},
		Options: opts,
	}

	return c.addTorrent(ctx, req)
}

// AddTorrentFile adds a torrent from a .torrent file (raw bytes)
func (c *Client) AddTorrentFile(data []byte, opts *AddTorrentOptions) (*Torrent, error) {
	return c.AddTorrentFileCtx(context.Background(), data, opts)
}

func (c *Client) AddTorrentFileCtx(ctx context.Context, data []byte, opts *AddTorrentOptions) (*Torrent, error) {
	req := AddTorrentRequest{
		Source: TorrentSource{
			Type: "file",
			Data: base64.StdEncoding.EncodeToString(data),
		},
		Options: opts,
	}

	return c.addTorrent(ctx, req)
}

// AddTorrentURL adds a torrent from a URL
func (c *Client) AddTorrentURL(torrentURL string, opts *AddTorrentOptions) (*Torrent, error) {
	return c.AddTorrentURLCtx(context.Background(), torrentURL, opts)
}

func (c *Client) AddTorrentURLCtx(ctx context.Context, torrentURL string, opts *AddTorrentOptions) (*Torrent, error) {
	req := AddTorrentRequest{
		Source: TorrentSource{
			Type: "url",
			URL:  torrentURL,
		},
		Options: opts,
	}

	return c.addTorrent(ctx, req)
}

func (c *Client) addTorrent(ctx context.Context, req AddTorrentRequest) (*Torrent, error) {
	resp, err := c.post(ctx, "torrents", req)
	if err != nil {
		return nil, err
	}

	var torrent Torrent
	if err := json.Unmarshal(resp.Data, &torrent); err != nil {
		return nil, fmt.Errorf("failed to parse added torrent: %w", err)
	}

	return &torrent, nil
}

// DeleteTorrent removes a torrent
func (c *Client) DeleteTorrent(infoHash string, deleteFiles bool) error {
	return c.DeleteTorrentCtx(context.Background(), infoHash, deleteFiles)
}

func (c *Client) DeleteTorrentCtx(ctx context.Context, infoHash string, deleteFiles bool) error {
	params := map[string]string{}
	if deleteFiles {
		params["delete_files"] = "true"
	}

	_, err := c.delete(ctx, fmt.Sprintf("torrents/%s", infoHash), params)
	return err
}

// Pause pauses a torrent
func (c *Client) Pause(infoHash string) error {
	return c.PauseCtx(context.Background(), infoHash)
}

func (c *Client) PauseCtx(ctx context.Context, infoHash string) error {
	_, err := c.post(ctx, fmt.Sprintf("torrents/%s/pause", infoHash), nil)
	return err
}

// Resume resumes a torrent
func (c *Client) Resume(infoHash string) error {
	return c.ResumeCtx(context.Background(), infoHash)
}

func (c *Client) ResumeCtx(ctx context.Context, infoHash string) error {
	_, err := c.post(ctx, fmt.Sprintf("torrents/%s/resume", infoHash), nil)
	return err
}

// Recheck forces a recheck of a torrent
func (c *Client) Recheck(infoHash string) error {
	return c.RecheckCtx(context.Background(), infoHash)
}

func (c *Client) RecheckCtx(ctx context.Context, infoHash string) error {
	_, err := c.post(ctx, fmt.Sprintf("torrents/%s/recheck", infoHash), nil)
	return err
}

// SetOptions sets options for a torrent
func (c *Client) SetOptions(infoHash string, opts SetTorrentOptions) error {
	return c.SetOptionsCtx(context.Background(), infoHash, opts)
}

func (c *Client) SetOptionsCtx(ctx context.Context, infoHash string, opts SetTorrentOptions) error {
	_, err := c.post(ctx, fmt.Sprintf("torrents/%s/options", infoHash), opts)
	return err
}

// Move moves a torrent to a new location
func (c *Client) Move(infoHash string, newPath string) error {
	return c.MoveCtx(context.Background(), infoHash, newPath)
}

func (c *Client) MoveCtx(ctx context.Context, infoHash string, newPath string) error {
	body := map[string]string{"path": newPath}
	_, err := c.post(ctx, fmt.Sprintf("torrents/%s/move", infoHash), body)
	return err
}

// PauseAll pauses all torrents
func (c *Client) PauseAll() error {
	return c.PauseAllCtx(context.Background())
}

func (c *Client) PauseAllCtx(ctx context.Context) error {
	_, err := c.post(ctx, "torrents/pause-all", nil)
	return err
}

// ResumeAll resumes all torrents
func (c *Client) ResumeAll() error {
	return c.ResumeAllCtx(context.Background())
}

func (c *Client) ResumeAllCtx(ctx context.Context) error {
	_, err := c.post(ctx, "torrents/resume-all", nil)
	return err
}

// BulkAction performs an action on multiple torrents
func (c *Client) BulkAction(infoHashes []string, action interface{}) error {
	return c.BulkActionCtx(context.Background(), infoHashes, action)
}

func (c *Client) BulkActionCtx(ctx context.Context, infoHashes []string, action interface{}) error {
	req := BulkActionRequest{
		IDs:    infoHashes,
		Action: action,
	}
	_, err := c.post(ctx, "torrents/bulk", req)
	return err
}

// --- Torrent Files ---

// GetFiles returns files for a torrent
func (c *Client) GetFiles(infoHash string) ([]TorrentFile, error) {
	return c.GetFilesCtx(context.Background(), infoHash)
}

func (c *Client) GetFilesCtx(ctx context.Context, infoHash string) ([]TorrentFile, error) {
	resp, err := c.get(ctx, fmt.Sprintf("torrents/%s/files", infoHash), nil)
	if err != nil {
		return nil, err
	}

	var files []TorrentFile
	if err := json.Unmarshal(resp.Data, &files); err != nil {
		return nil, fmt.Errorf("failed to parse files: %w", err)
	}

	return files, nil
}

// SetFilePriorities sets file priorities for a torrent
func (c *Client) SetFilePriorities(infoHash string, priorities []FilePriority) error {
	return c.SetFilePrioritiesCtx(context.Background(), infoHash, priorities)
}

func (c *Client) SetFilePrioritiesCtx(ctx context.Context, infoHash string, priorities []FilePriority) error {
	req := SetFilePriorityRequest{Priorities: priorities}
	_, err := c.post(ctx, fmt.Sprintf("torrents/%s/files/priority", infoHash), req)
	return err
}

// --- Torrent Peers ---

// GetPeers returns peers for a torrent
func (c *Client) GetPeers(infoHash string) ([]Peer, error) {
	return c.GetPeersCtx(context.Background(), infoHash)
}

func (c *Client) GetPeersCtx(ctx context.Context, infoHash string) ([]Peer, error) {
	resp, err := c.get(ctx, fmt.Sprintf("torrents/%s/peers", infoHash), nil)
	if err != nil {
		return nil, err
	}

	var peers []Peer
	if err := json.Unmarshal(resp.Data, &peers); err != nil {
		return nil, fmt.Errorf("failed to parse peers: %w", err)
	}

	return peers, nil
}

// --- Torrent Trackers ---

// GetTrackers returns trackers for a torrent
func (c *Client) GetTrackers(infoHash string) ([]Tracker, error) {
	return c.GetTrackersCtx(context.Background(), infoHash)
}

func (c *Client) GetTrackersCtx(ctx context.Context, infoHash string) ([]Tracker, error) {
	resp, err := c.get(ctx, fmt.Sprintf("torrents/%s/trackers", infoHash), nil)
	if err != nil {
		return nil, err
	}

	var trackers []Tracker
	if err := json.Unmarshal(resp.Data, &trackers); err != nil {
		return nil, fmt.Errorf("failed to parse trackers: %w", err)
	}

	return trackers, nil
}

// AddTracker adds a tracker to a torrent
func (c *Client) AddTracker(infoHash string, trackerURL string) error {
	return c.AddTrackerCtx(context.Background(), infoHash, trackerURL)
}

func (c *Client) AddTrackerCtx(ctx context.Context, infoHash string, trackerURL string) error {
	body := map[string]string{"url": trackerURL}
	_, err := c.post(ctx, fmt.Sprintf("torrents/%s/trackers", infoHash), body)
	return err
}

// --- Torrent Tags ---

// GetTorrentTags returns tags for a torrent
func (c *Client) GetTorrentTags(infoHash string) ([]Tag, error) {
	return c.GetTorrentTagsCtx(context.Background(), infoHash)
}

func (c *Client) GetTorrentTagsCtx(ctx context.Context, infoHash string) ([]Tag, error) {
	resp, err := c.get(ctx, fmt.Sprintf("torrents/%s/tags", infoHash), nil)
	if err != nil {
		return nil, err
	}

	var tags []Tag
	if err := json.Unmarshal(resp.Data, &tags); err != nil {
		return nil, fmt.Errorf("failed to parse tags: %w", err)
	}

	return tags, nil
}

// AddTorrentTag adds a tag to a torrent
func (c *Client) AddTorrentTag(infoHash string, tagID int) error {
	return c.AddTorrentTagCtx(context.Background(), infoHash, tagID)
}

func (c *Client) AddTorrentTagCtx(ctx context.Context, infoHash string, tagID int) error {
	body := map[string]int{"tag_id": tagID}
	_, err := c.post(ctx, fmt.Sprintf("torrents/%s/tags", infoHash), body)
	return err
}

// RemoveTorrentTag removes a tag from a torrent
func (c *Client) RemoveTorrentTag(infoHash string, tagID int) error {
	return c.RemoveTorrentTagCtx(context.Background(), infoHash, tagID)
}

func (c *Client) RemoveTorrentTagCtx(ctx context.Context, infoHash string, tagID int) error {
	_, err := c.delete(ctx, fmt.Sprintf("torrents/%s/tags/%d", infoHash, tagID), nil)
	return err
}

// --- Torrent Category ---

// SetTorrentCategory sets the category for a torrent
func (c *Client) SetTorrentCategory(infoHash string, categoryID interface{}) error {
	return c.SetTorrentCategoryCtx(context.Background(), infoHash, categoryID)
}

func (c *Client) SetTorrentCategoryCtx(ctx context.Context, infoHash string, categoryID interface{}) error {
	body := map[string]interface{}{"category_id": categoryID}
	_, err := c.put(ctx, fmt.Sprintf("torrents/%s/category", infoHash), body)
	return err
}

// RemoveTorrentCategory removes the category from a torrent
func (c *Client) RemoveTorrentCategory(infoHash string) error {
	return c.RemoveTorrentCategoryCtx(context.Background(), infoHash)
}

func (c *Client) RemoveTorrentCategoryCtx(ctx context.Context, infoHash string) error {
	_, err := c.delete(ctx, fmt.Sprintf("torrents/%s/category", infoHash), nil)
	return err
}

// --- Torrent Rule Settings ---

// GetTorrentRuleSettings returns rule settings for a torrent
func (c *Client) GetTorrentRuleSettings(infoHash string) (*TorrentRuleSettings, error) {
	return c.GetTorrentRuleSettingsCtx(context.Background(), infoHash)
}

func (c *Client) GetTorrentRuleSettingsCtx(ctx context.Context, infoHash string) (*TorrentRuleSettings, error) {
	resp, err := c.get(ctx, fmt.Sprintf("torrents/%s/rule-settings", infoHash), nil)
	if err != nil {
		return nil, err
	}

	var settings TorrentRuleSettings
	if err := json.Unmarshal(resp.Data, &settings); err != nil {
		return nil, fmt.Errorf("failed to parse rule settings: %w", err)
	}

	return &settings, nil
}

// UpdateTorrentRuleSettings updates rule settings for a torrent
func (c *Client) UpdateTorrentRuleSettings(infoHash string, settings UpdateTorrentRuleSettingsRequest) error {
	return c.UpdateTorrentRuleSettingsCtx(context.Background(), infoHash, settings)
}

func (c *Client) UpdateTorrentRuleSettingsCtx(ctx context.Context, infoHash string, settings UpdateTorrentRuleSettingsRequest) error {
	_, err := c.put(ctx, fmt.Sprintf("torrents/%s/rule-settings", infoHash), settings)
	return err
}

// --- Torrent Rule Overrides ---

// GetTorrentRuleOverrides returns rule overrides for a torrent
func (c *Client) GetTorrentRuleOverrides(infoHash string) ([]TorrentRuleOverride, error) {
	return c.GetTorrentRuleOverridesCtx(context.Background(), infoHash)
}

func (c *Client) GetTorrentRuleOverridesCtx(ctx context.Context, infoHash string) ([]TorrentRuleOverride, error) {
	resp, err := c.get(ctx, fmt.Sprintf("torrents/%s/rules", infoHash), nil)
	if err != nil {
		return nil, err
	}

	var overrides []TorrentRuleOverride
	if err := json.Unmarshal(resp.Data, &overrides); err != nil {
		return nil, fmt.Errorf("failed to parse rule overrides: %w", err)
	}

	return overrides, nil
}

// SetTorrentRuleOverride sets a rule override for a torrent
func (c *Client) SetTorrentRuleOverride(infoHash string, ruleID int, enabled bool) error {
	return c.SetTorrentRuleOverrideCtx(context.Background(), infoHash, ruleID, enabled)
}

func (c *Client) SetTorrentRuleOverrideCtx(ctx context.Context, infoHash string, ruleID int, enabled bool) error {
	body := SetRuleOverrideRequest{Enabled: enabled}
	_, err := c.post(ctx, fmt.Sprintf("torrents/%s/rules/%d", infoHash, ruleID), body)
	return err
}

// RemoveTorrentRuleOverride removes a rule override from a torrent
func (c *Client) RemoveTorrentRuleOverride(infoHash string, ruleID int) error {
	return c.RemoveTorrentRuleOverrideCtx(context.Background(), infoHash, ruleID)
}

func (c *Client) RemoveTorrentRuleOverrideCtx(ctx context.Context, infoHash string, ruleID int) error {
	_, err := c.delete(ctx, fmt.Sprintf("torrents/%s/rules/%d", infoHash, ruleID), nil)
	return err
}

// --- Category Methods ---

// GetCategories returns all categories
func (c *Client) GetCategories() ([]Category, error) {
	return c.GetCategoriesCtx(context.Background())
}

func (c *Client) GetCategoriesCtx(ctx context.Context) ([]Category, error) {
	resp, err := c.get(ctx, "categories", nil)
	if err != nil {
		return nil, err
	}

	var categories []Category
	if err := json.Unmarshal(resp.Data, &categories); err != nil {
		return nil, fmt.Errorf("failed to parse categories: %w", err)
	}

	return categories, nil
}

// GetCategory returns a category by ID or slug
func (c *Client) GetCategory(idOrSlug string) (*Category, error) {
	return c.GetCategoryCtx(context.Background(), idOrSlug)
}

func (c *Client) GetCategoryCtx(ctx context.Context, idOrSlug string) (*Category, error) {
	resp, err := c.get(ctx, fmt.Sprintf("categories/%s", idOrSlug), nil)
	if err != nil {
		return nil, err
	}

	var category Category
	if err := json.Unmarshal(resp.Data, &category); err != nil {
		return nil, fmt.Errorf("failed to parse category: %w", err)
	}

	return &category, nil
}

// CreateCategory creates a new category
func (c *Client) CreateCategory(req CreateCategoryRequest) (*Category, error) {
	return c.CreateCategoryCtx(context.Background(), req)
}

func (c *Client) CreateCategoryCtx(ctx context.Context, req CreateCategoryRequest) (*Category, error) {
	resp, err := c.post(ctx, "categories", req)
	if err != nil {
		return nil, err
	}

	var category Category
	if err := json.Unmarshal(resp.Data, &category); err != nil {
		return nil, fmt.Errorf("failed to parse category: %w", err)
	}

	return &category, nil
}

// UpdateCategory updates a category
func (c *Client) UpdateCategory(id int, req UpdateCategoryRequest) (*Category, error) {
	return c.UpdateCategoryCtx(context.Background(), id, req)
}

func (c *Client) UpdateCategoryCtx(ctx context.Context, id int, req UpdateCategoryRequest) (*Category, error) {
	resp, err := c.put(ctx, fmt.Sprintf("categories/%d", id), req)
	if err != nil {
		return nil, err
	}

	var category Category
	if err := json.Unmarshal(resp.Data, &category); err != nil {
		return nil, fmt.Errorf("failed to parse category: %w", err)
	}

	return &category, nil
}

// DeleteCategory deletes a category
func (c *Client) DeleteCategory(id int) error {
	return c.DeleteCategoryCtx(context.Background(), id)
}

func (c *Client) DeleteCategoryCtx(ctx context.Context, id int) error {
	_, err := c.delete(ctx, fmt.Sprintf("categories/%d", id), nil)
	return err
}

// --- Tag Methods ---

// GetTags returns all tags
func (c *Client) GetTags() ([]Tag, error) {
	return c.GetTagsCtx(context.Background())
}

func (c *Client) GetTagsCtx(ctx context.Context) ([]Tag, error) {
	resp, err := c.get(ctx, "tags", nil)
	if err != nil {
		return nil, err
	}

	var tags []Tag
	if err := json.Unmarshal(resp.Data, &tags); err != nil {
		return nil, fmt.Errorf("failed to parse tags: %w", err)
	}

	return tags, nil
}

// CreateTag creates a new tag
func (c *Client) CreateTag(name string) (*Tag, error) {
	return c.CreateTagCtx(context.Background(), name)
}

func (c *Client) CreateTagCtx(ctx context.Context, name string) (*Tag, error) {
	req := CreateTagRequest{Name: name}
	resp, err := c.post(ctx, "tags", req)
	if err != nil {
		return nil, err
	}

	var tag Tag
	if err := json.Unmarshal(resp.Data, &tag); err != nil {
		return nil, fmt.Errorf("failed to parse tag: %w", err)
	}

	return &tag, nil
}

// UpdateTag updates a tag
func (c *Client) UpdateTag(id int, name string) (*Tag, error) {
	return c.UpdateTagCtx(context.Background(), id, name)
}

func (c *Client) UpdateTagCtx(ctx context.Context, id int, name string) (*Tag, error) {
	req := UpdateTagRequest{Name: name}
	resp, err := c.put(ctx, fmt.Sprintf("tags/%d", id), req)
	if err != nil {
		return nil, err
	}

	var tag Tag
	if err := json.Unmarshal(resp.Data, &tag); err != nil {
		return nil, fmt.Errorf("failed to parse tag: %w", err)
	}

	return &tag, nil
}

// DeleteTag deletes a tag
func (c *Client) DeleteTag(id int) error {
	return c.DeleteTagCtx(context.Background(), id)
}

func (c *Client) DeleteTagCtx(ctx context.Context, id int) error {
	_, err := c.delete(ctx, fmt.Sprintf("tags/%d", id), nil)
	return err
}

// --- Rule Methods ---

// GetRules returns all rules
func (c *Client) GetRules() ([]Rule, error) {
	return c.GetRulesCtx(context.Background())
}

func (c *Client) GetRulesCtx(ctx context.Context) ([]Rule, error) {
	return c.GetRulesWithScopeCtx(ctx, "")
}

// GetRulesWithScope returns rules filtered by scope type
func (c *Client) GetRulesWithScope(scopeType string) ([]Rule, error) {
	return c.GetRulesWithScopeCtx(context.Background(), scopeType)
}

func (c *Client) GetRulesWithScopeCtx(ctx context.Context, scopeType string) ([]Rule, error) {
	params := map[string]string{}
	if scopeType != "" {
		params["scope_type"] = scopeType
	}

	resp, err := c.get(ctx, "rules", params)
	if err != nil {
		return nil, err
	}

	var rules []Rule
	if err := json.Unmarshal(resp.Data, &rules); err != nil {
		return nil, fmt.Errorf("failed to parse rules: %w", err)
	}

	return rules, nil
}

// GetRule returns a rule by ID or slug
func (c *Client) GetRule(idOrSlug string) (*Rule, error) {
	return c.GetRuleCtx(context.Background(), idOrSlug)
}

func (c *Client) GetRuleCtx(ctx context.Context, idOrSlug string) (*Rule, error) {
	resp, err := c.get(ctx, fmt.Sprintf("rules/%s", idOrSlug), nil)
	if err != nil {
		return nil, err
	}

	var rule Rule
	if err := json.Unmarshal(resp.Data, &rule); err != nil {
		return nil, fmt.Errorf("failed to parse rule: %w", err)
	}

	return &rule, nil
}

// CreateRule creates a new rule
func (c *Client) CreateRule(req CreateRuleRequest) (*Rule, error) {
	return c.CreateRuleCtx(context.Background(), req)
}

func (c *Client) CreateRuleCtx(ctx context.Context, req CreateRuleRequest) (*Rule, error) {
	resp, err := c.post(ctx, "rules", req)
	if err != nil {
		return nil, err
	}

	var rule Rule
	if err := json.Unmarshal(resp.Data, &rule); err != nil {
		return nil, fmt.Errorf("failed to parse rule: %w", err)
	}

	return &rule, nil
}

// UpdateRule updates a rule
func (c *Client) UpdateRule(id int, req UpdateRuleRequest) (*Rule, error) {
	return c.UpdateRuleCtx(context.Background(), id, req)
}

func (c *Client) UpdateRuleCtx(ctx context.Context, id int, req UpdateRuleRequest) (*Rule, error) {
	resp, err := c.put(ctx, fmt.Sprintf("rules/%d", id), req)
	if err != nil {
		return nil, err
	}

	var rule Rule
	if err := json.Unmarshal(resp.Data, &rule); err != nil {
		return nil, fmt.Errorf("failed to parse rule: %w", err)
	}

	return &rule, nil
}

// DeleteRule deletes a rule
func (c *Client) DeleteRule(id int) error {
	return c.DeleteRuleCtx(context.Background(), id)
}

func (c *Client) DeleteRuleCtx(ctx context.Context, id int) error {
	_, err := c.delete(ctx, fmt.Sprintf("rules/%d", id), nil)
	return err
}

// ToggleRule toggles a rule's enabled state
func (c *Client) ToggleRule(id int) error {
	return c.ToggleRuleCtx(context.Background(), id)
}

func (c *Client) ToggleRuleCtx(ctx context.Context, id int) error {
	_, err := c.post(ctx, fmt.Sprintf("rules/%d/toggle", id), nil)
	return err
}

// GetRuleHistory returns execution history for a rule
func (c *Client) GetRuleHistory(id int) ([]RuleHistory, error) {
	return c.GetRuleHistoryCtx(context.Background(), id)
}

func (c *Client) GetRuleHistoryCtx(ctx context.Context, id int) ([]RuleHistory, error) {
	resp, err := c.get(ctx, fmt.Sprintf("rules/%d/history", id), nil)
	if err != nil {
		return nil, err
	}

	var history []RuleHistory
	if err := json.Unmarshal(resp.Data, &history); err != nil {
		return nil, fmt.Errorf("failed to parse rule history: %w", err)
	}

	return history, nil
}

// EvaluateRules evaluates rules for all torrents
func (c *Client) EvaluateRules(dryRun bool) ([]EvaluateRulesResult, error) {
	return c.EvaluateRulesCtx(context.Background(), dryRun)
}

func (c *Client) EvaluateRulesCtx(ctx context.Context, dryRun bool) ([]EvaluateRulesResult, error) {
	req := EvaluateRulesRequest{DryRun: dryRun}
	resp, err := c.post(ctx, "rules/evaluate", req)
	if err != nil {
		return nil, err
	}

	var results []EvaluateRulesResult
	if err := json.Unmarshal(resp.Data, &results); err != nil {
		return nil, fmt.Errorf("failed to parse evaluation results: %w", err)
	}

	return results, nil
}

// EvaluateRulesForTorrent evaluates rules for a specific torrent
func (c *Client) EvaluateRulesForTorrent(infoHash string, dryRun bool) ([]EvaluateRulesResult, error) {
	return c.EvaluateRulesForTorrentCtx(context.Background(), infoHash, dryRun)
}

func (c *Client) EvaluateRulesForTorrentCtx(ctx context.Context, infoHash string, dryRun bool) ([]EvaluateRulesResult, error) {
	req := EvaluateRulesRequest{DryRun: dryRun}
	resp, err := c.post(ctx, fmt.Sprintf("rules/evaluate/%s", infoHash), req)
	if err != nil {
		return nil, err
	}

	var results []EvaluateRulesResult
	if err := json.Unmarshal(resp.Data, &results); err != nil {
		return nil, fmt.Errorf("failed to parse evaluation results: %w", err)
	}

	return results, nil
}

// --- Settings Methods ---

// GetSetting returns a setting value
func (c *Client) GetSetting(key string) (*Setting, error) {
	return c.GetSettingCtx(context.Background(), key)
}

func (c *Client) GetSettingCtx(ctx context.Context, key string) (*Setting, error) {
	resp, err := c.get(ctx, fmt.Sprintf("settings/%s", key), nil)
	if err != nil {
		return nil, err
	}

	var setting Setting
	if err := json.Unmarshal(resp.Data, &setting); err != nil {
		return nil, fmt.Errorf("failed to parse setting: %w", err)
	}

	return &setting, nil
}

// SetSetting sets a setting value
func (c *Client) SetSetting(key string, value interface{}) error {
	return c.SetSettingCtx(context.Background(), key, value)
}

func (c *Client) SetSettingCtx(ctx context.Context, key string, value interface{}) error {
	body := map[string]interface{}{"value": value}
	_, err := c.put(ctx, fmt.Sprintf("settings/%s", key), body)
	return err
}

// DeleteSetting deletes a setting
func (c *Client) DeleteSetting(key string) error {
	return c.DeleteSettingCtx(context.Background(), key)
}

func (c *Client) DeleteSettingCtx(ctx context.Context, key string) error {
	_, err := c.delete(ctx, fmt.Sprintf("settings/%s", key), nil)
	return err
}
