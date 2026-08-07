//go:build integration

package apitest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

func NewClient(t *testing.T) *Client {
	t.Helper()

	baseURL := strings.TrimRight(os.Getenv("API_BASE_URL"), "/")
	if baseURL == "" {
		baseURL = "http://127.0.0.1:59000"
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar.New(): %v", err)
	}

	return &Client{
		BaseURL: baseURL,
		HTTP: &http.Client{
			Jar: jar,
		},
	}
}

func (c *Client) Login(t *testing.T) {
	t.Helper()

	user := os.Getenv("API_USER")
	pwd := os.Getenv("API_PWD")

	if user == "" || pwd == "" {
		t.Skip("API_USER and API_PWD are required for authenticated API tests")
	}

	resp := c.DoJSON(t, http.MethodPost, "/api/users/login", map[string]any{
		"name": user,
		"pwd":  pwd,
	}, http.StatusOK)

	authRaw, ok := resp["auth"].(map[string]any)
	if !ok {
		return
	}

	token, _ := authRaw["token"].(string)
	c.Token = token
}

func (c *Client) Status(
	t *testing.T,
	method string,
	path string,
	body any,
) (int, string) {
	t.Helper()

	var reqBody io.Reader

	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("json.Marshal(): %v", err)
		}

		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, reqBody)
	if err != nil {
		t.Fatalf("http.NewRequest(): %v", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	res, err := c.HTTP.Do(req)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, path, err)
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("io.ReadAll(): %v", err)
	}

	return res.StatusCode, string(resBody)
}

func (c *Client) DoJSON(
	t *testing.T,
	method string,
	path string,
	body any,
	wantStatus int,
) map[string]any {
	t.Helper()

	var reqBody io.Reader

	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("json.Marshal(): %v", err)
		}

		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, reqBody)
	if err != nil {
		t.Fatalf("http.NewRequest(): %v", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	res, err := c.HTTP.Do(req)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, path, err)
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("io.ReadAll(): %v", err)
	}

	if res.StatusCode != wantStatus {
		t.Fatalf(
			"%s %s: expected HTTP %d, got %d\nbody: %s",
			method,
			path,
			wantStatus,
			res.StatusCode,
			string(resBody),
		)
	}

	if len(bytes.TrimSpace(resBody)) == 0 {
		return map[string]any{}
	}

	var out map[string]any
	if err := json.Unmarshal(resBody, &out); err != nil {
		t.Fatalf("%s %s: invalid JSON response: %v\nbody: %s", method, path, err, string(resBody))
	}

	return out
}

func (c *Client) DoMultipartFile(
	t *testing.T,
	method string,
	path string,
	fileField string,
	filePath string,
	fields map[string]string,
	wantStatus int,
) map[string]any {
	t.Helper()

	var reqBody bytes.Buffer
	writer := multipart.NewWriter(&reqBody)

	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatalf("multipart WriteField(%q): %v", key, err)
		}
	}

	file, err := os.Open(filePath)
	if err != nil {
		t.Fatalf("os.Open(%q): %v", filePath, err)
	}
	defer file.Close()

	part, err := writer.CreateFormFile(fileField, filepath.Base(filePath))
	if err != nil {
		t.Fatalf("CreateFormFile(%q): %v", fileField, err)
	}
	if _, err := io.Copy(part, file); err != nil {
		t.Fatalf("copy multipart file %q: %v", filePath, err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("multipart Close(): %v", err)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, &reqBody)
	if err != nil {
		t.Fatalf("http.NewRequest(): %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	res, err := c.HTTP.Do(req)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, path, err)
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("io.ReadAll(): %v", err)
	}

	if res.StatusCode != wantStatus {
		t.Fatalf(
			"%s %s: expected HTTP %d, got %d\nbody: %s",
			method,
			path,
			wantStatus,
			res.StatusCode,
			string(resBody),
		)
	}

	if len(bytes.TrimSpace(resBody)) == 0 {
		return map[string]any{}
	}

	var out map[string]any
	if err := json.Unmarshal(resBody, &out); err != nil {
		t.Fatalf("%s %s: invalid JSON response: %v\nbody: %s", method, path, err, string(resBody))
	}

	return out
}

func (c *Client) DeleteIgnore(t *testing.T, path string) {
	t.Helper()

	req, err := http.NewRequest(http.MethodDelete, c.BaseURL+path, nil)
	if err != nil {
		t.Fatalf("http.NewRequest(): %v", err)
	}

	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	res, err := c.HTTP.Do(req)
	if err != nil {
		t.Fatalf("cleanup DELETE %s failed: %v", path, err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusNotFound {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("cleanup DELETE %s: unexpected HTTP %d: %s", path, res.StatusCode, string(body))
	}
}

func TestID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, os.Getpid())
}

func IntFromJSON(t *testing.T, data map[string]any, key string) int {
	t.Helper()

	value, ok := data[key]
	if !ok {
		t.Fatalf("expected key %q in JSON object", key)
	}

	switch typed := value.(type) {
	case float64:
		return int(typed)
	case int:
		return typed
	default:
		t.Fatalf("expected %q to be a number, got %T", key, value)
	}

	return 0
}

func StringFromJSON(t *testing.T, data map[string]any, key string) string {
	t.Helper()

	value, ok := data[key]
	if !ok {
		t.Fatalf("expected key %q in JSON object", key)
	}

	str, ok := value.(string)
	if !ok {
		t.Fatalf("expected %q to be a string, got %T", key, value)
	}

	return str
}

func IDKey(t *testing.T, body map[string]any) string {
	t.Helper()

	return fmt.Sprintf("%d", IntFromJSON(t, body, "id"))
}

func (c *Client) DoJSONArray(
	t *testing.T,
	method string,
	path string,
	body any,
	wantStatus int,
) []any {
	t.Helper()

	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("json.Marshal(): %v", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, reqBody)
	if err != nil {
		t.Fatalf("http.NewRequest(): %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	res, err := c.HTTP.Do(req)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, path, err)
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("io.ReadAll(): %v", err)
	}
	if res.StatusCode != wantStatus {
		t.Fatalf(
			"%s %s: expected HTTP %d, got %d\nbody: %s",
			method,
			path,
			wantStatus,
			res.StatusCode,
			string(resBody),
		)
	}

	if len(bytes.TrimSpace(resBody)) == 0 {
		return []any{}
	}
	var out []any
	if err := json.Unmarshal(resBody, &out); err != nil {
		t.Fatalf("%s %s: invalid JSON array response: %v\nbody: %s", method, path, err, string(resBody))
	}
	return out
}
