package openapi

import (
	"encoding/json"
	"fmt"
)

func ValidateJSONPayload(contract RouteContract, raw []byte) error {
	var body map[string]interface{}
	if err := json.Unmarshal(raw, &body); err != nil {
		return fmt.Errorf("malformed json: %w", err)
	}
	for field, expectedType := range contract.RequiredFields {
		val, exists := body[field]
		if !exists {
			return fmt.Errorf("missing required field: %s", field)
		}
		if !matchesType(val, expectedType) {
			return fmt.Errorf("field %s expected %s", field, expectedType)
		}
	}
	return nil
}

func matchesType(v interface{}, ft FieldType) bool {
	switch ft {
	case TypeString:
		_, ok := v.(string)
		return ok
	case TypeNumber:
		_, ok := v.(float64)
		return ok
	case TypeBool:
		_, ok := v.(bool)
		return ok
	default:
		return false
	}
}
