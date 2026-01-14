package utils

import (
	"encoding/json"
	"strconv"
	"strings"
)

// GetString extracts a string value from a map
func GetString(input map[string]interface{}, key string) string {
	if input == nil {
		return ""
	}
	if val, ok := input[key]; ok {
		switch v := val.(type) {
		case string:
			return v
		case json.Number:
			return v.String()
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64)
		case int:
			return strconv.Itoa(v)
		}
	}
	return ""
}

// GetIntOrDefault extracts an int value from a map, returning default if not found
func GetIntOrDefault(input map[string]interface{}, key string, def int) int {
	if val, ok := GetOptionalInt(input, key); ok {
		return val
	}
	return def
}

// GetOptionalInt extracts an optional int value from a map
func GetOptionalInt(input map[string]interface{}, key string) (int, bool) {
	if input == nil {
		return 0, false
	}
	val, ok := input[key]
	if !ok {
		return 0, false
	}
	switch v := val.(type) {
	case json.Number:
		num, err := v.Int64()
		if err == nil {
			return int(num), true
		}
	case float64:
		return int(v), true
	case int:
		return v, true
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			return 0, false
		}
		parsed, err := strconv.Atoi(trimmed)
		if err == nil {
			return parsed, true
		}
	}
	return 0, false
}

// ToInt converts various types to int
func ToInt(v interface{}) int {
	switch val := v.(type) {
	case json.Number:
		num, err := val.Int64()
		if err == nil {
			return int(num)
		}
	case float64:
		return int(val)
	case int:
		return val
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(val))
		if err == nil {
			return parsed
		}
	}
	return 0
}
