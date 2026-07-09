package main

import (
	"encoding/json"
	"sort"
)

// draftVersion is the JSON Schema dialect emitted by default.
const draftVersion = "https://json-schema.org/draft/2020-12/schema"

// Schema is the subset of JSON Schema produced by the inferrer. Fields are
// omitted when they carry no information so the output stays readable.
type Schema struct {
	Schema     string             `json:"$schema,omitempty"`
	Title      string             `json:"title,omitempty"`
	Type       string             `json:"type,omitempty"`
	Properties map[string]*Schema `json:"properties,omitempty"`
	Items      *Schema            `json:"items,omitempty"`
	Required   []string           `json:"required,omitempty"`
}

// InferenceOptions tunes how samples are collapsed into a single schema.
type InferenceOptions struct {
	Title             string
	SchemaURI         string
	MaxDepth          int
	RequiredThreshold float64
}

// Infer builds one schema from decoded JSONL records.
func Infer(samples []any, opts InferenceOptions) *Schema {
	if opts.SchemaURI == "" {
		opts.SchemaURI = draftVersion
	}
	if opts.MaxDepth <= 0 {
		opts.MaxDepth = 8
	}
	if opts.RequiredThreshold <= 0 || opts.RequiredThreshold > 1 {
		opts.RequiredThreshold = 0.9
	}
	root := inferSamples(samples, 0, opts)
	root.Schema = opts.SchemaURI
	root.Title = opts.Title
	return root
}

// inferSamples unions the observed JSON types at one node and recurses into
// object keys and array items. Type is left unset when samples disagree.
func inferSamples(samples []any, depth int, opts InferenceOptions) *Schema {
	s := &Schema{}
	if len(samples) == 0 {
		return s
	}
	if depth >= opts.MaxDepth {
		return s
	}

	types := map[string]bool{}
	var objects []map[string]any
	var items []any
	for _, sample := range samples {
		switch v := sample.(type) {
		case map[string]any:
			types["object"] = true
			objects = append(objects, v)
		case []any:
			types["array"] = true
			items = append(items, v...)
		case string:
			types["string"] = true
		case bool:
			types["boolean"] = true
		case float64, json.Number:
			types["number"] = true
		case nil:
			types["null"] = true
		}
	}
	if len(types) == 1 {
		for name := range types {
			s.Type = name
		}
	}

	if len(objects) > 0 {
		counts := map[string]int{}
		values := map[string][]any{}
		for _, obj := range objects {
			for key, val := range obj {
				counts[key]++
				values[key] = append(values[key], val)
			}
		}
		keys := make([]string, 0, len(counts))
		for key := range counts {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		s.Properties = make(map[string]*Schema, len(keys))
		for _, key := range keys {
			s.Properties[key] = inferSamples(values[key], depth+1, opts)
			share := float64(counts[key]) / float64(len(objects))
			if share >= opts.RequiredThreshold {
				s.Required = append(s.Required, key)
			}
		}
	}

	if len(items) > 0 {
		s.Items = inferSamples(items, depth+1, opts)
	}
	return s
}
