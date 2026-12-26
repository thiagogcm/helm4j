package rpc

import (
	"maps"
	"testing"
)

func TestDecodePreservesIntegersInUntypedValues(t *testing.T) {
	var opts struct {
		Values map[string]any `json:"values"`
	}
	err := decode([]byte(
		`{"values":{"int":10000000,"negative":-3,"float":1.5,"huge":1e30,"text":"7","nested":{"list":[9007199254740993]}}}`), &opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	scalars := map[string]any{
		"int": int64(10000000), "negative": int64(-3), "float": 1.5, "huge": 1e30, "text": "7",
	}
	nested := opts.Values["nested"].(map[string]any)["list"].([]any)
	delete(opts.Values, "nested")
	if !maps.Equal(opts.Values, scalars) {
		t.Fatalf("expected %#v, got %#v", scalars, opts.Values)
	}
	if nested[0] != int64(9007199254740993) {
		t.Fatalf("expected the nested integer to keep its precision, got %#v", nested[0])
	}
}

func TestEncodeReplacesInvalidUTF8(t *testing.T) {
	payload, err := encode(map[string]string{"readme": "caf\xe9"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(payload) != "{\"readme\":\"caf\ufffd\"}" {
		t.Fatalf("unexpected payload: %s", payload)
	}
}
