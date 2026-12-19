package cwa

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func newTestServer(t *testing.T) (*Client, *http.ServeMux) {
	t.Helper()
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	c := NewClient("test-token", server.Client())
	u, err := url.Parse(server.URL + "/")
	if err != nil {
		t.Fatalf("parse test server URL: %v", err)
	}
	c.BaseURL = u
	return c, mux
}

func testMethod(t *testing.T, r *http.Request, want string) {
	t.Helper()
	if got := r.Method; got != want {
		t.Errorf("Request method = %q, want %q", got, want)
	}
}

func testHeader(t *testing.T, r *http.Request, key, want string) {
	t.Helper()
	if got := r.Header.Get(key); got != want {
		t.Errorf("Header %q = %q, want %q", key, got, want)
	}
}

func testQueryValues(t *testing.T, r *http.Request, want map[string]string) {
	t.Helper()
	wantValues := url.Values{}
	for k, v := range want {
		wantValues.Set(k, v)
	}
	if got := r.URL.Query(); !reflect.DeepEqual(got, wantValues) {
		t.Errorf("Query parameters = %v, want %v", got, wantValues)
	}
}

func assertEqualJSON(t *testing.T, wantJSON []byte, gotValue any) {
	t.Helper()
	restored, err := json.Marshal(gotValue)
	if err != nil {
		t.Fatalf("json.Marshal(got) error: %v", err)
	}

	var v1, v2 any
	if err := json.Unmarshal(wantJSON, &v1); err != nil {
		t.Fatalf("json.Unmarshal(want) error: %v", err)
	}
	if err := json.Unmarshal(restored, &v2); err != nil {
		t.Fatalf("json.Unmarshal(restored) error: %v", err)
	}

	if !reflect.DeepEqual(v1, v2) {
		t.Errorf("JSON round-trip mismatch:\ngot:  %s\nwant: %s", string(restored), string(wantJSON))
	}
}

func TestNewClient(t *testing.T) {
	t.Parallel()

	c := NewClient("token", nil)
	if got, want := c.BaseURL.String(), defaultBaseURL; got != want {
		t.Errorf("NewClient BaseURL = %q, want %q", got, want)
	}
	if got, want := c.UserAgent, defaultUserAgent; got != want {
		t.Errorf("NewClient UserAgent = %q, want %q", got, want)
	}
	if c.client.Timeout != defaultHTTPTimeout {
		t.Errorf("NewClient default timeout = %v, want %v", c.client.Timeout, defaultHTTPTimeout)
	}
}

func TestClient_NewRequest(t *testing.T) {
	t.Parallel()

	c := NewClient("token", http.DefaultClient)

	inURL, outURL := "/foo", defaultBaseURL+"foo"
	inBody, outBody := "Hello, 世界", "Hello, 世界"
	req, err := c.NewRequest(http.MethodGet, inURL, strings.NewReader(inBody))
	if err != nil {
		t.Fatalf("NewRequest error: %v", err)
	}

	if got, want := req.URL.String(), outURL; got != want {
		t.Errorf("NewRequest(%q) URL = %q, want %q", inURL, got, want)
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("ReadAll body error: %v", err)
	}
	if got := string(body); got != outBody {
		t.Errorf("NewRequest(%q) Body = %q, want %q", inBody, got, outBody)
	}

	testHeader(t, req, "Authorization", c.token)
	testHeader(t, req, "User-Agent", c.UserAgent)
}

func TestClient_Do(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	type foo struct {
		Hello string
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testHeader(t, r, "Authorization", "test-token")
		_, _ = fmt.Fprint(w, `{"Hello":"世界"}`)
	})

	req, err := c.NewRequest(http.MethodGet, "/", nil)
	if err != nil {
		t.Fatalf("NewRequest error: %v", err)
	}
	body := new(foo)
	if _, err := c.Do(context.Background(), req, body); err != nil {
		t.Fatalf("Do returned error: %v", err)
	}

	want := &foo{Hello: "世界"}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("Response body = %+v, want %+v", body, want)
	}
}

type failingWriter struct {
	err error
}

func (w failingWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func TestClient_Do_ioWriter(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	mux.HandleFunc("/raw", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, "<xml>ok</xml>")
	})

	req, _ := c.NewRequest(http.MethodGet, "/raw", nil)
	var buf bytes.Buffer
	if _, err := c.Do(context.Background(), req, &buf); err != nil {
		t.Fatalf("Do(io.Writer) returned error: %v", err)
	}
	if got, want := buf.String(), "<xml>ok</xml>"; got != want {
		t.Errorf("Do(io.Writer) got %q, want %q", got, want)
	}

	writeErr := errors.New("disk full")
	req2, _ := c.NewRequest(http.MethodGet, "/raw", nil)
	if _, err := c.Do(context.Background(), req2, failingWriter{err: writeErr}); !errors.Is(err, writeErr) {
		t.Errorf("Do(failingWriter) error = %v, want %v", err, writeErr)
	}
}

func TestClient_Do_httpErrors(t *testing.T) {
	t.Parallel()

	statuses := []struct {
		code    int
		body    string
		wantMsg string
	}{
		{http.StatusBadRequest, `{"message":"bad request"}`, "bad request"},
		{http.StatusUnauthorized, "401 Forbidden: Authorization key is not correct.", "401 Forbidden: Authorization key is not correct."},
		{http.StatusNotFound, `{"message":"Resource not found."}`, "Resource not found."},
		{http.StatusTooManyRequests, "rate limit exceeded", "rate limit exceeded"},
		{http.StatusInternalServerError, `{"message":"Under maintenance"}`, "Under maintenance"},
		{http.StatusBadGateway, "<html><body>502 Bad Gateway</body></html>", "Bad Gateway"},
		{http.StatusServiceUnavailable, "", "Service Unavailable"},
	}

	for _, tc := range statuses {
		tc := tc
		t.Run(fmt.Sprintf("HTTP_%d", tc.code), func(t *testing.T) {
			t.Parallel()
			c, mux := newTestServer(t)

			mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.code)
				_, _ = fmt.Fprint(w, tc.body)
			})

			req, _ := c.NewRequest(http.MethodGet, "/", nil)
			resp, err := c.Do(context.Background(), req, nil)
			if err == nil {
				t.Fatalf("expected error for HTTP %d", tc.code)
			}
			if resp == nil || resp.StatusCode != tc.code {
				t.Fatalf("resp.StatusCode = %v, want %d", resp, tc.code)
			}

			var errResp *ErrorResponse
			if !errors.As(err, &errResp) {
				t.Fatalf("expected *ErrorResponse, got %T", err)
			}

			if errResp.Message != tc.wantMsg {
				t.Errorf("ErrorResponse.Message = %q, want %q", errResp.Message, tc.wantMsg)
			}
			if string(errResp.RawBody) != tc.body {
				t.Errorf("ErrorResponse.RawBody = %q, want %q", errResp.RawBody, tc.body)
			}
			if !strings.Contains(errResp.Error(), fmt.Sprintf("%d", tc.code)) {
				t.Errorf("ErrorResponse.Error() = %q, expected status code %d", errResp.Error(), tc.code)
			}
		})
	}
}

func TestClient_Do_noContentDecodeError(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	var body json.RawMessage
	req, _ := c.NewRequest(http.MethodGet, "/", nil)
	resp, err := c.Do(context.Background(), req, &body)
	if err == nil {
		t.Fatal("expected empty body decode error")
	}
	if resp == nil || resp.StatusCode != http.StatusNoContent {
		t.Errorf("expected HTTP 204 response to be returned alongside decode error")
	}
	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Errorf("expected wrapped *json.SyntaxError, got %v", err)
	}
}

func TestClient_Do_contextWithCancel(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	var body json.RawMessage
	req, err := c.NewRequest(http.MethodGet, "/", nil)
	if err != nil {
		t.Fatalf("NewRequest error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = c.Do(ctx, req, &body)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Do with canceled context error = %v, want %v", err, context.Canceled)
	}
}

func TestClient_Datastore(t *testing.T) {
	t.Parallel()
	c, mux := newTestServer(t)

	mux.HandleFunc("/api/v1/rest/datastore/A-B0063-001", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testQueryValues(t, r, map[string]string{
			"CountyName": "臺北市,宜蘭縣",
			"limit":      "2",
		})
		_, _ = fmt.Fprint(w, `{"success":"true"}`)
	})

	type customOpts struct {
		CountyName []string `url:"CountyName,comma,omitempty"`
		Limit      int      `url:"limit,omitempty"`
	}
	var out map[string]any
	resp, err := c.Datastore(context.Background(), "A-B0063-001", &customOpts{
		CountyName: []string{"臺北市", "宜蘭縣"},
		Limit:      2,
	}, &out)
	if err != nil {
		t.Fatalf("Datastore returned error: %v", err)
	}
	if resp.StatusCode != http.StatusOK || out["success"] != "true" {
		t.Errorf("unexpected response: status=%d out=%v", resp.StatusCode, out)
	}

	// url.Values support
	vals := url.Values{}
	vals.Set("CountyName", "臺北市,宜蘭縣")
	vals.Set("limit", "2")
	if _, err := c.Datastore(context.Background(), "A-B0063-001", vals, &out); err != nil {
		t.Fatalf("Datastore(url.Values) returned error: %v", err)
	}

	// invalid opts returns error
	if _, err := c.Datastore(context.Background(), "A-B0063-001", 12345, &out); err == nil {
		t.Error("expected error for non-struct opts")
	}
}

func Test_checkResponse(t *testing.T) {
	t.Parallel()

	res := &http.Response{
		Request:    &http.Request{Method: http.MethodGet, URL: &url.URL{Path: "/test"}},
		StatusCode: http.StatusNotFound,
		Body:       io.NopCloser(strings.NewReader("data not found")),
	}
	err := checkResponse(res)
	if err == nil {
		t.Fatal("expected error response")
	}

	var errResp *ErrorResponse
	if !errors.As(err, &errResp) {
		t.Fatalf("expected *ErrorResponse, got %T", err)
	}
	if errResp.Message != "data not found" {
		t.Errorf("Message = %q, want %q", errResp.Message, "data not found")
	}
	if got, want := errResp.Error(), "GET /test: 404 data not found"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestErrorResponse_Error_truncates(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("天氣", maxErrorMessageRunes) // 2*n runes, multi-byte
	e := &ErrorResponse{
		Response: &http.Response{
			Request:    &http.Request{Method: http.MethodGet, URL: &url.URL{Path: "/test"}},
			StatusCode: http.StatusBadGateway,
		},
		Message: long,
	}

	got := e.Error()
	if !utf8.ValidString(got) {
		t.Fatalf("Error() is not valid UTF-8: %q", got)
	}
	wantPrefix := "GET /test: 502 " + string([]rune(long)[:maxErrorMessageRunes]) + "…"
	if !strings.HasPrefix(got, wantPrefix) {
		t.Errorf("Error() = %q, want prefix %q", got, wantPrefix)
	}
	if want := fmt.Sprintf("(truncated, %d bytes)", len(long)); !strings.HasSuffix(got, want) {
		t.Errorf("Error() = %q, want suffix %q", got, want)
	}
	if e.Message != long {
		t.Error("Message was modified")
	}
}

func TestErrorResponse_Error_shortMessageUnchanged(t *testing.T) {
	t.Parallel()

	msg := strings.Repeat("a", maxErrorMessageRunes)
	e := &ErrorResponse{Response: &http.Response{StatusCode: http.StatusNotFound}, Message: msg}
	if got, want := e.Error(), "404 "+msg; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestErrorResponse_Error_redactsAuthorization(t *testing.T) {
	t.Parallel()

	u, _ := url.Parse("https://opendata.cwa.gov.tw/api/v1/rest/datastore/F-C0032-001?Authorization=secret-key&format=JSON")
	e := &ErrorResponse{
		Response: &http.Response{
			Request:    &http.Request{Method: http.MethodGet, URL: u},
			StatusCode: http.StatusUnauthorized,
		},
		Message: "unauthorized",
	}

	got := e.Error()
	if strings.Contains(got, "secret-key") {
		t.Errorf("Error() leaks key: %q", got)
	}
	if !strings.Contains(got, "Authorization=REDACTED") || !strings.Contains(got, "format=JSON") {
		t.Errorf("Error() = %q, want redacted Authorization and other params kept", got)
	}
	if u.Query().Get("Authorization") != "secret-key" {
		t.Error("request URL was modified")
	}
}

func Test_checkResponse_limitsBody(t *testing.T) {
	t.Parallel()

	res := &http.Response{
		StatusCode: http.StatusBadGateway,
		Body:       io.NopCloser(strings.NewReader(strings.Repeat("x", maxErrorBodyBytes+100))),
	}
	var errResp *ErrorResponse
	if !errors.As(checkResponse(res), &errResp) {
		t.Fatal("expected *ErrorResponse")
	}
	if len(errResp.RawBody) != maxErrorBodyBytes {
		t.Errorf("len(RawBody) = %d, want %d", len(errResp.RawBody), maxErrorBodyBytes)
	}
}

func Test_redactURL(t *testing.T) {
	t.Parallel()

	tests := []struct{ in, want string }{
		{"/x", "/x"},
		{"/x?format=JSON", "/x?format=JSON"},
		{"/x?format=JSON&Authorization=CWA-KEY", "/x?format=JSON&Authorization=REDACTED"},
		{"/x?authorization=CWA-KEY", "/x?Authorization=REDACTED"},
		{"/x?Authorization=CWA-KEY;x", "/x?Authorization=REDACTED"},
		{"/x?Authorization=CWA-KEY%zz&a=1", "/x?Authorization=REDACTED&a=1"},
		{"/x?Authoriz%61tion=CWA-KEY", "/x?Authorization=REDACTED"},
		{"/x?Authorization", "/x?Authorization=REDACTED"},
	}
	for _, tc := range tests {
		u, err := url.Parse(tc.in)
		if err != nil {
			t.Fatalf("url.Parse(%q): %v", tc.in, err)
		}
		if got := redactURL(u); got != tc.want {
			t.Errorf("redactURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if got := redactURL(nil); got != "" {
		t.Errorf("redactURL(nil) = %q, want empty", got)
	}
}

func TestClient_Do_transportErrorRedactsKey(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close() // connections now fail

	c := NewClient("", nil)
	c.BaseURL, _ = url.Parse(srv.URL + "/")
	_, err := c.Get(context.Background(), "/x?Authorization=CWA-SECRET", nil)
	if err == nil {
		t.Fatal("expected transport error")
	}
	if strings.Contains(err.Error(), "CWA-SECRET") {
		t.Errorf("error leaks key: %v", err)
	}
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		t.Errorf("expected *url.Error, got %T", err)
	}
}

func Test_errorMessage(t *testing.T) {
	t.Parallel()

	tests := []struct{ body, want string }{
		{`{"message":"Resource not found."}`, "Resource not found."},
		{`{"error":"invalid parameter"}`, "invalid parameter"},
		{`{"message":"m","error":"e"}`, "m"},
		{`{"success":"false"}`, `{"success":"false"}`},
		{"  plain text\n", "plain text"},
		{"<!DOCTYPE html><html></html>", ""},
		{"\ufeff<html></html>", ""},
		{`{"message":"  ","error":"e"}`, "e"},
		{`{"message":"  "}`, `{"message":"  "}`},
		{"", ""},
	}
	for _, tc := range tests {
		if got := errorMessage([]byte(tc.body)); got != tc.want {
			t.Errorf("errorMessage(%q) = %q, want %q", tc.body, got, tc.want)
		}
	}
}
