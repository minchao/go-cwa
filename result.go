package cwa

// Result represents the metadata section returned by CWA datastore endpoints.
type Result struct {
	ResourceID *string  `json:"resource_id,omitempty"`
	Fields     []Fields `json:"fields"`
}

// Fields describes a single field in Result.Fields.
type Fields struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}
