// Package neoagent holds files embedded from the repository root.
package neoagent

import _ "embed"

// NeoAnalyticsManifest is neoanalytics.yaml: the complete list of product statistics
// NeoAgent may report to NeoAnalytics.
//
//go:embed neoanalytics.yaml
var NeoAnalyticsManifest []byte
