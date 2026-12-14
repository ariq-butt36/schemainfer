package main

import (
	"encoding/json"
	"testing"
)

func TestInferThresholdHalf(t *testing.T) {
	var samples []any
	for _, line := range []string{
		`{"id":1,"params":[]}`,
		`{"id":2}`,
	} {
		var value any
		if err := json.Unmarshal([]byte(line), &value); err != nil {
			t.Fatalf("decode: %v", err)
		}
		samples = append(samples, value)
	}
	schema := Infer(samples, InferenceOptions{RequiredThreshold: 0.5})
	found := false
	for _, key := range schema.Required {
		if key == "params" {
			found = true
		}
	}
	if !found {
		t.Fatalf("params not required at threshold 0.5: %v", schema.Required)
	}
}
