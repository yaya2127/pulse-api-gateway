package openapi

type FieldType string

const (
	TypeString FieldType = "string"
	TypeNumber FieldType = "number"
	TypeBool   FieldType = "boolean"
)

type RouteContract struct {
	Method         string
	Path           string
	RequiredFields map[string]FieldType
}
