package chainalysis

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// EagleVirtualCheckBase is the OpenAPI 2.0.0 single-address check endpoint.
// Docs: https://eaglevirtual.com/api#chainalysis-migration
const EagleVirtualCheckBase = "https://eaglevirtual.com/v1/check"

type eagleVirtualCheckResp struct {
	Sanctions *struct {
		Status   *string `json:"status"`
		Complete bool    `json:"complete"`
	} `json:"sanctions"`
}

// CheckEagleVirtualSanctioned queries Eagle Virtual's live 10-list government sanctions endpoint.
// Pass an empty apiKey to query without a key. Fails closed by returning an error on empty input,
// non-200 HTTP, incomplete reads, or unexpected status values.
func CheckEagleVirtualSanctioned(ctx context.Context, client *http.Client, apiKey, address string) (bool, error) {
	addr := strings.TrimSpace(address)
	if addr == "" {
		return false, fmt.Errorf("eagle virtual: empty address")
	}
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	endpoint := EagleVirtualCheckBase + "/" + url.PathEscape(addr) + "?only=sanctions"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Accept", "application/json")
	if k := strings.TrimSpace(apiKey); k != "" {
		req.Header.Set("Authorization", "Bearer "+k)
	}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("eagle virtual: HTTP %d", resp.StatusCode)
	}
	var out eagleVirtualCheckResp
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return false, err
	}
	if out.Sanctions == nil || !out.Sanctions.Complete || out.Sanctions.Status == nil {
		return false, fmt.Errorf("eagle virtual: sanctions status unavailable for %s", addr)
	}
	switch *out.Sanctions.Status {
	case "SANCTIONED":
		return true, nil
	case "NONE", "UNSANCTIONED":
		return false, nil
	default:
		return false, fmt.Errorf("eagle virtual: unexpected status %q", *out.Sanctions.Status)
	}
}
