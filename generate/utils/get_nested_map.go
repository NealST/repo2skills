package utils

func GetNestedMap(data map[string]interface{}, key string) (map[string]interface{}, bool) {
	if value, exists := data[key]; exists {
		if nestedMap, ok := value.(map[string]interface{}); ok {
			return nestedMap, true
		}
	}
	return nil, false
}
