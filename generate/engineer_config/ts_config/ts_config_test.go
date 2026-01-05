package ts_config

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/tidwall/gjson"
)

func TestGetCompilerOptionsDefaults(t *testing.T) {
	schema := map[string]interface{}{
		"definitions": map[string]interface{}{
			"compilerOptionsDefinition": map[string]interface{}{
				"properties": map[string]interface{}{
					"compilerOptions": map[string]interface{}{
						"properties": map[string]interface{}{
							"target": map[string]interface{}{
								"default": "es3",
							},
							"module": map[string]interface{}{
								"default": "commonjs",
							},
							"strict": map[string]interface{}{
								"default": false,
							},
						},
					},
				},
			},
		},
	}

	expected := map[string]interface{}{
		"target": "es3",
		"module": "commonjs",
		"strict": false,
	}

	schemaBytes, _ := json.Marshal(schema)
	schemaResult := gjson.ParseBytes(schemaBytes)

	defaults := getCompilerOptionsDefaults(schemaResult)

	if !reflect.DeepEqual(defaults, expected) {
		t.Errorf("Expected %v, got %v", expected, defaults)
	}
}

func TestRemoveDefaults(t *testing.T) {
	defaults := map[string]interface{}{
		"target": "es3",
		"module": "commonjs",
		"strict": false,
	}

	config := map[string]interface{}{
		"target": "es5",       // Override
		"module": "commonjs",  // Default
		"strict": true,        // Override
		"outDir": "./dist",    // No default in schema (for this test)
	}

	expected := map[string]interface{}{
		"target": "es5",
		"strict": true,
		"outDir": "./dist",
	}

	removeDefaults(config, defaults)

	if !reflect.DeepEqual(config, expected) {
		t.Errorf("Expected %v, got %v", expected, config)
	}
}
