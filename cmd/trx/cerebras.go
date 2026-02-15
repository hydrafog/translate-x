package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type cerebrasRequest struct {
	Model           string        `json:"model"`
	Messages        []chatMessage `json:"messages"`
	Stream          bool          `json:"stream"`
	MaxTokens       int           `json:"max_tokens,omitempty"`
	Temperature     float64       `json:"temperature,omitempty"`
	TopP            float64       `json:"top_p,omitempty"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func callCerebras(endpoint, apiKey, model string, temperature float64, maxTokens int, prompt string, timeout time.Duration) (string, error) {
	payload := cerebrasRequest{
		Model: model,
		Messages: []chatMessage{
			{Role: "system", Content: ""},
			{Role: "user", Content: prompt},
		},
		Stream:          false,
		MaxTokens:       maxTokens,
		Temperature:     temperature,
		TopP:            1,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	transportTimeout := timeout
	if transportTimeout > 6*time.Second {
		transportTimeout = 6 * time.Second
	}

	if _, lookErr := exec.LookPath("curl"); lookErr == nil {
		requestStart := time.Now()
		debugf("api attempt=1 client=curl-ipv4 timeout=%s", timeout)
		respBody, statusCode, err := doCurlChatRequest(endpoint, apiKey, body, timeout)
		if err == nil {
			debugf("api response received in %s status=%d", time.Since(requestStart).Round(time.Millisecond), statusCode)
			return parseChatResponse(respBody, statusCode)
		}
		debugf("api attempt=1 failed after %s: %v", time.Since(requestStart).Round(time.Millisecond), err)
	}

	requestStart := time.Now()
	debugf("api attempt=2 client=default timeout=%s", timeout)
	respBody, statusCode, err := doHTTPChatRequest(endpoint, apiKey, body, timeout, false, transportTimeout)
	if err == nil {
		debugf("api response received in %s status=%d", time.Since(requestStart).Round(time.Millisecond), statusCode)
		return parseChatResponse(respBody, statusCode)
	}
	debugf("api attempt=2 failed after %s: %v", time.Since(requestStart).Round(time.Millisecond), err)

	requestStart = time.Now()
	debugf("api attempt=3 client=ipv4-forced timeout=%s", timeout)
	respBody, statusCode, err = doHTTPChatRequest(endpoint, apiKey, body, timeout, true, transportTimeout)
	if err == nil {
		debugf("api response received in %s status=%d", time.Since(requestStart).Round(time.Millisecond), statusCode)
		return parseChatResponse(respBody, statusCode)
	}
	debugf("api attempt=3 failed after %s: %v", time.Since(requestStart).Round(time.Millisecond), err)

	return "", err
}

func doHTTPChatRequest(endpoint, apiKey string, body []byte, timeout time.Duration, forceIPv4 bool, transportTimeout time.Duration) ([]byte, int, error) {
	buildRequest := func() (*http.Request, error) {
		req, reqErr := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
		if reqErr != nil {
			return nil, reqErr
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+apiKey)
		return req, nil
	}

	req, err := buildRequest()
	if err != nil {
		return nil, 0, err
	}

	client := &http.Client{
		Timeout:   timeout,
		Transport: buildTransport(forceIPv4, transportTimeout),
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}
	return respBody, resp.StatusCode, nil
}

func doCurlChatRequest(endpoint, apiKey string, body []byte, timeout time.Duration) ([]byte, int, error) {
	maxTimeSeconds := int(timeout.Seconds())
	if maxTimeSeconds < 3 {
		maxTimeSeconds = 3
	}
	connectTimeout := 4
	if maxTimeSeconds < connectTimeout {
		connectTimeout = maxTimeSeconds
	}

	args := []string{
		"--silent",
		"--show-error",
		"--ipv4",
		"--connect-timeout", strconv.Itoa(connectTimeout),
		"--max-time", strconv.Itoa(maxTimeSeconds),
		"--output", "-",
		"--write-out", "\n%{http_code}",
		"-H", "Content-Type: application/json",
		"-H", "Authorization: Bearer " + apiKey,
		"-d", string(body),
		endpoint,
	}

	cmd := exec.Command("curl", args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, 0, fmt.Errorf("curl failed: %v (%s)", err, strings.TrimSpace(stderr.String()))
	}

	out := stdout.String()
	idx := strings.LastIndex(out, "\n")
	if idx < 0 {
		return nil, 0, errors.New("unexpected curl output")
	}
	statusText := strings.TrimSpace(out[idx+1:])
	statusCode, err := strconv.Atoi(statusText)
	if err != nil {
		return nil, 0, fmt.Errorf("invalid curl status code %q", statusText)
	}
	return []byte(out[:idx]), statusCode, nil
}

func buildTransport(forceIPv4 bool, timeout time.Duration) *http.Transport {
	dialer := &net.Dialer{
		Timeout:   timeout,
		KeepAlive: 30 * time.Second,
	}

	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		TLSHandshakeTimeout:   timeout,
		ResponseHeaderTimeout: timeout,
		ExpectContinueTimeout: 1 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	if forceIPv4 {
		transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, splitErr := net.SplitHostPort(addr)
			if splitErr != nil {
				return nil, splitErr
			}

			ips, lookupErr := net.DefaultResolver.LookupIP(ctx, "ip4", host)
			if lookupErr != nil || len(ips) == 0 {
				return dialer.DialContext(ctx, "tcp4", addr)
			}

			var lastErr error
			for _, ip := range ips {
				target := net.JoinHostPort(ip.String(), port)
				conn, dialErr := dialer.DialContext(ctx, "tcp4", target)
				if dialErr == nil {
					return conn, nil
				}
				lastErr = dialErr
			}
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, errors.New("no reachable IPv4 address")
		}
	}

	return transport
}

func parseChatResponse(respBody []byte, statusCode int) (string, error) {
	if statusCode < 200 || statusCode >= 300 {
		return "", fmt.Errorf("chat api status %d: %s", statusCode, strings.TrimSpace(string(respBody)))
	}

	text, err := extractModelText(respBody)
	if err != nil {
		return "", fmt.Errorf("could not parse chat response: %w", err)
	}
	
	for {
		start := strings.Index(text, "<think>")
		if start == -1 {
			break
		}
		end := strings.Index(text, "</think>")
		if end == -1 {
			
			text = text[:start]
			break
		}
		
		text = text[:start] + text[end+8:]
	}
	
	return strings.TrimSpace(text), nil
}

func extractModelText(body []byte) (string, error) {
	var root map[string]any
	if err := json.Unmarshal(body, &root); err != nil {
		return "", err
	}

	if txt := extractFromOutputs(root); txt != "" {
		return txt, nil
	}
	if txt := extractFromChoices(root); txt != "" {
		return txt, nil
	}
	return "", errors.New("no text content found in response")
}

func extractFromOutputs(root map[string]any) string {
	outs, ok := root["outputs"].([]any)
	if !ok || len(outs) == 0 {
		return ""
	}
	for _, item := range outs {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if txt := extractContentField(m["content"]); txt != "" {
			return txt
		}
		if txt := extractContentField(m["text"]); txt != "" {
			return txt
		}
	}
	return ""
}

func extractFromChoices(root map[string]any) string {
	choices, ok := root["choices"].([]any)
	if !ok || len(choices) == 0 {
		return ""
	}
	for _, item := range choices {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if msg, ok := m["message"].(map[string]any); ok {
			if txt := extractContentField(msg["content"]); txt != "" {
				return txt
			}
		}
	}
	return ""
}

func extractContentField(v any) string {
	switch val := v.(type) {
	case string:
		return strings.TrimSpace(val)
	case []any:
		parts := make([]string, 0, len(val))
		for _, part := range val {
			switch p := part.(type) {
			case string:
				if strings.TrimSpace(p) != "" {
					parts = append(parts, strings.TrimSpace(p))
				}
			case map[string]any:
				if txt, ok := p["text"].(string); ok && strings.TrimSpace(txt) != "" {
					parts = append(parts, strings.TrimSpace(txt))
				}
				if txt, ok := p["content"].(string); ok && strings.TrimSpace(txt) != "" {
					parts = append(parts, strings.TrimSpace(txt))
				}
			}
		}
		return strings.TrimSpace(strings.Join(parts, "\n"))
	case map[string]any:
		if txt, ok := val["text"].(string); ok {
			return strings.TrimSpace(txt)
		}
		if txt, ok := val["content"].(string); ok {
			return strings.TrimSpace(txt)
		}
	}
	return ""
}
