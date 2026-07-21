package main

import (
	"encoding/json"
	"testing"
)

func decode(t *testing.T, lines ...string) []any {
	t.Helper()
	samples := make([]any, 0, len(lines))
	for _, line := range lines {
		var value any
		if err := json.Unmarshal([]byte(line), &value); err != nil {
			t.Fatalf("decode %q: %v", line, err)
		}
		samples = append(samples, value)
	}
	return samples
}

func TestInferRequiredFields(t *testing.T) {
	samples := decode(t,
		`{"id":1,"method":"eth_call"}`,
		`{"id":2,"method":"eth_blockNumber"}`,
		`{"id":3,"method":"eth_chainId","params":[]}`,
	)
	schema := Infer(samples, InferenceOptions{RequiredThreshold: 0.9})
	if schema.Type != "object" {
		t.Fatalf("type = %q, want object", schema.Type)
	}
	if got := schema.Required; len(got) != 2 || got[0] != "id" || got[1] != "method" {
		t.Fatalf("required = %v, want [id method]", got)
	}
	if _, ok := schema.Properties["params"]; !ok {
		t.Fatal("params property missing")
	}
}

func TestInferArrayItems(t *testing.T) {
	samples := decode(t, `{"result":["0x1","0x2"]}`, `{"result":["0x3"]}`)
	schema := Infer(samples, InferenceOptions{})
	items := schema.Properties["result"].Items
	if items == nil || items.Type != "string" {
		t.Fatalf("items = %+v, want string schema", items)
	}
}

func TestInferMaxDepth(t *testing.T) {
	samples := decode(t, `{"a":{"b":{"c":1}}}`)
	schema := Infer(samples, InferenceOptions{MaxDepth: 2})
	if schema.Properties["a"] == nil {
		t.Fatal("a missing")
	}
	if schema.Properties["a"].Properties["b"] == nil {
		t.Fatal("b missing")
	}
	if nested := schema.Properties["a"].Properties["b"]; len(nested.Properties) != 0 {
		t.Fatalf("depth cap ignored: %+v", nested.Properties)
	}
}
