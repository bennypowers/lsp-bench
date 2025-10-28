/*
Copyright © 2025 Benny Powers <web@bennypowers.com>

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program. If not, see <http://www.gnu.org/licenses/>.
*/

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Position represents a line/character position in a document
type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

// TestFile defines a file and test positions for benchmarking
type TestFile struct {
	Path      string              `json:"path"` // Relative to projectDir
	Positions map[string]Position `json:"positions"`
}

// BenchmarkConfig holds the configuration for benchmark runs
type BenchmarkConfig struct {
	ProjectDir string     `json:"projectDir"`
	TestFiles  []TestFile `json:"testFiles"`
}

// TestDocument represents a resolved document ready for benchmarking
type TestDocument struct {
	URI        string
	LanguageID string
	Content    string
	Positions  map[string]Position
}

// LoadConfig loads a benchmark configuration from a JSON file
func LoadConfig(path string) (*BenchmarkConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config BenchmarkConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config JSON: %w", err)
	}

	// Validate config
	if config.ProjectDir == "" {
		return nil, fmt.Errorf("projectDir is required")
	}

	if len(config.TestFiles) == 0 {
		return nil, fmt.Errorf("config must have at least one test file")
	}

	// Expand projectDir if it contains ~
	if strings.HasPrefix(config.ProjectDir, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", err)
		}
		config.ProjectDir = filepath.Join(home, config.ProjectDir[2:])
	}

	// Make projectDir absolute
	absDir, err := filepath.Abs(config.ProjectDir)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve projectDir: %w", err)
	}
	config.ProjectDir = absDir

	// Verify projectDir exists
	if stat, err := os.Stat(config.ProjectDir); err != nil {
		return nil, fmt.Errorf("projectDir does not exist: %w", err)
	} else if !stat.IsDir() {
		return nil, fmt.Errorf("projectDir is not a directory: %s", config.ProjectDir)
	}

	// Validate test files
	for i, testFile := range config.TestFiles {
		if testFile.Path == "" {
			return nil, fmt.Errorf("testFiles[%d]: path is required", i)
		}

		fullPath := filepath.Join(config.ProjectDir, testFile.Path)
		if _, err := os.Stat(fullPath); err != nil {
			return nil, fmt.Errorf("testFiles[%d]: file does not exist: %s", i, testFile.Path)
		}
	}

	return &config, nil
}

// ResolveDocuments converts the config into ready-to-use test documents
func (c *BenchmarkConfig) ResolveDocuments() ([]TestDocument, error) {
	var docs []TestDocument

	for i, testFile := range c.TestFiles {
		fullPath := filepath.Join(c.ProjectDir, testFile.Path)

		// Read file content
		content, err := os.ReadFile(fullPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read testFiles[%d] at %s: %w", i, testFile.Path, err)
		}

		// Detect language ID from extension
		languageID := detectLanguageID(testFile.Path)

		// Convert to file:// URI
		uri := pathToURI(fullPath)

		docs = append(docs, TestDocument{
			URI:        uri,
			LanguageID: languageID,
			Content:    string(content),
			Positions:  testFile.Positions,
		})
	}

	return docs, nil
}

// detectLanguageID infers the LSP language ID from file extension
func detectLanguageID(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".js":
		return "javascript"
	case ".ts":
		return "typescript"
	case ".tsx":
		return "typescriptreact"
	case ".jsx":
		return "javascriptreact"
	case ".py":
		return "python"
	case ".go":
		return "go"
	case ".rs":
		return "rust"
	case ".java":
		return "java"
	case ".c":
		return "c"
	case ".cpp", ".cc", ".cxx":
		return "cpp"
	case ".cs":
		return "csharp"
	case ".html", ".htm":
		return "html"
	case ".css":
		return "css"
	case ".scss":
		return "scss"
	case ".less":
		return "less"
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "yaml"
	case ".xml":
		return "xml"
	case ".md", ".markdown":
		return "markdown"
	case ".sh", ".bash":
		return "shellscript"
	case ".rb":
		return "ruby"
	case ".php":
		return "php"
	case ".vue":
		return "vue"
	case ".svelte":
		return "svelte"
	default:
		return "plaintext"
	}
}

// pathToURI converts a file path to a file:// URI
func pathToURI(path string) string {
	// Ensure absolute path
	absPath, err := filepath.Abs(path)
	if err != nil {
		absPath = path
	}

	// Convert backslashes to forward slashes (Windows)
	absPath = filepath.ToSlash(absPath)

	// Ensure leading slash for file:// URI
	if !strings.HasPrefix(absPath, "/") {
		absPath = "/" + absPath
	}

	return "file://" + absPath
}
