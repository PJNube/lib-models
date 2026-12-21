package dtos

import (
	"bytes"
	"encoding/json"
	"testing"
)

// A ce-nats reply decoded into APIResponse and encoded again keeps the keys it
// puts beside data, and each error keeps its path and code.
func TestAPIResponseRoundTripKeepsCENatsKeys(t *testing.T) {
	in := []byte(`{"status":"success","code":201,"data":{"uid":100009},` +
		`"actionResults":[{"name":"set","result":[{"name":"out","value":10}]}],` +
		`"notices":[{"code":"LOOPBACK_MOVED","message":"moved","uid":7}],` +
		`"userAccessUnavailable":true,` +
		`"errors":[{"field":"","message":"Invalid component type","errorCode":"NOT_FOUND","path":["nodes",1]}]}`)

	var resp APIResponse
	dec := json.NewDecoder(bytes.NewReader(in))
	dec.UseNumber()
	if err := dec.Decode(&resp); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(&resp)
	if err != nil {
		t.Fatal(err)
	}

	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"actionResults", "notices", "userAccessUnavailable"} {
		if _, ok := got[k]; !ok {
			t.Errorf("%s dropped: %s", k, out)
		}
	}
	if got["userAccessUnavailable"] != true {
		t.Errorf("userAccessUnavailable = %v", got["userAccessUnavailable"])
	}
	errs, _ := got["errors"].([]any)
	if len(errs) != 1 {
		t.Fatalf("errors = %v", got["errors"])
	}
	path, _ := errs[0].(map[string]any)["path"].([]any)
	if len(path) != 2 || path[0] != "nodes" || path[1] != float64(1) {
		t.Errorf("path = %v", path)
	}
	if code := errs[0].(map[string]any)["errorCode"]; code != "NOT_FOUND" {
		t.Errorf("errorCode = %v", code)
	}
}

// A response without them encodes exactly as before.
func TestAPIResponseOmitsEmptyCENatsKeys(t *testing.T) {
	out, err := json.Marshal(APIResponse{Status: "success", Code: 200, Errors: []APIError{{Field: "id", Message: "x"}}})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"status":"success","code":200,"errors":[{"field":"id","message":"x"}]}`
	if string(out) != want {
		t.Errorf("got %s, want %s", out, want)
	}
}
