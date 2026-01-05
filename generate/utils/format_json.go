package utils

import (
	"encoding/json"
	"fmt"
)

func FormatJSON(input []byte) (string, error) {
	var obj interface{}
	if err := json.Unmarshal(input, &obj); err != nil {
		return "", fmt.Errorf("failed to unmarshal JSON: %v", err)
	}
	formatted, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON: %v", err)
	}

	return string(formatted), nil
}
