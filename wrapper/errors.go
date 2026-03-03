package wrapper

type ErrorResponse struct {
	Status  int
	Message string
}

var errorRegistry = map[error]ErrorResponse{}

// RegisterErrors adds service-specific error→HTTP mappings to the global registry.
// Call this once at startup (e.g. in main.go or init).
func RegisterErrors(mappings map[error]ErrorResponse) {
	for err, resp := range mappings {
		errorRegistry[err] = resp
	}
}
