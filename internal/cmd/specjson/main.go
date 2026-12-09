// Command specjson writes a stable JSON representation of an OpenAPI YAML
// document for spec-check. Object keys are sorted and array order is preserved.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

func canonicalize(input io.Reader, output io.Writer) error {
	decoder := yaml.NewDecoder(input)
	var spec map[string]any
	if err := decoder.Decode(&spec); err != nil {
		return err
	}
	if spec == nil {
		return errors.New("expected an OpenAPI object")
	}
	var extra yaml.Node
	switch err := decoder.Decode(&extra); err {
	case io.EOF:
	case nil:
		return errors.New("expected a single YAML document")
	default:
		return err
	}
	encoder := json.NewEncoder(output)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	return encoder.Encode(spec)
}

func main() {
	if err := canonicalize(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
