package provider

// ActionSpecOperation describes one entry in actionSpecs for parity testing.
type ActionSpecOperation struct {
	Action            string
	Method            string
	Path              string
	RequiresEmptyArgs bool
}

// ExportActionSpecOperations returns every action defined in actionSpecs.
func ExportActionSpecOperations() []ActionSpecOperation {
	out := make([]ActionSpecOperation, 0, len(actionSpecs))
	for action, spec := range actionSpecs {
		_, err := spec.bodyBuilder(nil, "")
		out = append(out, ActionSpecOperation{
			Action:            action,
			Method:            spec.method,
			Path:              spec.path,
			RequiresEmptyArgs: err != nil,
		})
	}
	return out
}
