package provider

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestSavedSSHKey(t *testing.T) {
	const metadata = `{"sshHostKeys":{"primary":{"host":"Box","port":22,"key":"raw-material","type":"ssh-ed25519","fingerprint":"SHA256:known"}},"sshHostKeyChanged":"SHA256:other"}`
	for _, tc := range []struct {
		adapter string
		cfg     map[string]string
		applies bool
	}{
		{"sftp", map[string]string{"host": "box"}, true},
		{"sftp", map[string]string{"host": "box", "port": "23"}, false},
		{"sftp", map[string]string{"host": "box", "verifyHostKey": "false"}, false},
		{"sqlite", map[string]string{"mode": "ssh", "host": "other"}, false},
		{"mssql", map[string]string{"fileTransferMode": "ssh", "host": "box"}, true},
		{"mysql", map[string]string{"connectionMode": "ssh", "sshHost": "box"}, true},
	} {
		v, err := hostKey(tc.adapter, tc.cfg, metadata)
		if err != nil || v.IsNull() || strings.Contains(v.String(), "raw-material") || !v.Attributes()["applies_to_endpoint"].Equal(types.BoolValue(tc.applies)) || !v.Attributes()["changed_fingerprint"].Equal(str("SHA256:other")) {
			t.Errorf("%s unexpected pin, err %v", tc.adapter, err)
		}
	}
	v, err := hostKey("sftp", map[string]string{"host": "box"}, "")
	if err != nil || !v.Attributes()["fingerprint"].IsNull() {
		t.Fatal("missing pin")
	}
	v, err = hostKey("sqlite", map[string]string{"mode": "local"}, metadata)
	if err != nil || !v.IsNull() {
		t.Fatal("unexpected SSH metadata")
	}
}
