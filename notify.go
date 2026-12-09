package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	apprise "github.com/unraid/apprise-go"
)

func notify(ctx context.Context, cfg *config, urls []string, body string) {
	for _, raw := range urls {
		target := strings.TrimSpace(raw)
		if target == "" {
			continue
		}
		if cfg.ntfyMarkdown && isNtfyURL(target) {
			target = ensureNtfyMarkdownFormat(target)
		}
		if err := apprise.Send([]string{target}, body, apprise.WithInputFormat("markdown")); err != nil {
			logError("通知发送失败", "target", target, "error", err)
		}
	}
}

func isNtfyURL(raw string) bool {
	return strings.HasPrefix(strings.ToLower(raw), "ntfy:")
}

// ensureNtfyMarkdownFormat makes apprise-go send the message to ntfy with the
// markdown format so ntfy actually renders it.
//
// apprise-go's ntfy handler only honours the ?format= query parameter to decide
// the message format: it sets ntfy's "X-Markdown: yes" header from it
// (internal/notify/ntfy.go). The commonly used ?markdown=yes is silently
// ignored, so the message arrives as plain text. Worse, with no format set the
// ntfy default output format is "text", which makes apprise convert the body
// markdown -> HTML -> text, stripping headings and mangling blank lines.
func ensureNtfyMarkdownFormat(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	q := parsed.Query()
	if q.Get("format") == "" {
		q.Set("format", "markdown")
		parsed.RawQuery = q.Encode()
	}
	return parsed.String()
}

// feixi 统一心跳出口（C10），避免每条失败路径各写一遍且丢失原因。
// 飞檄的 ping URL 与 healthchecks 形态兼容：<ping URL> 即成功，
// 追加 /start、/fail 分别上报开始与失败，POST 正文会留在 ping 记录里。
type feixi struct {
	base string
}

func newFeixi(cfg *config) *feixi {
	return &feixi{base: strings.TrimRight(cfg.feixiURL, "/")}
}

func (f *feixi) enabled() bool { return f != nil && f.base != "" }

func (f *feixi) ping(suffix, body string) {
	if !f.enabled() {
		return
	}
	endpoint := f.base + suffix
	if err := feixiPing(endpoint, body); err != nil {
		logError("飞檄心跳上报失败", "url", endpoint, "error", err)
	}
}

func (f *feixi) start() { f.ping("/start", "") }

// fail 上报失败，并把原因作为 body 提交，便于在飞檄的检查项详情里直接看到现场。
func (f *feixi) fail(reason string) { f.ping("/fail", reason) }

func (f *feixi) ok(msg string) { f.ping("", msg) }

// feixiPing 发送一次飞檄 ping；4xx/5xx 也算失败，避免填错 URL 却毫无察觉。
func feixiPing(url, data string) error {
	client := &http.Client{Timeout: 10 * time.Second}
	var req *http.Request
	var err error
	if data != "" {
		req, err = http.NewRequest(http.MethodPost, url, strings.NewReader(data))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "text/plain; charset=utf-8")
	} else {
		req, err = http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return err
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("飞檄返回 HTTP %d", resp.StatusCode)
	}
	return nil
}
