package main

import (
	"fmt"
	"log"
	"os"

	"nimbus-openapi-tester/internal/loader"
	"nimbus-openapi-tester/internal/runner"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: nimbus-openapi-tester <spec.yaml>")
	}
	specPath := os.Args[1]

	spec, err := loader.LoadOpenAPISpec(specPath)
	if err != nil {
		log.Fatalf("Failed to load spec: %v", err)
	}

	fmt.Println("✅ OpenAPI Spec Loaded Successfully")
	fmt.Printf("Title: %s\n", spec.Info.Title)
	fmt.Printf("Version: %s\n", spec.Info.Version)

	if err := runner.RunTests(spec, "http://localhost:8080/api/v1"); err != nil {
		log.Fatalf("Runner error: %v", err)
	}
}
