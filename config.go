package wc

import (
    "flag"
    "fmt"
    "io"
)

// config models different input options to [Wc].
type Config struct {
    Chars bool  // -c
    Words bool  // -w
    Lines bool  // -l
    File  string  // file to count
}

const StdinName = "-"

// parseArgs parse (command-line) args into cfg, parsing output is sent to stderr.
func ParseArgs(cfg *Config, args []string, stderr io.Writer) error {
    fs := flag.NewFlagSet("wc", flag.ContinueOnError)
    fs.SetOutput(stderr)

    fs.Usage = func() {
        fmt.Fprintf(fs.Output(), "usage: %s [options] filename\n", fs.Name())
        fmt.Fprintf(fs.Output(), "\nOptions:\n")
        fs.PrintDefaults()
    }

    fs.BoolVar(&cfg.Chars, "c", false, "Count chars")
    fs.BoolVar(&cfg.Words, "w", false, "Count words")
    fs.BoolVar(&cfg.Lines, "l", false, "Count lines")

    if err := fs.Parse(args); err != nil {
        return err
    }

    // Positional argument for filename.
    if fs.NArg() == 0 {
        cfg.File = StdinName
    } else if fs.NArg() == 1 {
        cfg.File = fs.Arg(0)
    } else if fs.NArg() > 1 {
        // Handle too many arguments gracefully
        fmt.Fprintf(stderr, "warning: processing only the first file: %s\n", fs.Arg(0))
        cfg.File = fs.Arg(0)
    }

    return nil
}

