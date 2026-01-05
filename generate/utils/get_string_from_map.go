package utils

func GetStringFromMap(data map[string]interface{}, key string) (string, bool) {
	if value, exists := data[key]; exists {
		if str, ok := value.(string); ok {
			return str, true
		}
	}
	return "", false
}
