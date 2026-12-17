package openapi

func StripUnknownQueryParams(incoming map[string]string, allowed []string) map[string]string {
	allowSet := make(map[string]struct{}, len(allowed))
	for _, k := range allowed {
		allowSet[k] = struct{}{}
	}
	sanitized := make(map[string]string)
	for k, v := range incoming {
		if _, ok := allowSet[k]; ok {
			sanitized[k] = v
		}
	}
	return sanitized
}
