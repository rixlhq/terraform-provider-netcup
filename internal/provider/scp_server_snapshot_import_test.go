package provider_test

import (
	"fmt"
	"testing"
)

func TestAccScpServerSnapshot_cleanImport(t *testing.T) {
	config := newSCPReadMock(t, map[string]string{
		"/servers/12345/snapshots/online":  `{"name": "online", "uuid": "s1", "description": "", "disks": ["vda", "vdb"], "online": true}`,
		"/servers/12345/snapshots/offline": `{"name": "offline", "uuid": "s2", "description": "", "disks": ["vda"], "online": false}`,
	})
	for name, attrs := range map[string]string{
		"online":  "online_snapshot = true",
		"offline": "online_snapshot = false\n  disk_name = \"vda\"",
	} {
		t.Run(name, func(t *testing.T) {
			expectCleanImport(t, config+fmt.Sprintf("resource \"netcup_scp_server_snapshot\" \"test\" {\n  server_id = 12345\n  name = %q\n  %s\n}\n", name, attrs),
				"netcup_scp_server_snapshot.test", "12345/"+name)
		})
	}
}
