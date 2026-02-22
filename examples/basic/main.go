package main

import (
	"fmt"
	"log"

	"github.com/tetrahydroc/go-crabbit"
)

func main() {
	// Create a new client
	client := crabbit.NewClient(crabbit.Config{
		Host:   "http://localhost:6880",
		APIKey: "your-api-key", // Optional if auth is disabled
	})

	// Test connection
	info, err := client.GetInfo()
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	fmt.Printf("Connected to Crabbit %s (%s)\n", info.Version, info.Engine)

	// List torrents
	torrents, err := client.GetTorrents()
	if err != nil {
		log.Fatalf("Failed to get torrents: %v", err)
	}
	fmt.Printf("Found %d torrents\n", len(torrents))

	for _, t := range torrents {
		fmt.Printf("  - %s [%s] %.1f%%\n", t.Name, t.State, t.Stats.Progress)
	}

	// Add a torrent with options
	paused := true
	torrent, err := client.AddTorrentMagnet("magnet:?xt=urn:btih:...", &crabbit.AddTorrentOptions{
		SavePath:   "/downloads/movies",
		Paused:     &paused,
		CategoryID: "movies", // Can use slug or ID
		AddTags:    []interface{}{"hd", "favorites"},
	})
	if err != nil {
		log.Printf("Failed to add torrent: %v", err)
	} else {
		fmt.Printf("Added torrent: %s\n", torrent.Name)
	}
}
