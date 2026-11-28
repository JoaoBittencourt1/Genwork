package modules

import (
	"bytes"
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"text/template"

	"github.com/JoaoBittencourt1/Genwork/sdk/go/manifest"
)

//go:embed templates/nginx-gateway.conf.tmpl
var gatewayConfigTemplate string

// Go template delimiters are [[ ]]: nginx and envsubst both use $ and braces.
var gatewayConfig = template.Must(template.New("nginx-gateway.conf").Delims("[[", "]]").Parse(gatewayConfigTemplate))

type gatewayRoute struct {
	APIPrefix        string
	UpstreamVariable string
}

// RenderGatewayConfig routes core plus every installed module; upstream addresses stay in .env (rule 1).
func RenderGatewayConfig(installed []manifest.ModuleManifest) ([]byte, error) {
	sorted := slices.Clone(installed)
	slices.SortFunc(sorted, func(left, right manifest.ModuleManifest) int { return strings.Compare(left.ID, right.ID) })
	routes := make([]gatewayRoute, 0, len(sorted))
	for _, moduleManifest := range sorted {
		routes = append(routes, gatewayRoute{APIPrefix: moduleManifest.APIPrefix, UpstreamVariable: ConventionsFor(moduleManifest.ID).UpstreamVariable})
	}
	var rendered bytes.Buffer
	if err := gatewayConfig.Execute(&rendered, routes); err != nil {
		return nil, fmt.Errorf("render the gateway config: %w", err)
	}
	return rendered.Bytes(), nil
}
