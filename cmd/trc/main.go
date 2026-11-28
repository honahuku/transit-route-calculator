// Command trc downloads and searches transit data.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/honahuku/transit-route-calculator/internal/feed"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		_, err := fmt.Fprintln(out, "Usage: trc <setup|update> [--data-dir directory]")
		return err
	}
	if args[0] != "setup" && args[0] != "update" {
		return fmt.Errorf("unknown command %q", args[0])
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(out)
	dir := flags.String("data-dir", filepath.Join(base, "trc"), "GTFS data directory")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flags.Args())
	}
	client := &http.Client{Timeout: 2 * time.Minute}
	if err := feed.Update(context.Background(), client, *dir, feed.OfficialSources); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "GTFS data saved to %s\n", *dir)
	return err
}
