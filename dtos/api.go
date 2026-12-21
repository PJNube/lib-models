package dtos

import "encoding/json"

// Example 1:
// {
//  "status": "error",
//  "code": 404,
//  "message": "User not found.",
//  "errors": [
//    { "field": "id", "message": "No user exists with the provided ID." }
//  ]
// }

// Example 2:
// {
//  "status": "success",
//  "code": 200,
//  "message": "Fetched data successfully.",
//  "data": [ /* Items */ ],
//  "meta": {
//    "page": 1,
//    "total_pages": 5,
//    "total_items": 100
//  },
//  "errors": null
// }

// APIResponse represents the structure of an API response
type APIResponse struct {
	Status     string      `json:"status"`               // success or error
	Code       int         `json:"code"`                 // HTTP status code
	ErrCode    string      `json:"errCode,omitempty"`    // error code
	Message    *string     `json:"message,omitempty"`    // Descriptive message
	Data       any         `json:"data,omitempty"`       // Response data (any type)
	Errors     []APIError  `json:"errors,omitempty"`     // List of errors, optional
	Meta       any         `json:"meta,omitempty"`       // Metadata, optional
	Pagination *Pagination `json:"pagination,omitempty"` // Pagination details, optiona w

	// Keys ce-nats (CE-Ext-Nats) puts beside data. They are kept as raw JSON so a
	// proxy that decodes a reply into APIResponse and encodes it again passes them
	// on unchanged.
	ActionResults         json.RawMessage `json:"actionResults,omitempty"`         // results of the actions a patch called
	Notices               json.RawMessage `json:"notices,omitempty"`               // notices about a write, e.g. LOOPBACK_MOVED
	UserAccessUnavailable json.RawMessage `json:"userAccessUnavailable,omitempty"` // true when no access policy was readable
}

type Pagination struct {
	Page     int   `json:"page"`
	PageSize int   `json:"pageSize"`
	Total    int64 `json:"total"`
}

// APIError represents an individual error in the response
type APIError struct {
	Field   string `json:"field"`   // Field associated with the error (e.g., "id")
	Message string `json:"message"` // Error message
	// Path locates the failed item in the request, e.g. ["nodes", 1] (ce-nats bulk errors).
	Path []any `json:"path,omitempty"`
	// ErrorCode says what kind of failure it was, e.g. "PLACEMENT_REFUSED". Empty when ce-nats gives none.
	ErrorCode string `json:"errorCode,omitempty"`
}
