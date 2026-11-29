// Package neoagent holds files embedded from the repository root.
package neoagent

import _ "embed"

// NeoDataManifest is neodata.yaml: the complete list of product statistics
// NeoAgent may report to NeoData.
//
//go:embed neodata.yaml
var NeoDataManifest []byte
