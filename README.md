# go-crabbit

Go client library for the [Crabbit](https://github.com/tetrahydroc/go-crabbit) torrent client API.

## Installation

```bash
go get github.com/tetrahydroc/go-crabbit
```

## Usage

```go
package main

import (
    "fmt"
    "log"

    "github.com/tetrahydroc/go-crabbit"
)

func main() {
    // Create client
    client := crabbit.NewClient(crabbit.Config{
        Host:   "http://localhost:6880",
        APIKey: "your-api-key", // Optional if auth disabled
    })

    // Test connection
    info, err := client.GetInfo()
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Connected to Crabbit %s\n", info.Version)

    // List torrents
    torrents, err := client.GetTorrents()
    if err != nil {
        log.Fatal(err)
    }

    for _, t := range torrents {
        fmt.Printf("%s - %s (%.1f%%)\n", t.InfoHash, t.Name, t.Stats.Progress)
    }

    // Add torrent with options
    paused := true
    torrent, err := client.AddTorrentMagnet("magnet:?xt=...", &crabbit.AddTorrentOptions{
        SavePath:   "/downloads",
        Paused:     &paused,
        CategoryID: "movies",
        AddTags:    []interface{}{"hd"},
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Added: %s\n", torrent.Name)
}
```

## Features

- Full API coverage for Crabbit REST API
- Context support for all methods
- Bearer token authentication
- TLS configuration
- HTTP Basic auth support (for reverse proxy setups)

## API Coverage

### Server
- `Ping()` - Health check
- `GetInfo()` - Server version info
- `GetStats()` - Global statistics
- `Shutdown()` - Graceful shutdown

### Torrents
- `GetTorrents()` - List all torrents
- `GetTorrent(infoHash)` - Get torrent details
- `AddTorrentMagnet(uri, opts)` - Add from magnet
- `AddTorrentFile(data, opts)` - Add from .torrent file
- `AddTorrentURL(url, opts)` - Add from URL
- `DeleteTorrent(infoHash, deleteFiles)` - Remove torrent
- `Pause(infoHash)` / `Resume(infoHash)` - Pause/resume
- `Recheck(infoHash)` - Force recheck
- `SetOptions(infoHash, opts)` - Update torrent options
- `Move(infoHash, path)` - Move storage location
- `PauseAll()` / `ResumeAll()` - Bulk pause/resume
- `BulkAction(hashes, action)` - Bulk operations

### Files, Peers, Trackers
- `GetFiles(infoHash)` - List files
- `SetFilePriorities(infoHash, priorities)` - Set file priorities
- `GetPeers(infoHash)` - List peers
- `GetTrackers(infoHash)` - List trackers
- `AddTracker(infoHash, url)` - Add tracker

### Categories
- `GetCategories()` - List categories
- `GetCategory(idOrSlug)` - Get category
- `CreateCategory(req)` - Create category
- `UpdateCategory(id, req)` - Update category
- `DeleteCategory(id)` - Delete category

### Tags
- `GetTags()` - List tags
- `CreateTag(name)` - Create tag
- `UpdateTag(id, name)` - Update tag
- `DeleteTag(id)` - Delete tag

### Rules
- `GetRules()` - List rules
- `GetRule(idOrSlug)` - Get rule
- `CreateRule(req)` - Create rule
- `UpdateRule(id, req)` - Update rule
- `DeleteRule(id)` - Delete rule
- `ToggleRule(id)` - Toggle enabled state
- `GetRuleHistory(id)` - Execution history
- `EvaluateRules(dryRun)` - Evaluate all rules
- `EvaluateRulesForTorrent(infoHash, dryRun)` - Evaluate for torrent

### Settings
- `GetSetting(key)` - Get setting
- `SetSetting(key, value)` - Set setting
- `DeleteSetting(key)` - Delete setting

## Not Yet Implemented

The following features are planned for Crabbit but not yet available in the API:

- **ReAnnounce** - Force tracker re-announce
- **Rename** - Rename files/folders within a torrent
- **Export** - Export .torrent file
- **Set torrent name** - Rename torrent display name
- **Global speed limits** - Set global download/upload limits
- **Logs** - Access application and peer logs
- **Piece data** - Get piece states and hashes
- **Add/ban peers** - Manually add or ban peers
- **WebSocket client** - Real-time event subscriptions

These will be added to the library as the Crabbit API expands.

## License

GPL-2.0-or-later
