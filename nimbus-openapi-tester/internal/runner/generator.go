package runner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math/rand"
	"mime/multipart"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
)

// BuildExampleBody handles both application/json and multipart/form-data and formats date-time strings
func BuildExampleBody(requestBodyRef *openapi3.RequestBodyRef) ([]byte, string, error) {
	if requestBodyRef == nil || requestBodyRef.Value == nil {
		return nil, "", nil
	}

	content := requestBodyRef.Value.Content

	// Try application/json first
	media := content.Get("application/json")
	if media != nil && media.Schema != nil && media.Schema.Value != nil {
		schema := media.Schema.Value

		if media.Example != nil {
			b, err := json.Marshal(media.Example)
			return b, "application/json", err
		}
		if schema.Example != nil {
			b, err := json.Marshal(schema.Example)
			return b, "application/json", err
		}

		if containsType(schema.Type, "object") && schema.Properties != nil {
			obj := make(map[string]interface{})
			for name, propRef := range schema.Properties {
				if propRef.Value == nil {
					continue
				}
				prop := propRef.Value

				if len(prop.Enum) > 0 {
					obj[name] = prop.Enum[0]
					continue
				}

				switch {
				case containsType(prop.Type, "string"):
					if prop.Format == "date-time" {
						obj[name] = "2025-06-25T00:00:00Z"
					} else if strings.Contains(strings.ToLower(name), "email") {
						obj[name] = fmt.Sprintf("%s_%s@example.com", name, generateRandomSuffix())
					} else if strings.Contains(strings.ToLower(name), "key") || strings.Contains(strings.ToLower(name), "name") || strings.Contains(strings.ToLower(name), "uri") {
						obj[name] = fmt.Sprintf("%s_%s", name, generateRandomSuffix())
					} else {
						obj[name] = fmt.Sprintf("%s_%s", name, generateRandomSuffix())
					}
				case containsType(prop.Type, "integer"):
					obj[name] = 1000 + rand.Intn(9000)
				case containsType(prop.Type, "boolean"):
					obj[name] = rand.Intn(2) == 1
				case containsType(prop.Type, "array"):
					obj[name] = []interface{}{}
				case containsType(prop.Type, "number"):
					obj[name] = rand.Float64() * 100
				default:
					obj[name] = nil
				}
			}
			b, err := json.Marshal(obj)
			return b, "application/json", err
		}
	}

	// Fallback: Try multipart/form-data
	media = content.Get("multipart/form-data")
	if media != nil && media.Schema != nil && media.Schema.Value != nil {
		schema := media.Schema.Value
		var b bytes.Buffer
		w := multipart.NewWriter(&b)
		for name := range schema.Properties {
			_ = w.WriteField(name, fmt.Sprintf("%s_%s", name, generateRandomSuffix()))
		}
		w.Close()
		return b.Bytes(), w.FormDataContentType(), nil
	}

	return nil, "", fmt.Errorf("unable to generate example body from schema")
}

func containsType(t *openapi3.Types, target string) bool {
	if t == nil {
		return false
	}
	for _, typ := range *t {
		if typ == target {
			return true
		}
	}
	return false
}

// substitutePathParams replaces {param} with dummy values based on param type
func substitutePathParams(path string, operation *openapi3.Operation, pathItem *openapi3.PathItem) string {
	re := regexp.MustCompile(`\{([^}]+)\}`)
	return re.ReplaceAllStringFunc(path, func(param string) string {
		name := strings.Trim(param, "{}")

		for _, p := range operation.Parameters {
			if p.Value != nil && p.Value.Name == name && p.Value.In == "path" {
				return dummyValueForParam(p.Value.Schema)
			}
		}
		for _, p := range pathItem.Parameters {
			if p.Value != nil && p.Value.Name == name && p.Value.In == "path" {
				return dummyValueForParam(p.Value.Schema)
			}
		}
		return generateFallbackFromParamName(name)
	})
}

func generateFallbackFromParamName(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "id"):
		return "123"
	case strings.Contains(lower, "name"):
		return fmt.Sprintf("%s_example", name)
	default:
		return "fallback"
	}
}

func dummyValueForParam(schemaRef *openapi3.SchemaRef) string {
	if schemaRef == nil || schemaRef.Value == nil {
		return "123"
	}
	typ := schemaRef.Value.Type
	if typ != nil {
		for _, t := range *typ {
			switch t {
			case "integer", "number":
				return "123"
			case "string":
				return "example"
			}
		}
	}
	return "123"
}

// createObject posts an object and returns its ID
func createObject(url string, client *http.Client, body []byte, contentType string) string {
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("❌ Failed to POST object: %v\n", err)
		return ""
	}
	defer resp.Body.Close()
	respBody, _ := ioutil.ReadAll(resp.Body)
	var result map[string]interface{}
	_ = json.Unmarshal(respBody, &result)
	if id, ok := result["id"]; ok {
		return fmt.Sprintf("%v", id)
	}
	return ""
}

// injectCreateIfNeeded checks for GET/PUT/DELETE and tries to POST an object before testing
func injectCreateIfNeeded(method string, path string, operation *openapi3.Operation, baseURL string, client *http.Client) string {
	if strings.Contains(path, "/task/") || strings.Contains(path, "/users/") || strings.Contains(path, "/queue/") || strings.Contains(path, "/file/") || strings.Contains(path, "/caches/") || strings.Contains(path, "/fileserve/") {
		parts := strings.Split(path, "/")
		if len(parts) > 3 {
			createPath := "/api/v1/" + parts[3]
			body, ct, _ := BuildExampleBody(operation.RequestBody)
			return createObject(baseURL+createPath, client, body, ct)
		}
	}
	return ""
}

func generateRandomSuffix() string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	var seededRand = rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]byte, 6)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}
