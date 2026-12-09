package main

import (
	"encoding/json"
	"fmt"
	"iter"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kosli-dev/cli/internal/utils"
)

// LoadJsonData loads json data from a file
func LoadJsonData(filepath string) (any, error) {
	var err error
	var result any
	content := `{}`
	if filepath != "" {
		content, err = utils.LoadFileContent(filepath)
		if err != nil {
			return result, err
		}
		if !utils.IsJSON(content) {
			return result, fmt.Errorf("%s does not contain a valid JSON", filepath)
		}
		logger.Debug("loaded user data file content from: %s", filepath)
	}
	decoder := json.NewDecoder(strings.NewReader(content))
	decoder.UseNumber()
	if err := decoder.Decode(&result); err != nil {
		return result, err
	}
	result, err = exactIntegers(result)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath, err)
	}
	return result, nil
}

// exactIntegers replaces each json.Number in a decoded JSON value: an
// integer stays as written, because a float64 holds integers exactly only
// up to 2^53, and any other number becomes a float64, so that 1.0 is still
// sent as 1.
func exactIntegers(value any) (any, error) {
	var err error
	switch collection := value.(type) {
	case json.Number:
		return exactJSONNumber(collection)
	case []any:
		err = exactNumbersIn(slices.All(collection), func(i int, number any) {
			collection[i] = number
		})
	case map[string]any:
		err = exactNumbersIn(maps.All(collection), func(key string, number any) {
			collection[key] = number
		})
	}
	if err != nil {
		return nil, err
	}
	return value, nil
}

func exactJSONNumber(value json.Number) (any, error) {
	if !strings.ContainsAny(value.String(), ".eE") {
		return value, nil
	}
	number, err := value.Float64()
	if err != nil {
		return nil, fmt.Errorf("number %s does not fit in a float64", value)
	}
	return number, nil
}

func exactNumbersIn[K comparable](members iter.Seq2[K, any], set func(K, any)) error {
	for key, item := range members {
		number, err := exactIntegers(item)
		set(key, number)
		if err != nil {
			return err
		}
	}
	return nil
}

// LoadOptionalJsonData loads json data from a file, and returns nil when no
// file was given so that an omitempty field stays out of the payload.
func LoadOptionalJsonData(filepath string) (any, error) {
	if filepath == "" {
		return nil, nil
	}
	return LoadJsonData(filepath)
}

// LoadAttestationData loads the data of a custom attestation from a JSON or
// YAML file. The extension picks the format, and YAML is converted to the
// JSON value it describes.
//
// A file holds a stream of documents: any number in YAML, exactly one in
// JSON. With asList the data is the list of those documents, otherwise the
// file must hold exactly one document and the data is that document.
func LoadAttestationData(path string, asList bool) (any, error) {
	var documents []any
	format := "JSON"
	switch strings.ToLower(filepath.Ext(path)) {
	case ".yaml", ".yml":
		format = "YAML"
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		documents, err = utils.YAMLDocuments(content)
		if err != nil {
			return nil, fmt.Errorf("%s does not contain valid YAML: %w", path, err)
		}
	default:
		document, err := LoadJsonData(path)
		if err != nil {
			return nil, err
		}
		documents = []any{document}
	}

	if asList {
		return documents, nil
	}
	switch len(documents) {
	case 0:
		return nil, fmt.Errorf("%s contains no %s documents. Use --attestation-data-as-list to send an empty list", path, format)
	case 1:
		return documents[0], nil
	default:
		return nil, fmt.Errorf("%s contains %d %s documents. Use --attestation-data-as-list to send them as a list", path, len(documents), format)
	}
}
