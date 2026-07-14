package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "schemainfer:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("schemainfer", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	out := fs.String("out", "", "write schema to this file instead of stdout")
	title := fs.String("title", "", "schema title annotation")
	draft := fs.String("draft", draftVersion, "schema $schema URI")
	maxDepth := fs.Int("max-depth", 8, "maximum nesting depth to inspect")
	threshold := fs.Float64("required-threshold", 0.9, "fraction of records a field must appear in")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "usage: schemainfer [flags] samples.jsonl")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("expected exactly one JSONL input path")
	}
	samples, err := readJSONL(fs.Arg(0))
	if err != nil {
		return err
	}
	schema := Infer(samples, InferenceOptions{
		Title:             *title,
		SchemaURI:         *draft,
		MaxDepth:          *maxDepth,
		RequiredThreshold: *threshold,
	})
	data, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if *out == "" {
		_, err = os.Stdout.Write(data)
		return err
	}
	return os.WriteFile(*out, data, 0o644)
}

// readJSONL decodes one JSON value per non-empty line.
func readJSONL(path string) ([]any, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var samples []any
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	line := 0
	for scanner.Scan() {
		line++
		text := scanner.Bytes()
		if len(bytes.TrimSpace(text)) == 0 {
			continue
		}
		var value any
		if err := json.Unmarshal(text, &value); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		samples = append(samples, value)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return samples, nil
}
