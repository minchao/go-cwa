// Package cwa provides a client for the Taiwan Central Weather Administration (CWA) Open Data API.
package cwa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/go-querystring/query"
)

const (
	libraryVersion     = "0.1.0"
	defaultBaseURL     = "https://opendata.cwa.gov.tw/"
	defaultUserAgent   = "go-cwa/" + libraryVersion
	defaultHTTPTimeout = 30 * time.Second
	maxErrorBodyBytes  = 64 << 10 // 64 KiB

	// maxErrorMessageRunes caps how much of ErrorResponse.Message is included in Error().
	maxErrorMessageRunes = 256
)

type service struct {
	client *Client
}

// Client manages communication with the Taiwan Central Weather Administration (CWA) Open Data API.
type Client struct {
	client *http.Client
	token  string

	BaseURL   *url.URL
	UserAgent string

	common service // Reuse a single struct instead of allocating one for each service on the heap.

	// Services
	Forecasts     *ForecastsService
	TideForecasts *TideForecastsService
	StationObs    *StationObsService
	Warnings      *WarningsService
	Typhoons      *TyphoonsService
	Earthquakes   *EarthquakesService
	Climate       *ClimateService
	Health        *HealthService
	Astronomy     *AstronomyService
}

// NewClient returns a new CWA API client. The token is required for authentication.
// If a nil httpClient is provided, an http.Client with a 30s timeout will be used.
func NewClient(token string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultHTTPTimeout}
	}

	baseURL, _ := url.Parse(defaultBaseURL)

	c := &Client{
		client:    httpClient,
		token:     token,
		BaseURL:   baseURL,
		UserAgent: defaultUserAgent,
	}
	c.common.client = c
	c.Forecasts = (*ForecastsService)(&c.common)
	c.TideForecasts = (*TideForecastsService)(&c.common)
	c.StationObs = (*StationObsService)(&c.common)
	c.Warnings = (*WarningsService)(&c.common)
	c.Typhoons = (*TyphoonsService)(&c.common)
	c.Earthquakes = (*EarthquakesService)(&c.common)
	c.Climate = (*ClimateService)(&c.common)
	c.Health = (*HealthService)(&c.common)
	c.Astronomy = (*AstronomyService)(&c.common)
	return c
}

// NewRequest creates an API request.
func (c *Client) NewRequest(method, urlStr string, body io.Reader) (*http.Request, error) {
	rel, err := url.Parse(urlStr)
	if err != nil {
		return nil, err
	}

	u := c.BaseURL.ResolveReference(rel)

	req, err := http.NewRequest(method, u.String(), body)
	if err != nil {
		return nil, err
	}

	if c.token != "" {
		req.Header.Set("Authorization", c.token)
	}

	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	return req, nil
}

// Do sends an API request and decodes the response into v.
// If v implements io.Writer, the raw response body is copied to v.
func (c *Client) Do(ctx context.Context, req *http.Request, v any) (*http.Response, error) {
	req = req.WithContext(ctx)

	resp, err := c.client.Do(req)
	if err != nil {
		// If we got an error, and the context has been canceled,
		// the context's error is probably more useful.
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// *url.Error embeds the full request URL; redact any key in the query.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			urlErr.URL = redactURL(req.URL)
		}
		return nil, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if err := checkResponse(resp); err != nil {
		return resp, err
	}

	if v != nil {
		if w, ok := v.(io.Writer); ok {
			_, err = io.Copy(w, resp.Body)
		} else {
			err = decodeResponse(resp.Body, v)
		}
	}
	return resp, err
}

// Get makes a GET HTTP request and decodes the response into v.
func (c *Client) Get(ctx context.Context, urlStr string, v any) (*http.Response, error) {
	req, err := c.NewRequest(http.MethodGet, urlStr, nil)
	if err != nil {
		return nil, err
	}
	return c.Do(ctx, req, v)
}

// Datastore queries any /api/v1/rest/datastore/{dataID} endpoint and decodes the response into v.
// opts may be nil, url.Values, or a struct (or pointer to struct) annotated with go-querystring tags.
func (c *Client) Datastore(ctx context.Context, dataID string, opts any, v any) (*http.Response, error) {
	u, err := c.datastoreURL(dataID, opts)
	if err != nil {
		return nil, err
	}
	return c.Get(ctx, u, v)
}

func (c *Client) datastoreURL(dataID string, opts any) (string, error) {
	var values url.Values
	switch o := opts.(type) {
	case nil:
	case url.Values:
		values = o
	default:
		var err error
		values, err = query.Values(opts)
		if err != nil {
			return "", fmt.Errorf("encode query options: %w", err)
		}
	}

	u := &url.URL{
		Path:     "api/v1/rest/datastore/" + url.PathEscape(dataID),
		RawQuery: values.Encode(),
	}
	return u.String(), nil
}

// ErrorResponse reports an error caused by an API request.
type ErrorResponse struct {
	*http.Response

	// Message is the error message: the "message" (or "error") field of a JSON
	// body, the body itself when it is plain text, or the HTTP status text when
	// the body is empty or HTML.
	Message string

	// RawBody is the response body, up to 64 KiB. (Response.Body is already closed.)
	RawBody []byte
}

// Error returns a one-line description of the error. The message is truncated to
// maxErrorMessageRunes runes. An Authorization query parameter in the request URL
// is redacted.
func (e *ErrorResponse) Error() string {
	msg := truncateMessage(e.Message, maxErrorMessageRunes)
	if e.Response != nil && e.Request != nil {
		return fmt.Sprintf("%s %s: %d %s",
			e.Request.Method, redactURL(e.Request.URL), e.StatusCode, msg)
	}
	if e.Response != nil {
		return fmt.Sprintf("%d %s", e.StatusCode, msg)
	}
	return fmt.Sprintf("error: %s", msg)
}

// truncateMessage shortens s to at most n runes, noting the original length in bytes.
func truncateMessage(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	i, count := 0, 0
	for i = range s {
		if count == n {
			break
		}
		count++
	}
	return fmt.Sprintf("%s…(truncated, %d bytes)", s[:i], len(s))
}

// redactURL returns u as a string with the value of any Authorization query parameter
// replaced. It works on the raw query, so parameters that url.ParseQuery would reject
// (bad escapes, semicolons) are still redacted, and parameter order is preserved.
func redactURL(u *url.URL) string {
	if u == nil {
		return ""
	}
	if u.RawQuery == "" {
		return u.String()
	}
	parts := strings.Split(u.RawQuery, "&")
	redacted := false
	for i, p := range parts {
		key, _, _ := strings.Cut(p, "=")
		if k, err := url.QueryUnescape(key); err == nil {
			key = k
		}
		if strings.EqualFold(key, "Authorization") {
			parts[i] = "Authorization=REDACTED"
			redacted = true
		}
	}
	if !redacted {
		return u.String()
	}
	r := *u
	r.RawQuery = strings.Join(parts, "&")
	return r.String()
}

// checkResponse checks the API response for non-2xx HTTP status codes.
func checkResponse(r *http.Response) error {
	if c := r.StatusCode; 200 <= c && c <= 299 {
		return nil
	}

	errorResponse := &ErrorResponse{Response: r}
	if r.Body != nil {
		data, err := io.ReadAll(io.LimitReader(r.Body, maxErrorBodyBytes))
		errorResponse.RawBody = data
		if err != nil {
			errorResponse.Message = fmt.Sprintf("reading body: %v", err)
		} else {
			errorResponse.Message = errorMessage(data)
		}
	}
	if errorResponse.Message == "" {
		errorResponse.Message = http.StatusText(r.StatusCode)
	}
	return errorResponse
}

// errorMessage extracts the error message from a response body: the "message"
// or "error" field of a JSON object, otherwise the trimmed body. An HTML body,
// such as a gateway error page, gives "".
func errorMessage(body []byte) string {
	var v struct {
		Message string `json:"message"`
		Error   string `json:"error"`
	}
	if json.Unmarshal(body, &v) == nil {
		if msg := strings.TrimSpace(v.Message); msg != "" {
			return msg
		}
		if msg := strings.TrimSpace(v.Error); msg != "" {
			return msg
		}
	}
	msg := strings.TrimSpace(strings.TrimPrefix(string(body), "\ufeff"))
	if strings.HasPrefix(msg, "<") {
		return ""
	}
	return msg
}

// decodeResponse decodes a JSON API response body into to.
func decodeResponse(body io.Reader, to any) error {
	data, err := io.ReadAll(body)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(data, to); err != nil {
		return fmt.Errorf("error decoding body: %w", err)
	}
	return nil
}
