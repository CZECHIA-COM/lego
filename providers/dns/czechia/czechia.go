package czechia

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-acme/lego/v4/challenge/dns01"
)

const (
	envNamespace = "CZECHIA_"

	EnvAPIToken           = envNamespace + "API_TOKEN"
	EnvZone               = envNamespace + "ZONE"
	EnvTTL                = envNamespace + "TTL"
	EnvPropagationTimeout = envNamespace + "PROPAGATION_TIMEOUT"
	EnvPollingInterval    = envNamespace + "POLLING_INTERVAL"
)

const defaultBaseURL = "https://api.czechia.com/api/DNS"

type Config struct {
	APIToken           string
	BaseURL            string
	Zone               string
	TTL                int
	PropagationTimeout time.Duration
	PollingInterval    time.Duration
}

type DNSProvider struct {
	config     *Config
	httpClient *http.Client
}

type txtRequest struct {
	HostName    string `json:"hostName"`
	Text        string `json:"text"`
	TTL         int    `json:"ttl"`
	PublishZone int    `json:"publishZone"`
}

func NewDNSProvider() (*DNSProvider, error) {
	token := os.Getenv(EnvAPIToken)
	if token == "" {
		return nil, fmt.Errorf("czechia: %s is required", EnvAPIToken)
	}

	zone := os.Getenv(EnvZone)

	ttl := 3600
	if v := os.Getenv(EnvTTL); v != "" {
		var parsed int
		_, err := fmt.Sscanf(v, "%d", &parsed)
		if err != nil || parsed <= 0 {
			return nil, fmt.Errorf("czechia: invalid %s value %q", EnvTTL, v)
		}
		ttl = parsed
	}

	propagationTimeout := 2 * time.Minute
	pollingInterval := 10 * time.Second

	if v := os.Getenv(EnvPropagationTimeout); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("czechia: invalid %s value %q: %w", EnvPropagationTimeout, v, err)
		}
		propagationTimeout = d
	}

	if v := os.Getenv(EnvPollingInterval); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("czechia: invalid %s value %q: %w", EnvPollingInterval, v, err)
		}
		pollingInterval = d
	}

	config := &Config{
		APIToken:           token,
		BaseURL:            defaultBaseURL,
		Zone:               zone,
		TTL:                ttl,
		PropagationTimeout: propagationTimeout,
		PollingInterval:    pollingInterval,
	}

	return &DNSProvider{
		config: config,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

func (d *DNSProvider) Present(domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(domain, keyAuth)

	host, zone, err := d.resolveHostAndZone(info.EffectiveFQDN, domain)
	if err != nil {
		return err
	}

	req := txtRequest{
		HostName:    host,
		Text:        info.Value,
		TTL:         d.config.TTL,
		PublishZone: 1,
	}

	return d.doRequest(context.Background(), http.MethodPost, zone, req)
}

func (d *DNSProvider) CleanUp(domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(domain, keyAuth)

	host, zone, err := d.resolveHostAndZone(info.EffectiveFQDN, domain)
	if err != nil {
		return err
	}

	req := txtRequest{
		HostName:    host,
		Text:        info.Value,
		TTL:         0,
		PublishZone: 0,
	}

	return d.doRequest(context.Background(), http.MethodDelete, zone, req)
}

func (d *DNSProvider) Timeout() (timeout, interval time.Duration) {
	return d.config.PropagationTimeout, d.config.PollingInterval
}

func (d *DNSProvider) resolveHostAndZone(effectiveFQDN, domain string) (string, string, error) {
	fqdn := strings.TrimSuffix(effectiveFQDN, ".")
	zone := d.config.Zone

	// Pokud není explicitně nastavena zóna, použij domain
	if zone == "" {
		zone = dns01.UnFqdn(domain)
	}

	suffix := "." + zone
	if !strings.HasSuffix(fqdn, suffix) {
		return "", "", fmt.Errorf("czechia: fqdn %q does not belong to zone %q", fqdn, zone)
	}

	host := strings.TrimSuffix(fqdn, suffix)
	host = strings.TrimSuffix(host, ".")

	if host == "" {
		host = "@"
	}

	return host, zone, nil
}

func (d *DNSProvider) doRequest(ctx context.Context, method, zone string, payload txtRequest) error {
	url := fmt.Sprintf("%s/%s/TXT", d.config.BaseURL, zone)

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("AuthorizationToken", d.config.APIToken)

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		if len(b) > 0 {
			return fmt.Errorf("czechia API error: %s: %s", resp.Status, strings.TrimSpace(string(b)))
		}
		return fmt.Errorf("czechia API error: %s", resp.Status)
	}

	return nil
}
