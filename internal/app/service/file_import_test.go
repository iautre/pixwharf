package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iautre/pixwharf/internal/pkg/dto"
)

func TestImportFileName(t *testing.T) {
	cases := []struct {
		prefer, disposition, urlPath, mime, want string
	}{
		{"chosen.png", "attachment; filename=\"remote.jpg\"", "/a/b.png", "image/png", "chosen.png"},
		{"", "attachment; filename=\"remote.jpg\"", "/a/b.png", "image/png", "remote.jpg"},
		{"", "", "/a/b%20c.png", "image/png", "b c.png"},
	}
	for _, tc := range cases {
		got := importFileName(tc.prefer, tc.disposition, tc.urlPath, tc.mime)
		if got != tc.want {
			t.Errorf("importFileName(%q, %q, %q) = %q, want %q", tc.prefer, tc.disposition, tc.urlPath, got, tc.want)
		}
	}
	// 无文件名时按 MIME 生成带扩展的兜底名。
	got := importFileName("", "", "/", "image/png")
	if !strings.HasPrefix(got, "url-") || !strings.HasSuffix(got, ".png") {
		t.Errorf("fallback name = %q, want url-*.png", got)
	}
}

func TestImportFromURLValidation(t *testing.T) {
	var svc FileService
	ctx := context.Background()

	if _, err := svc.ImportFromURL(ctx, &dto.ImportURLParams{URL: ""}); err == nil {
		t.Error("空 URL 应报错")
	}
	if _, err := svc.ImportFromURL(ctx, &dto.ImportURLParams{URL: "file:///etc/passwd"}); err == nil {
		t.Error("非 http(s) 协议应报错")
	}
	// 服务器返回非 2xx 时应明确失败。
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "nope", http.StatusForbidden)
	}))
	defer srv.Close()
	if _, err := svc.ImportFromURL(ctx, &dto.ImportURLParams{URL: srv.URL + "/x.png"}); err == nil {
		t.Error("HTTP 403 应报错")
	}
}
