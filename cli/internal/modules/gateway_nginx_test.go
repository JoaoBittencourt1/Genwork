package modules

import (
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JoaoBittencourt1/Genwork/sdk/go/manifest"
)

func TestGatewayImageLimitsEnvsubstToUpstreamsAndThePort(t *testing.T) {
	dockerfile, err := os.ReadFile("../../../deploy/gateway/Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	content := string(dockerfile)
	if !strings.Contains(content, "FROM nginx:stable-alpine") || strings.Contains(content, "caddy:") {
		t.Errorf("gateway image must be nginx:stable-alpine:\n%s", content)
	}
	if !strings.Contains(content, `ENV NGINX_ENVSUBST_FILTER="_UPSTREAM$$|^GATEWAY_PORT$$"`) {
		t.Errorf("NGINX_ENVSUBST_FILTER must keep nginx $variables, got:\n%s", content)
	}
}

func TestRenderedGatewayConfigPassesNginx(t *testing.T) {
	nginx, err := exec.LookPath("nginx")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("nginx is required in CI to validate the gateway config")
		}
		t.Skip("nginx is not installed")
	}
	rendered, err := RenderGatewayConfig([]manifest.ModuleManifest{moduleFixture("wiki", "1.0.0"), moduleFixture("gentasks", "0.1.0")})
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	webRoot := filepath.Join(directory, "web")
	if err := os.MkdirAll(filepath.Join(webRoot, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webRoot, "index.html"), []byte("<!doctype html><title>genwork</title>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webRoot, "assets", "app.js"), []byte("console.log(1)"), 0o644); err != nil {
		t.Fatal(err)
	}
	port := freePort(t)
	config := string(rendered)
	config = strings.ReplaceAll(config, "root /srv/web;", "root "+webRoot+";")
	config = strings.ReplaceAll(config, "access_log /dev/stdout genwork;", "access_log "+filepath.Join(directory, "access.log")+" genwork;")
	config = strings.ReplaceAll(config, "error_log  /dev/stderr warn;", "error_log "+filepath.Join(directory, "error.log")+" warn;")
	for name, value := range map[string]string{
		"GATEWAY_PORT":      port,
		"CORE_UPSTREAM":     "http://core:8484",
		"MCP_UPSTREAM":      "http://mcp:8092",
		"GENTASKS_UPSTREAM": "http://gentasks:8090",
		"WIKI_UPSTREAM":     "http://wiki:8093",
	} {
		config = strings.ReplaceAll(config, "${"+name+"}", value)
	}
	for _, kept := range []string{"$remote_addr", "$uri", "$http_host", "${pre}", "${post}", "$gw_log_uri"} {
		if !strings.Contains(config, kept) {
			t.Errorf("substitution removed %s:\n%s", kept, config)
		}
	}
	gatewayPath := filepath.Join(directory, "gateway.conf")
	if err := os.WriteFile(gatewayPath, []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	mainPath := filepath.Join(directory, "nginx.conf")
	temp := filepath.Join(directory, "temp")
	for _, name := range []string{"body", "proxy", "fastcgi", "uwsgi", "scgi"} {
		if err := os.MkdirAll(filepath.Join(temp, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	main := strings.Join([]string{
		"worker_processes 1;",
		"error_log " + filepath.Join(directory, "nginx.log") + " warn;",
		"pid " + filepath.Join(directory, "nginx.pid") + ";",
		"daemon off;",
		"events { worker_connections 64; }",
		"http {",
		"    client_body_temp_path " + filepath.Join(temp, "body") + ";",
		"    proxy_temp_path " + filepath.Join(temp, "proxy") + ";",
		"    fastcgi_temp_path " + filepath.Join(temp, "fastcgi") + ";",
		"    uwsgi_temp_path " + filepath.Join(temp, "uwsgi") + ";",
		"    scgi_temp_path " + filepath.Join(temp, "scgi") + ";",
		"    include " + gatewayPath + ";",
		"}",
		"",
	}, "\n")
	if err := os.WriteFile(mainPath, []byte(main), 0o644); err != nil {
		t.Fatal(err)
	}

	command := exec.Command(nginx, "-c", mainPath)
	logFile, err := os.Create(filepath.Join(directory, "process.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer logFile.Close()
	command.Stdout = logFile
	command.Stderr = logFile
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = command.Process.Kill()
		_, _ = command.Process.Wait()
	})
	base := "http://127.0.0.1:" + port
	if !waitForGateway(base) {
		logged, _ := os.ReadFile(filepath.Join(directory, "process.log"))
		t.Fatalf("nginx did not start: %s", logged)
	}

	asset := getGateway(t, base+"/assets/app.js")
	if asset.status != http.StatusOK || asset.body != "console.log(1)" || !strings.Contains(asset.header.Get("Content-Type"), "javascript") ||
		asset.header.Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Errorf("asset = %d %q %v", asset.status, asset.body, asset.header)
	}
	missing := getGateway(t, base+"/assets/missing.js")
	if missing.status != http.StatusNotFound || missing.body != "" {
		t.Errorf("missing asset = %d %q", missing.status, missing.body)
	}
	page := getGateway(t, base+"/tasks/abc")
	if page.status != http.StatusOK || !strings.Contains(page.body, "<title>genwork</title>") || page.header.Get("Cache-Control") != "no-cache" {
		t.Errorf("client route = %d %q %v", page.status, page.body, page.header)
	}
	unknown := getGateway(t, base+"/api/nope")
	if unknown.status != http.StatusNotFound || unknown.body != "" {
		t.Errorf("unknown API = %d %q", unknown.status, unknown.body)
	}
	internal := getGateway(t, base+"/internal/v1/modules/gentasks")
	if internal.status != http.StatusNotFound || internal.body != "" {
		t.Errorf("internal path = %d %q", internal.status, internal.body)
	}
}

func freePort(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
}

func waitForGateway(base string) bool {
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		response, err := http.Get(base + "/")
		if err == nil {
			response.Body.Close()
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}

type gatewayResponse struct {
	status int
	header http.Header
	body   string
}

func getGateway(t *testing.T, url string) gatewayResponse {
	t.Helper()
	response, err := http.Get(url)
	if err != nil {
		t.Fatalf("get %s: %v", url, err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return gatewayResponse{status: response.StatusCode, header: response.Header, body: string(body)}
}
