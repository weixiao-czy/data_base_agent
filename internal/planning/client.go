// Package planning turns a research interest into clarification questions and a search plan.
package planning

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client is safe for concurrent probes if its settings stay unchanged.
type Client struct {
	APIKey, BaseURL, Model string
	Timeout                time.Duration
	Progress               func(string)
}

type Entry struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Direct connections also reach campus gateways when a system proxy is set.
var gateway = func() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return &http.Client{
		Transport:     transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}()

func (c *Client) endpoint() (string, error) {
	base := strings.TrimSpace(c.BaseURL)
	if base == "" {
		base = "https://api.openai.com/v1"
	}
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("请检查模型服务的 Base URL")
	}
	local := strings.EqualFold(u.Hostname(), "localhost") || net.ParseIP(u.Hostname()).IsLoopback()
	if u.Scheme != "https" && !(u.Scheme == "http" && local) {
		return "", errors.New("非本机模型服务需要 HTTPS 地址")
	}
	return u.JoinPath("chat/completions").String(), nil
}

func (c *Client) Chat(ctx context.Context, system, prompt string) (string, error) {
	return c.chat(ctx, system, prompt, 0.7)
}

// JSON asks compatible gateways for a single parseable object.
func (c *Client) JSON(ctx context.Context, system, prompt string) (string, error) {
	return c.request(ctx, system, prompt, 0.15, true)
}

func (c *Client) chat(ctx context.Context, system, prompt string, temperature float64) (string, error) {
	return c.request(ctx, system, prompt, temperature, false)
}

func (c *Client) request(ctx context.Context, system, prompt string, temperature float64, structured bool) (string, error) {
	key := strings.TrimSpace(c.APIKey)
	if key == "" {
		return "", errors.New("未配置模型 API Key")
	}
	for _, hint := range []string{"your-api-key", "your_api_key", "your-key", "yourkey", "sk-xxx", "api-key-here", "replace-me", "changeme"} {
		if strings.Contains(strings.ToLower(key), hint) {
			return "", errors.New("请替换示例中的模型 API Key")
		}
	}
	endpoint, err := c.endpoint()
	if err != nil {
		return "", err
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 180 * time.Second
	}
	parent := ctx
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	model := strings.TrimSpace(c.Model)
	if model == "" {
		model = "gpt-3.5-turbo"
	}
	payload := map[string]any{
		"model": model, "temperature": temperature,
		"messages": []Entry{{"system", system}, {"user", prompt}},
	}
	if structured {
		payload["response_format"] = map[string]string{"type": "json_object"}
	}
	answer, err := complete(ctx, endpoint, key, payload)
	for range 2 {

		if errors.Is(err, errSampling) && payload["temperature"] != nil {
			delete(payload, "temperature")
		} else if errors.Is(err, errFormat) && payload["response_format"] != nil {
			delete(payload, "response_format")
		} else {
			break
		}
		answer, err = complete(ctx, endpoint, key, payload)
	}
	if errors.Is(err, errGateway) && ctx.Err() == nil {
		if c.Progress != nil {
			c.Progress("模型网关暂不可用，即将重试一次")
		}
		select {
		case <-ctx.Done():
			err = ctx.Err()
		case <-time.After(time.Second):
			answer, err = complete(ctx, endpoint, key, payload)
		}
	}
	if errors.Is(err, context.DeadlineExceeded) && parent.Err() == nil {
		return "", fmt.Errorf("模型响应超过 %v，请缩短问题或调高模型超时后重试", timeout)
	}
	return answer, err
}

var errSampling = errors.New("模型不支持采样参数")
var errFormat = errors.New("模型不支持 JSON 模式")
var errGateway = errors.New("模型网关暂不可用，请稍后重试")

func complete(ctx context.Context, endpoint, key string, payload map[string]any) (string, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", errors.New("模型服务地址无效")
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, err := gateway.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", errors.New("无法连接模型服务，请检查网络和 Base URL")
	}
	defer res.Body.Close()
	// Never include upstream response bodies or request URLs in warnings.
	if res.StatusCode != http.StatusOK {
		switch res.StatusCode {
		case 400, 422:
			data, _ := io.ReadAll(io.LimitReader(res.Body, 8192))
			msg := strings.ToLower(string(data))
			if strings.Contains(msg, "response_format") || strings.Contains(msg, "json_object") {
				return "", errFormat
			}
			if strings.Contains(msg, "temperature") || strings.Contains(msg, "sampling") {
				return "", errSampling
			}
		case 401, 403:
			return "", errors.New("模型鉴权失败，请检查 API Key 和 Base URL")
		case 404:
			return "", errors.New("未找到模型，请检查模型名和 Base URL")
		case 429:
			return "", errors.New("模型服务限流或额度不足")
		case 502, 503, 504:
			return "", errGateway
		}
		return "", fmt.Errorf("模型请求失败（HTTP %d）", res.StatusCode)
	}
	var result struct {
		Choices []struct {
			Message Entry `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&result); err != nil || len(result.Choices) == 0 || strings.TrimSpace(result.Choices[0].Message.Content) == "" {
		return "", errors.New("模型未返回有效文本")
	}
	return strings.TrimSpace(result.Choices[0].Message.Content), nil
}
