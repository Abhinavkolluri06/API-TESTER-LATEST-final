package runner

import (
	"encoding/json"
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
)

// ValidateResponse checks the response body against the OpenAPI schema
func ValidateResponse(operation *openapi3.Operation, statusCode int, responseBody []byte) error {
	statusStr := fmt.Sprintf("%d", statusCode)

	responses := operation.Responses.Map()

	responseRef, ok := responses[statusStr]
	if !ok {
		responseRef, ok = responses["default"]
		if !ok {
			return fmt.Errorf("no matching response schema for status %s", statusStr)
		}
	}

	if responseRef == nil || responseRef.Value == nil {
		return fmt.Errorf("response schema is empty for status %s", statusStr)
	}

	content := responseRef.Value.Content.Get("application/json")
	if content == nil || content.Schema == nil {
		return nil
	}

	var data interface{}
	if err := json.Unmarshal(responseBody, &data); err != nil {
		return fmt.Errorf("invalid JSON: %v", err)
	}

	if err := content.Schema.Value.VisitJSON(data); err != nil {
		return fmt.Errorf("response does not match schema: %v", err)
	}

	return nil
}

//end of the code
