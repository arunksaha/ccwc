package wc

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

// A custom io.Reader that simulates an error after a successful read.
type errorReader struct {
	data string
	read bool
}

func (er *errorReader) Read(p []byte) (n int, err error) {
	if er.read {
		return 0, errors.New("simulated read error")
	}
	n = copy(p, er.data)
	er.read = true
	return n, nil
}

// TestCountAll covers various inputs to ensure accurate character, word, and line counts.
func TestCountAll(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		expectChars  int
		expectWords  int
		expectLines  int
		expectError  bool
	}{
		// 1. Basic Functionality
		{"Empty Input", "", 0, 0, 0, false},
		{"Single Word", "hello", 5, 1, 0, false},
		{"Basic Sentence", "Hello world.", 12, 2, 0, false},
		{"Single Line Feed", "one\n", 4, 1, 1, false},
		{"Multiple Lines", "line 1\nline 2\nline 3", 20, 6, 2, false},
		
		// 2. Whitespace and Word Boundary Edge Cases
		{"Leading Trailing Space", " first word ", 12, 2, 0, false},
		{"Multiple Spaces", "a   b", 5, 2, 0, false},
		{"Tabs", "tab\tseparated", 13, 2, 0, false},
		{"Mixed Whitespace", "1 \t 2 \n 3", 9, 3, 1, false},
		{"Only Whitespace", " \t \n \n", 6, 0, 2, false},
		
		// 3. Newline Variants
		{"CRLF", "a\r\nb", 4, 2, 1, false}, // \r is not a word separator, so it's treated as part of the line.
		{"CRLF Separate", "a\r\nb\r\n", 6, 2, 2, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use strings.NewReader as the io.Reader
			r := strings.NewReader(tt.input)
			result, err := countAll(r)

			if tt.expectError {
				if err == nil {
					t.Fatalf("Expected error, but got nil")
				}
				return // Error successfully caught
			}
			
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result.Chars != tt.expectChars {
				t.Errorf("Expected Chars %d, got %d", tt.expectChars, result.Chars)
			}
			if result.Words != tt.expectWords {
				t.Errorf("Expected Words %d, got %d", tt.expectWords, result.Words)
			}
			if result.Lines != tt.expectLines {
				t.Errorf("Expected Lines %d, got %d", tt.expectLines, result.Lines)
			}
		})
	}

	t.Run("Simulated Error", func(t *testing.T) {
		er := &errorReader{data: "some data"}
		_, err := countAll(er)
		if err == nil {
			t.Errorf("Expected an error from errorReader, but got nil")
		}
	})
}

// TestWc verifies the top-level Wc function, including file I/O and output formatting.
func TestWc(t *testing.T) {
	// Create a temporary test file
	content := "This is a test.\nThis is line two.\n"
	filename := "test_wc_input.txt"
    var cfg Config
    cfg.File = filename
	err := os.WriteFile(filename, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create temporary file: %v", err)
	}
	defer os.Remove(filename)
	
	// Create an io.Writer (bytes.Buffer) to capture the output
	var output bytes.Buffer

	// Expected results (calculated manually: 34 chars, 8 words, 2 lines)
	expectedOutput := fmt.Sprintf("%7d %7d %7d %s\n", 2, 8, 34, filename)

	// 1. Test Successful Count
	t.Run("Success", func(t *testing.T) {
		Wc(cfg, &output)
		if output.String() != expectedOutput {
			t.Errorf("Wc output mismatch.\nExpected: %q\nGot:      %q", expectedOutput, output.String())
		}
	})

	// 2. Test File Not Found Error Handling
	t.Run("File Not Found", func(t *testing.T) {
		output.Reset() // Clear buffer for new test
		badFilename := "non_existent_file.txt"
        var cfg Config
        cfg.File = badFilename
		Wc(cfg, &output)
		expectedErrorPrefix := fmt.Sprintf("Error opening %s", badFilename)
		
		if !strings.Contains(output.String(), expectedErrorPrefix) {
			t.Errorf("Wc failed to report file open error.\nExpected prefix: %q\nGot: %q", expectedErrorPrefix, output.String())
		}
	})
}

// TestWriteResult verifies the exact formatting required for the output.
func TestWriteResult(t *testing.T) {
	result := WcResult{Lines: 123, Words: 456, Chars: 789}
	filename := "testfile.txt"
    var cfg Config
    cfg.File = filename
	var output bytes.Buffer

	expected := fmt.Sprintf("%7d %7d %7d %s\n", 123, 456, 789, filename)

	// Use an unexported version of the function if necessary, assuming it was exported for testing
	writeResult(&output, result, cfg) // Assuming capitalized WriteResult for export, or using reflection/package access

	if output.String() != expected {
		t.Errorf("WriteResult output mismatch.\nExpected: %q\nGot:      %q", expected, output.String())
	}
}


