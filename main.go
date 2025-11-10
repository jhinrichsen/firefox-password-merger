package main

import (
	"flag"
	"fmt"
	"os"
)

var (
	version = "0.1.0"
	commit  = "unknown"
)

type Config struct {
	Apply      bool
	Quiet      bool
	DebugLevel int
	Sort       bool
}

func main() {
	var cfg Config
	var debugCount int

	flag.BoolVar(&cfg.Apply, "f", false, "Apply changes to passwords.csv")
	flag.BoolVar(&cfg.Quiet, "q", false, "Quiet mode (only errors/warnings)")
	flag.IntVar(&debugCount, "d", 1, "Debug level: 0=quiet, 1=summary, 2=verbose")
	flag.BoolVar(&cfg.Sort, "sort", false, "Sort output by URL and username")

	// Support -d, -dd, -ddd syntax
	origArgs := os.Args[1:]
	for i, arg := range origArgs {
		if arg == "-d" {
			origArgs[i] = "-d=1"
		} else if arg == "-dd" {
			origArgs[i] = "-d=2"
		} else if arg == "-ddd" {
			origArgs[i] = "-d=3"
		}
	}
	os.Args = append([]string{os.Args[0]}, origArgs...)

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Firefox Password Merger (fpm) v%s (%s)\n\n", version, commit)
		fmt.Fprintf(os.Stderr, "Usage: fpm [options] <passwords.csv> <export.csv>\n\n")
		fmt.Fprintf(os.Stderr, "Merges Firefox password exports. passwords.csv is the git-tracked base.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		fmt.Fprintf(os.Stderr, "  -f        Apply changes to passwords.csv (default: dry-run)\n")
		fmt.Fprintf(os.Stderr, "  -q        Quiet mode (same as -d=0, only errors/warnings)\n")
		fmt.Fprintf(os.Stderr, "  -d        Debug level 1 (default): summary + important changes\n")
		fmt.Fprintf(os.Stderr, "  -dd       Debug level 2: show all changes including metadata\n")
		fmt.Fprintf(os.Stderr, "  -sort     Sort output by URL and username (easier manual review)\n")
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  fpm passwords.csv export.csv       # Dry-run with summary\n")
		fmt.Fprintf(os.Stderr, "  fpm -f passwords.csv export.csv    # Apply changes\n")
		fmt.Fprintf(os.Stderr, "  fpm -dd passwords.csv export.csv   # Show everything\n")
		fmt.Fprintf(os.Stderr, "  fpm -q -f passwords.csv export.csv # Apply quietly\n")
		fmt.Fprintf(os.Stderr, "  fpm -f -sort passwords.csv export.csv # Apply and sort output\n")
	}

	flag.Parse()

	if cfg.Quiet {
		debugCount = 0
	}
	cfg.DebugLevel = debugCount

	args := flag.Args()
	if len(args) != 2 {
		flag.Usage()
		os.Exit(1)
	}

	passwordsPath := args[0]
	exportPath := args[1]

	if err := run(passwordsPath, exportPath, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(passwordsPath, exportPath string, cfg Config) error {
	// Load files
	base, err := LoadCredentialFile(passwordsPath)
	if err != nil {
		return fmt.Errorf("loading passwords.csv: %w", err)
	}

	export, err := LoadCredentialFile(exportPath)
	if err != nil {
		return fmt.Errorf("loading export.csv: %w", err)
	}

	// Get git info
	gitInfo, err := GetGitInfo(passwordsPath)
	if err != nil {
		if cfg.DebugLevel > 0 {
			fmt.Fprintf(os.Stderr, "Warning: Could not read git history: %v\n", err)
		}
	}

	// Perform merge
	merger := NewMerger(cfg, gitInfo)
	result := merger.Merge(base, export)

	// Display results
	DisplayResult(result, cfg)

	// Handle ambiguous cases
	if len(result.Ambiguous) > 0 && cfg.Apply {
		if err := HandleAmbiguous(result); err != nil {
			return err
		}
	}

	if !cfg.Apply {
		if cfg.DebugLevel > 0 {
			fmt.Println(QuietStyle.Render("\n[DRY-RUN] No changes applied. Use -f to apply."))
		}
		return nil
	}

	// Apply changes
	if err := SaveCredentialFile(passwordsPath, result.Merged, cfg); err != nil {
		return fmt.Errorf("saving merged file: %w", err)
	}

	if cfg.DebugLevel > 0 {
		fmt.Println(SuccessStyle.Render("\n✓ Changes applied successfully!"))
	}

	return nil
}
