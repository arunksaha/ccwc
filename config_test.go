package wc

import (
    "bytes"
    "strings"
    "testing"
)

// Helper function to run ParseArgs with a set of arguments and check results.
func runParseArgs(t *testing.T, args []string, expectedConfig Config, expectErr bool, expectStderr string) {
    t.Helper()

    var cfg Config
    var stderr bytes.Buffer

    err := ParseArgs(&cfg, args, &stderr)

    // --- 1. Check Error Status ---
    if expectErr {
        if err == nil {
            t.Fatalf("ParseArgs(%v) expected an error, but got nil", args)
        }
    } else {
        if err != nil {
            t.Fatalf("ParseArgs(%v) returned unexpected error: %v", args, err)
        }
    }

    // If we expected an error, we are done with config checking.
    if expectErr {
        return
    }

    // --- 2. Check Config Values (only if no error was expected) ---
    if cfg.Chars != expectedConfig.Chars {
        t.Errorf("Chars: expected %t, got %t", expectedConfig.Chars, cfg.Chars)
    }
    if cfg.Words != expectedConfig.Words {
        t.Errorf("Words: expected %t, got %t", expectedConfig.Words, cfg.Words)
    }
    if cfg.Lines != expectedConfig.Lines {
        t.Errorf("Lines: expected %t, got %t", expectedConfig.Lines, cfg.Lines)
    }
    if cfg.File != expectedConfig.File {
        t.Errorf("File: args = %s: expected %s, got %s (%v)", args, expectedConfig.File, cfg.File, cfg)
    }

    // --- 3. Check Stderr Output ---
    if expectStderr != "" {
        if !strings.Contains(stderr.String(), expectStderr) {
            t.Errorf("Stderr output missing expected substring.\nExpected to contain: %q\nActual output: %q", expectStderr, stderr.String())
        }
    } else {
        // Ensures no unexpected warning/usage text was printed to stderr.
        if stderr.Len() > 0 {
            t.Errorf("Stderr output expected to be empty, but got: %q", stderr.String())
        }
    }
}

func TestParseArgs(t *testing.T) {
    // --- Test Case 1: No arguments provided (Default to StdinName) ---
    t.Run("NoArgsDefaultsToStdin", func(t *testing.T) {
        runParseArgs(t,
            []string{},
            Config{File: StdinName}, // Expected: File is StdinName, all bools false
            false, // Expect no error
            "")    // Expect empty stderr
    })

    // --- Test Case 2: Only StdinName provided explicitly as a file ---
    t.Run("ExplicitStdinFile", func(t *testing.T) {
        runParseArgs(t,
            []string{StdinName},
            Config{File: StdinName},
            false,
            "")
    })

    // --- Test Case 3: Only a filename provided ---
    filename := "testfile.txt"
    t.Run("SingleFile", func(t *testing.T) {
        runParseArgs(t,
            []string{filename},
            Config{File: filename},
            false,
            "")
    })

    // --- Test Case 4: All flags set + filename ---
    t.Run("AllFlagsAndFile", func(t *testing.T) {
        runParseArgs(t,
            []string{"-c", "-w", "-l", filename},
            Config{Chars: true, Words: true, Lines: true, File: filename},
            false,
            "")
    })

    // --- Test Case 5: Mixed short flags + filename ---
    t.Run("MixedFlagsAndFile", func(t *testing.T) {
        runParseArgs(t,
            []string{"-c", "-l", filename},
            Config{Chars: true, Lines: true, File: filename},
            false,
            "")
    })

    // --- Test Case 6: Only boolean flags (no filename, should default to StdinName) ---
    t.Run("OnlyBoolFlagsDefaultsToStdin", func(t *testing.T) {
        runParseArgs(t,
            []string{"-w", "-l"},
            Config{Words: true, Lines: true, File: StdinName},
            false,
            "")
    })

    // --- Test Case 7: Too many positional arguments (files) ---
    t.Run("TooManyFiles", func(t *testing.T) {
        args := []string{"file1.txt", "file2.txt", "file3.txt"}
        expectedWarning := "warning: processing only the first file: file1.txt"
        runParseArgs(t,
            args,
            Config{File: "file1.txt"},
            false,
            expectedWarning) // Check for warning output
    })

    // --- Test Case 8: Invalid flag (should cause flag.Parse error) ---
    t.Run("InvalidFlagError", func(t *testing.T) {
        // When flag.NewFlagSet uses flag.ContinueOnError, it returns an error on unknown flags.
        args := []string{"-x"} 
        var cfg Config
        var stderr bytes.Buffer
        
        err := ParseArgs(&cfg, args, &stderr)

        // Check for the error return value
        if err == nil {
            t.Fatal("ParseArgs with unknown flag expected an error, but got nil")
        }
        
        // Check that the error message (including flag usage) was printed to stderr
        if !strings.Contains(stderr.String(), "flag provided but not defined: -x") {
            t.Errorf("Expected flag error message in stderr, got: %q", stderr.String())
        }
    })
}

