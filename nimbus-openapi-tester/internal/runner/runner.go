package runner

import (
	"bytes"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// RunTests runs API calls for all paths + methods in OpenAPI spec
func RunTests(spec *openapi3.T, baseURL string) error {
	client := &http.Client{}

	for path, pathItem := range spec.Paths.Map() {
		for method, operation := range pathItem.Operations() {

			// Type-aware substitution of path parameters
			resolvedPath := substitutePathParams(path, operation, pathItem)

			// Inject auto-create logic for GET/PUT/DELETE paths
			resourceID := injectCreateIfNeeded(method, resolvedPath, operation, baseURL, client)
			if strings.Contains(resolvedPath, "{") && resourceID != "" {
				resolvedPath = strings.Replace(resolvedPath, "{id}", resourceID, 1)
			}

			url := baseURL + resolvedPath

			var body io.Reader = nil
			var payload []byte
			var contentType string
			var err error

			// Build example request body
			if operation.RequestBody != nil {
				payload, contentType, err = BuildExampleBody(operation.RequestBody)
				if err != nil {
					fmt.Printf("❌ Error building body for %s %s: %v\n", method, path, err)
					continue
				}
				if payload != nil {
					body = bytes.NewBuffer(payload)
				}
			}

			// Create HTTP request
			req, err := http.NewRequest(strings.ToUpper(method), url, body)
			if err != nil {
				fmt.Printf("❌ Failed to create request for %s %s: %v\n", method, path, err)
				continue
			}
			if contentType != "" {
				req.Header.Set("Content-Type", contentType)
			}

			// Log outgoing request
			fmt.Printf("\n🔗 Request: %s %s\n", strings.ToUpper(method), url)
			if payload != nil {
				fmt.Printf("📦 Body: %s\n", string(payload))
			}

			// Send request
			resp, err := client.Do(req)
			if err != nil {
				fmt.Printf("❌ Request failed: %v\n", err)
				continue
			}
			defer resp.Body.Close()

			respBody, _ := ioutil.ReadAll(resp.Body)
			fmt.Printf("✅ Response [%d]: %s\n", resp.StatusCode, string(respBody))

			// Validate response against schema
			if err := ValidateResponse(operation, resp.StatusCode, respBody); err != nil {
				fmt.Printf("⚠️  Validation failed: %v\n", err)
			} else {
				fmt.Println("✅ Schema validated successfully")
			}
		}
	}
	return nil
}
