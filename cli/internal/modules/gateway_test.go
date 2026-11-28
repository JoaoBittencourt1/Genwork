package modules

import (
	"strings"
	"testing"

	"github.com/JoaoBittencourt1/Genwork/sdk/go/manifest"
)

func TestConventionsFollowTheModuleID(t *testing.T) {
	conventions := ConventionsFor("time-tracking")
	if conventions.Profile != "time-tracking" || conventions.MigrateService != "time-tracking-migrate" || conventions.DatabaseRole != "time-tracking" ||
		conventions.PasswordVariable != "TIME_TRACKING_DB_PASSWORD" || conventions.DatabaseURLVariable != "TIME_TRACKING_DATABASE_URL" ||
		conventions.UpstreamVariable != "TIME_TRACKING_UPSTREAM" || conventions.EncryptionKeyVariable != "TIME_TRACKING_ENCRYPTION_KEY" {
		t.Errorf("conventions = %+v", conventions)
	}
	if services := ConventionsFor("gentasks").Services(); len(services) != 2 || services[0] != "gentasks-migrate" || services[1] != "gentasks" {
		t.Errorf("services = %v", services)
	}
}

func TestRenderGatewayConfigRoutesCoreAndInstalledModules(t *testing.T) {
	rendered, err := RenderGatewayConfig([]manifest.ModuleManifest{moduleFixture("wiki", "1.0.0"), moduleFixture("gentasks", "0.1.0")})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	content := string(rendered)

	for _, expected := range []string{
		"location /internal/ { return 404; }",
		"location /api/core/ { set $upstream ${CORE_UPSTREAM}; proxy_pass $upstream; }",
		"location /.well-known/ { set $upstream ${CORE_UPSTREAM}; proxy_pass $upstream; }",
		"proxy_set_header X-Forwarded-For $remote_addr;",
		"client_max_body_size 0;",
		"proxy_buffering off;",
		"proxy_request_buffering off;",
		"proxy_read_timeout 3600s;",
		"proxy_send_timeout 3600s;",
		"resolver 127.0.0.11 valid=10s ipv6=off;",
	} {
		if !strings.Contains(content, expected) {
			t.Errorf("missing %q in:\n%s", expected, content)
		}
	}
	gentasks := strings.Index(content, "location /api/gentasks/v1/ { set $upstream ${GENTASKS_UPSTREAM}; proxy_pass $upstream; }")
	wiki := strings.Index(content, "location /api/wiki/v1/ { set $upstream ${WIKI_UPSTREAM}; proxy_pass $upstream; }")
	if gentasks < 0 || wiki < 0 || gentasks > wiki {
		t.Errorf("module routes missing or unsorted:\n%s", content)
	}
	if strings.Contains(content, "[[") || strings.Contains(content, "{{") {
		t.Errorf("template markers must not survive rendering:\n%s", content)
	}
}

func TestRenderGatewayConfigWithoutModules(t *testing.T) {
	rendered, err := RenderGatewayConfig(nil)
	if err != nil || !strings.Contains(string(rendered), "location /api/core/") {
		t.Errorf("rendered = %s, err = %v", rendered, err)
	}
	if strings.Contains(string(rendered), "gentasks") {
		t.Errorf("no module route expected:\n%s", rendered)
	}
}

func TestRenderGatewayConfigRoutesTheMCPServer(t *testing.T) {
	rendered, err := RenderGatewayConfig(nil)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	content := string(rendered)

	for _, expected := range []string{
		"location = /mcp { set $upstream ${MCP_UPSTREAM}; proxy_pass $upstream; }",
		"location /mcp/  { set $upstream ${MCP_UPSTREAM}; proxy_pass $upstream; }",
	} {
		if !strings.Contains(content, expected) {
			t.Errorf("missing %q in:\n%s", expected, content)
		}
	}
	resourceMetadata := strings.Index(content, "location /.well-known/oauth-protected-resource { set $upstream ${MCP_UPSTREAM}; proxy_pass $upstream; }")
	wellKnown := strings.Index(content, "location /.well-known/ {")
	if resourceMetadata < 0 || resourceMetadata > wellKnown {
		t.Errorf("the protected resource metadata must be routed to the MCP server before /.well-known/:\n%s", content)
	}
}

func TestRenderGatewayConfigServesTheWebAppOnEveryOtherPath(t *testing.T) {
	rendered, err := RenderGatewayConfig([]manifest.ModuleManifest{moduleFixture("gentasks", "0.5.0")})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	content := string(rendered)

	catchAll := strings.LastIndex(content, "location / {")
	if catchAll < 0 || catchAll < strings.Index(content, "location /api/gentasks/v1/") {
		t.Fatalf("the web app must be the last route:\n%s", content)
	}
	for _, expected := range []string{"root /srv/web;", "add_header Cache-Control \"no-cache\";", "try_files $uri /index.html;"} {
		if !strings.Contains(content[catchAll:], expected) {
			t.Errorf("web app route is missing %q:\n%s", expected, content[catchAll:])
		}
	}
	assets := "location /assets/ {\n        root /srv/web;\n        try_files $uri =404;\n        charset utf-8;\n        charset_types text/css text/javascript text/plain;\n        add_header Cache-Control \"public, max-age=31536000, immutable\";\n    }"
	if !strings.Contains(content, assets) {
		t.Errorf("hashed assets must be immutable and never fall back to index.html:\n%s", content)
	}
	if !strings.Contains(content, "location /api/ { return 404; }") {
		t.Errorf("unknown API paths must answer 404 instead of the web app:\n%s", content)
	}
	if !strings.Contains(content, "error_page 404 /__gw_empty404;") {
		t.Errorf("a gateway 404 must use an empty body:\n%s", content)
	}
}
