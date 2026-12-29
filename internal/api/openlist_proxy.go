package api

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
)

// 本分支（litepan-openlist）把 LitePan 放在根路径，并常驻反向代理
// /OpenList 到容器内 OpenList sidecar，避免来回切换 SETUP 模式。
// /LitePan 仅做跳转：LitePan 前端仍使用绝对 /api 路径，占根路径最稳。
const openListBasePath = "/OpenList"

func openListProxyHandler() http.Handler {
	target := "http://127.0.0.1:5244"
	if value, ok := os.LookupEnv("LITEPAN_OPENLIST_PROXY_TARGET"); ok {
		target = strings.TrimSpace(value)
	}
	if target == "" {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "OpenList sidecar 未启用（OPENLIST_ENABLED=false）", http.StatusServiceUnavailable)
		})
	}
	targetURL, err := url.Parse(target)
	if err != nil || targetURL.Scheme == "" || targetURL.Host == "" {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "OpenList 代理目标配置无效", http.StatusInternalServerError)
		})
	}
	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	proxy.FlushInterval = -1
	originalDirector := proxy.Director
	proxy.Director = func(r *http.Request) {
		incomingHost := r.Host
		originalDirector(r)
		// 保留公网 Host，OpenList 生成的下载/分享链接才指向公网域名。
		r.Host = r.Header.Get("X-Forwarded-Host")
		if r.Host == "" {
			r.Host = incomingHost
		}
		if r.Header.Get("X-Forwarded-Host") == "" && incomingHost != "" {
			r.Header.Set("X-Forwarded-Host", incomingHost)
		}
		if proto := r.Header.Get("X-Forwarded-Proto"); proto == "" {
			if r.TLS != nil {
				r.Header.Set("X-Forwarded-Proto", "https")
			} else {
				r.Header.Set("X-Forwarded-Proto", "http")
			}
		}
	}
	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
		http.Error(w, "OpenList sidecar 暂不可用，请查看容器日志 [start.sh] 段", http.StatusBadGateway)
	}
	return proxy
}

// combinedEntryBypass 在 chi 之外处理 /OpenList 与 /LitePan，
// 保证 WebDAV 等非标准方法也能透传到 OpenList。
func combinedEntryBypass(next http.Handler) http.Handler {
	proxy := openListProxyHandler()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == openListBasePath || strings.HasPrefix(r.URL.Path, openListBasePath+"/"):
			proxy.ServeHTTP(w, r)
		case r.URL.Path == "/openlist" || strings.HasPrefix(r.URL.Path, "/openlist/"):
			redirectLitePan(w, r, openListBasePath+strings.TrimPrefix(r.URL.Path, "/openlist"))
		case r.URL.Path == "/LitePan" || r.URL.Path == "/LitePan/":
			redirectLitePan(w, r, "/")
		case strings.HasPrefix(r.URL.Path, "/LitePan/"):
			redirectLitePan(w, r, strings.TrimPrefix(r.URL.Path, "/LitePan"))
		default:
			next.ServeHTTP(w, r)
		}
	})
}

func redirectLitePan(w http.ResponseWriter, r *http.Request, target string) {
	if target == "" {
		target = "/"
	}
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	status := http.StatusFound
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		status = http.StatusTemporaryRedirect
	}
	http.Redirect(w, r, target, status)
}
