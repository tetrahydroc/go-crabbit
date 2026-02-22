package crabbit

import (
	"crypto/tls"
	"io"
	"log"
	"net"
	"net/http"
	"time"
)

var (
	DefaultTimeout = 60 * time.Second
)

// Client is the Crabbit API client
type Client struct {
	cfg Config

	http    *http.Client
	timeout time.Duration

	log *log.Logger
}

// Config holds the client configuration
type Config struct {
	// Host is the Crabbit server URL (e.g., "http://localhost:6880")
	Host string

	// APIKey is the bearer token for authentication (optional if auth disabled)
	APIKey string

	// TLSSkipVerify skips TLS certificate validation
	TLSSkipVerify bool

	// BasicUser is for HTTP Basic auth (if behind reverse proxy)
	BasicUser string

	// BasicPass is for HTTP Basic auth (if behind reverse proxy)
	BasicPass string

	// Timeout in seconds for API requests
	Timeout int

	// Log is an optional logger
	Log *log.Logger
}

// NewClient creates a new Crabbit API client
func NewClient(cfg Config) *Client {
	c := &Client{
		cfg:     cfg,
		log:     log.New(io.Discard, "", log.LstdFlags),
		timeout: DefaultTimeout,
	}

	if cfg.Log != nil {
		c.log = cfg.Log
	}

	if cfg.Timeout > 0 {
		c.timeout = time.Duration(cfg.Timeout) * time.Second
	}

	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: cfg.TLSSkipVerify,
		},
	}

	c.http = &http.Client{
		Timeout:   c.timeout,
		Transport: transport,
	}

	return c
}

// WithHTTPClient allows you to provide a custom http.Client
func (c *Client) WithHTTPClient(client *http.Client) *Client {
	c.http = client
	return c
}

// GetHTTPClient returns the underlying http.Client
func (c *Client) GetHTTPClient() *http.Client {
	return c.http
}
