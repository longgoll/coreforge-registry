//go:build ignore
// +build ignore

// build_manifest.go — Merges registry.json + components/*.json into manifest.json
//
// Usage:
//   go run build_manifest.go
//
// This script reads:
//   - registry.json (languages, foundations, schemaVersion, version)
//   - components/<name>.json (individual component metadata)
//   - schemas/<name>.json (individual schema metadata) — future
//   - blueprints/<name>.json (individual blueprint metadata) — future
//
// And writes:
//   - manifest.json (single merged file for CLI consumption)
//
// This way, each component is maintained in its own small JSON file,
// but the CLI still reads a single manifest.json as before.

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	fmt.Println("🔨 Building manifest.json from registry.json + components/*.json ...")

	// Step 1: Read registry.json (core: languages, foundations)
	registryData, err := os.ReadFile("registry.json")
	if err != nil {
		log.Fatalf("❌ Failed to read registry.json: %v", err)
	}

	var manifest map[string]interface{}
	if err := json.Unmarshal(registryData, &manifest); err != nil {
		log.Fatalf("❌ Failed to parse registry.json: %v", err)
	}

	// Step 2: Read all components/*.json
	components, count := loadJSONDir("components", "*.json")
	manifest["components"] = components
	fmt.Printf("  ✓ Loaded %d components\n", count)

	// Step 3: Read all schemas/*.json (if directory exists)
	schemas, schemaCount := loadJSONDir("schemas", "*.json")
	if schemas == nil {
		schemas = make(map[string]interface{})
	}
	manifest["schemas"] = schemas
	if schemaCount > 0 {
		fmt.Printf("  ✓ Loaded %d schemas\n", schemaCount)
	}

	// Step 4: Read all blueprints/*.json (if directory exists)
	blueprints, bpCount := loadJSONDir("blueprints", "*.json")
	if blueprints == nil {
		blueprints = make(map[string]interface{})
	}
	manifest["blueprints"] = blueprints
	if bpCount > 0 {
		fmt.Printf("  ✓ Loaded %d blueprints\n", bpCount)
	}

	// Step 5: Write merged manifest.json
	output, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		log.Fatalf("❌ Failed to marshal manifest: %v", err)
	}

	if err := os.WriteFile("manifest.json", output, 0644); err != nil {
		log.Fatalf("❌ Failed to write manifest.json: %v", err)
	}

	totalItems := count + schemaCount + bpCount
	fmt.Printf("\n✅ manifest.json generated successfully!\n")
	fmt.Printf("   %d components + %d schemas + %d blueprints = %d total items\n",
		count, schemaCount, bpCount, totalItems)
	fmt.Printf("   File size: %s\n", formatSize(len(output)))
}

// loadJSONDir reads all *.json files from a directory and returns them as a map.
// The filename (without .json) becomes the key.
func loadJSONDir(dir, pattern string) (map[string]interface{}, int) {
	result := make(map[string]interface{})

	matches, err := filepath.Glob(filepath.Join(dir, pattern))
	if err != nil || len(matches) == 0 {
		return nil, 0
	}

	count := 0
	for _, path := range matches {
		data, err := os.ReadFile(path)
		if err != nil {
			log.Printf("  ⚠ Skipping %s: %v", path, err)
			continue
		}

		var item interface{}
		if err := json.Unmarshal(data, &item); err != nil {
			log.Printf("  ⚠ Invalid JSON in %s: %v", path, err)
			continue
		}

		// Use filename without extension as key
		name := strings.TrimSuffix(filepath.Base(path), ".json")
		result[name] = item
		count++
	}

	return result, count
}

func formatSize(bytes int) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d bytes", bytes)
	}
	return fmt.Sprintf("%.1f KB", float64(bytes)/1024)
}
