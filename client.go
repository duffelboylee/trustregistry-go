// Package trustregistry provides a client for Texas Business Verification.
package trustregistry

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	endpoint string
	apiKey   string
	http     *http.Client
}

// New creates a client for an authorized HTTPS TrustRegistry deployment.
func New(baseURL, apiKey string) (*Client, error) {
	origin, err := url.Parse(baseURL)
	if err != nil || origin.Scheme != "https" || origin.Hostname() == "" || origin.User != nil {
		return nil, fmt.Errorf("use a trusted HTTPS API base URL")
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("a TrustRegistry API key is required")
	}
	endpoint := url.URL{Scheme: "https", Host: origin.Host, Path: "/api/v1/verify"}
	return &Client{
		endpoint: endpoint.String(),
		apiKey:   strings.TrimSpace(apiKey),
		http: &http.Client{
			Timeout: 15 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

type VerifyRequest struct {
	Query        string `json:"query"`
	Jurisdiction string `json:"jurisdiction,omitempty"`
	Limit        int    `json:"limit,omitempty"`
}

type VerifyResponse struct {
	Object       string            `json:"object"`
	Query        string            `json:"query"`
	Jurisdiction *string           `json:"jurisdiction"`
	Count        int               `json:"count"`
	Results      []json.RawMessage `json:"results"`
	Source       string            `json:"source"`
	RequestID    string            `json:"request_id"`
	LatencyMS    int               `json:"latency_ms"`
}

type APIError struct {
	Status    int
	Code      string
	Message   string
	RequestID string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("TrustRegistry API %d (%s): %s", e.Status, e.Code, e.Message)
}

// VerifyBusiness returns matching records. A successful no-match has an empty results slice.
func (c *Client) VerifyBusiness(ctx context.Context, input VerifyRequest) (*VerifyResponse, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	requestID := resp.Header.Get("x-request-id")
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var envelope struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
			RequestID string `json:"request_id"`
		}
		failure := &APIError{resp.StatusCode, "HTTP_ERROR", "Business verification failed.", requestID}
		if json.NewDecoder(resp.Body).Decode(&envelope) == nil {
			if envelope.Error.Code != "" {
				failure.Code = envelope.Error.Code
			}
			if envelope.Error.Message != "" {
				failure.Message = envelope.Error.Message
			}
			if envelope.RequestID != "" {
				failure.RequestID = envelope.RequestID
			}
		}
		return nil, failure
	}
	var result VerifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || result.Object != "verification.search" || result.Results == nil {
		return nil, &APIError{resp.StatusCode, "INVALID_RESPONSE", "Unexpected business verification response.", requestID}
	}
	return &result, nil
}
