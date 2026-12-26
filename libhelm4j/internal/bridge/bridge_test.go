package bridge

import (
	"maps"
	"testing"
)

func TestParseOptionsPreservesIntegersInUntypedValues(t *testing.T) {
	type dummy struct {
		Values map[string]any `json:"values"`
	}

	opts, err := ParseOptions[dummy](
		`{"values":{"int":10000000,"negative":-3,"float":1.5,"huge":1e30,"text":"7","nested":{"list":[9007199254740993]}}}`)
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

func TestMarshalJSONReplacesInvalidUTF8(t *testing.T) {
	payload, err := MarshalJSON(map[string]string{"readme": "caf\xe9"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if payload != "{\"readme\":\"caf\ufffd\"}" {
		t.Fatalf("unexpected payload: %s", payload)
	}
}
