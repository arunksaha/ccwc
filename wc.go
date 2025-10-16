package wc

import (
    "bufio"
    "io"
    "os"
    "fmt"
    "strings"
)

// WcResult models the result of Unix 'wc' to count the
// number of characters, Words, and Lines.
type WcResult struct {
    Chars int
    Words int
    Lines int
}

// isNewline returns true if the byte b is a new line.
func isNewline(b byte) bool {
    return b == '\n'
}

// isWhitespace returns true if the byte b is white space.
func isWhitespace(b byte) bool {
    return b == ' ' || b == '\t'
}

// getInputReader decides whether to read from standard input or a named file.
// It returns the io.Reader and a cleanup function to be called later via defer.
func getInputReader(filename string, w io.Writer) (io.Reader, func(), error) {
    if filename == StdinName {
        return os.Stdin, func() {}, nil
    }

    f, err := os.Open(filename)
    if err != nil {
        errMesg := fmt.Sprintf("Error opening %s for reading: %v\n", filename, err)
        w.Write([]byte(errMesg))
        return f, func() {}, err
    }
    return f, func() { f.Close() }, nil
}

// Wc reads the contents of filename and writes the result to w.
func Wc(cfg Config, w io.Writer) {
    f, cleanupFunc, _ := getInputReader(cfg.File, w)
    defer cleanupFunc()
    
    result, err := countAll(f)
    if err != nil {
        errMesg := fmt.Sprintf("Error while reading %s: %v\n", cfg.File, err)
        w.Write([]byte(errMesg))
        return
    }

    writeResult(w, result, cfg)
}

// countAll reads from r and returns the result using a single pass.
// This implementation counts bytes for 'Chars' but is efficient.
// For true Unicode character counting, this function would need a larger refactor
// to iterate over runes and use the 'unicode' package for IsSpace/IsPunctuation checks.
func countAll(r io.Reader) (result WcResult, err error) {
    var chars, words, lines int

    scanner := bufio.NewScanner(r)
    // We use ScanBytes as the following logic is based on byte comparisons.
    scanner.Split(bufio.ScanBytes)

    // Are we currently in the middle of a word?
    inWord := false

    for scanner.Scan() {
        ch := scanner.Bytes()[0]

        chars += 1

        if isNewline(ch) {
            lines += 1
            inWord = false
        } else if isWhitespace(ch) {
            inWord = false
        } else {
            // Current character is neither newline or whitespace.
            if !inWord {
                inWord = true
                words += 1
            }
        }
    }

    // Check if the scanner encountered any error, except io.EOF.
    if err := scanner.Err(); err != nil {
        return WcResult{}, err
    }

    result.Chars = chars
    result.Words = words
    result.Lines = lines
    return
}

// writeResult writes the 'result' for 'filename' in the output file 'w'.
func writeResult(w io.Writer, result WcResult, cfg Config) {

    var sb strings.Builder

    printAll := !cfg.Chars && !cfg.Words && !cfg.Lines

    if cfg.Lines || printAll {
        fmt.Fprintf(&sb, "%7d ", result.Lines)
    }
    if cfg.Words || printAll {
        fmt.Fprintf(&sb, "%7d ", result.Words)
    }
    if cfg.Chars || printAll {
        fmt.Fprintf(&sb, "%7d ", result.Chars)
    }
    if cfg.File != StdinName {
        fmt.Fprintf(&sb, "%s\n", cfg.File)
    }

    io.WriteString(w, sb.String())
}
