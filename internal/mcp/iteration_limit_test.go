package mcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The tools check for cancellation only between results, so the reader must stop
// a scan that finds none.
func TestScanWithoutResultsStops(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shared.mmdb")
	if err := os.WriteFile(path, sharedNodeDatabase(), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		tool string
		args map[string]any
		code string
	}{
		{"lookup_network", map[string]any{"network": "10.0.0.0/8"}, "iteration_failed"},
		{
			"lookup_range",
			map[string]any{"start_ip": "10.0.0.0", "end_ip": "10.255.255.255"},
			"iteration_failed",
		},
		{
			"summarize_network",
			map[string]any{"network": "10.0.0.0/8", "group_by": "country"},
			"summary_failed",
		},
		{"inspect_database", map[string]any{}, "inspection_failed"},
		{"verify_database", map[string]any{}, "verification_failed"},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			// A scan that does not stop must not block the other cases.
			server := testServer(t)
			if err := server.dbManager.LoadDatabase(path); err != nil {
				t.Fatal(err)
			}
			tc.args["database"] = "shared.mmdb"
			result := modernTools(t, server)(tc.tool, tc.args)
			if result["isError"] != true {
				t.Fatalf("missing MCP error flag: %v", result)
			}
			failure := result["structuredContent"].(map[string]any)["error"].(map[string]any)
			if failure["code"] != tc.code ||
				!strings.Contains(failure["message"].(string), "node visits") {
				t.Fatalf("unexpected error: %v", failure)
			}
		})
	}
}

// sharedNodeDatabase returns an IPv4 database without data. Both records of each
// node point to the next node, so the number of paths doubles with each level.
func sharedNodeDatabase() []byte {
	const levels = 32
	var data []byte
	for node := range byte(levels) {
		// The last record is the node count, which means no data.
		data = append(data, 0, 0, node+1, 0, 0, node+1)
	}
	data = append(data, make([]byte, 16)...)
	// Each metadata string has its type and length in the first byte.
	return append(data, "\xab\xcd\xefMaxMind.com\xe9"+
		"\x5bbinary_format_major_version\xa1\x02"+
		"\x5bbinary_format_minor_version\xa0"+
		"\x4bbuild_epoch\x01\x02\x01"+
		"\x4ddatabase_type\x44Test"+
		"\x4bdescription\xe1\x42en\x44Test"+
		"\x4aip_version\xa1\x04"+
		"\x49languages\x00\x04"+
		"\x4anode_count\xc1\x20"+
		"\x4brecord_size\xa1\x18"...)
}
