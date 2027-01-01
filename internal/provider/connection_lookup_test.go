package provider

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestConnectionFields(t *testing.T) {
	r := remoteAdapter{AdapterID: "sftp", PrimaryCredentialID: "saved", Config: `{"host":"box","port":2222,"verifyHostKey":false,"password":"hidden","token":"hidden","newField":"hidden","pathPrefix":"https://hidden@host"}`}
	values, err := connectionFields(t.Context(), r)
	if err != nil {
		t.Fatal(err)
	}
	cfg := stringMap(values["config"].(types.Map))
	if len(cfg) != 3 || cfg["host"] != "box" || cfg["port"] != "2222" || cfg["verifyHostKey"] != "false" || !values["credential_id"].Equal(str("saved")) {
		t.Fatal("incorrect public projection")
	}
	r.Provided = json.RawMessage(`{"owner":"other"}`)
	r.Config = "redacted"
	values, err = connectionFields(t.Context(), r)
	if err != nil || !values["config"].IsNull() || !values["credential_id"].IsNull() || !values["host_local"].IsNull() {
		t.Fatal("provided connection details leaked")
	}
	r.Provided = nil
	if _, err = connectionFields(t.Context(), r); err == nil {
		t.Fatal("malformed config accepted")
	}
}
