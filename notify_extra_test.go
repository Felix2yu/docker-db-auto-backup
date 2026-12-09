package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNotifyEmpty(t *testing.T) {
	cfg := &config{ntfyMarkdown: true}
	notify(context.Background(), cfg, nil, "body")
	notify(context.Background(), cfg, []string{"  ", ""}, "body")
}

func TestNotifyFailure(t *testing.T) {
	cfg := &config{ntfyMarkdown: true}
	// 使用不可达地址触发发送失败分支
	notify(context.Background(), cfg, []string{"http://127.0.0.1:1/does-not-exist"}, "body")
}

func TestFeixiPingGet(t *testing.T) {
	var gotMethod string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	if err := feixiPing(srv.URL, ""); err != nil {
		t.Fatalf("ping 失败: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("无数据时应为 GET, got %s", gotMethod)
	}
}

func TestFeixiPingPost(t *testing.T) {
	var gotMethod, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		b := make([]byte, 256)
		n, _ := r.Body.Read(b)
		gotBody = string(b[:n])
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	if err := feixiPing(srv.URL, "hello world"); err != nil {
		t.Fatalf("ping 失败: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("有数据时应为 POST, got %s", gotMethod)
	}
	if gotBody != "hello world" {
		t.Errorf("body = %q, want hello world", gotBody)
	}
}

func TestFeixiPingFailure(t *testing.T) {
	// 指向不可达地址，覆盖错误处理分支
	if err := feixiPing("http://127.0.0.1:1/ping", "data"); err == nil {
		t.Error("不可达地址应返回错误")
	}
}

func TestFeixiPingHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	if err := feixiPing(srv.URL, "data"); err == nil {
		t.Error("4xx/5xx 应视为上报失败，避免填错 ping URL 却毫无察觉")
	}
}

func TestFeixiPingInvalidURL(t *testing.T) {
	if err := feixiPing("://bad url", "data"); err == nil {
		t.Error("非法 URL 应返回错误，而不是空指针")
	}
}
