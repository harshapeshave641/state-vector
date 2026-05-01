package ingestion

import (
	"errors"
	"fmt"

	"github.com/tidwall/gjson"
)

// ExtractValue extracts a float64 value from a JSON body using the provided path.
func ExtractValue(body []byte, path string) (float64, error) {
	if path == "" {
		return 0, errors.New("extract path is empty")
	}

	result := gjson.GetBytes(body, path)
	if !result.Exists() {
		return 0, fmt.Errorf("path %s not found in response", path)
	}

	if result.Type != gjson.Number {
		return 0, fmt.Errorf("value at path %s is not a number", path)
	}

	return result.Float(), nil
}
