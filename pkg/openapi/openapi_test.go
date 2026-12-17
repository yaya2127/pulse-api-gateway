package openapi

import "testing"

func TestOpenAPI_ValidateAndSanitize(t *testing.T) {
	contract := RouteContract{
		Method: "POST",
		Path:   "/v1/transfers",
		RequiredFields: map[string]FieldType{
			"account": TypeString,
			"amount":  TypeNumber,
		},
	}
	err := ValidateJSONPayload(contract, []byte(`{"account":"ETB-001","amount":250.5}`))
	if err != nil {
		t.Fatalf("expected valid payload, got %v", err)
	}
	if err := ValidateJSONPayload(contract, []byte(`{"account":"ETB-001"}`)); err == nil {
		t.Fatal("expected missing field error")
	}

	cleaned := StripUnknownQueryParams(map[string]string{"limit": "10", "evil": "1"}, []string{"limit"})
	if len(cleaned) != 1 || cleaned["limit"] != "10" {
		t.Fatalf("unexpected sanitized params: %v", cleaned)
	}
}
