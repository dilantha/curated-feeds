package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"github.com/dilantha/curated-feeds/internal/feeds"
	"go.yaml.in/yaml/v3"
)

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: feeds import <file.opml> | build [--check] | bundle --version vMAJOR.MINOR.PATCH --output file.zip | check [--json]")
	}
	switch args[0] {
	case "import":
		if len(args) != 2 {
			return fmt.Errorf("usage: feeds import <file.opml>")
		}
		f, e := os.Open(args[1])
		if e != nil {
			return e
		}
		defer f.Close()
		t, e := feeds.Import(f)
		if e != nil {
			return e
		}
		enc := yaml.NewEncoder(os.Stdout)
		enc.SetIndent(2)
		defer enc.Close()
		return enc.Encode(t)
	case "build":
		fs := flag.NewFlagSet("build", flag.ContinueOnError)
		check := fs.Bool("check", false, "validate without writing")
		if e := fs.Parse(args[1:]); e != nil {
			return e
		}
		if fs.NArg() > 0 {
			return fmt.Errorf("unexpected argument")
		}
		return feeds.Build(".", *check)
	case "bundle":
		fs := flag.NewFlagSet("bundle", flag.ContinueOnError)
		version := fs.String("version", "", "release version (vMAJOR.MINOR.PATCH)")
		output := fs.String("output", "curated-feeds.zip", "output ZIP path")
		if e := fs.Parse(args[1:]); e != nil {
			return e
		}
		if fs.NArg() > 0 {
			return fmt.Errorf("unexpected argument")
		}
		return feeds.Bundle(".", *version, *output)
	case "check":
		fs := flag.NewFlagSet("check", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "emit JSON")
		if e := fs.Parse(args[1:]); e != nil {
			return e
		}
		if fs.NArg() > 0 {
			return fmt.Errorf("unexpected argument")
		}
		_, topics, e := feeds.Load(".")
		if e != nil {
			return e
		}
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
		defer cancel()
		results := feeds.Check(ctx, topics)
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(results)
		}
		for _, h := range results {
			fmt.Printf("%-10s %s\n  %s\n", h.Status, h.Title, h.URL)
			if h.LastPost != "" {
				fmt.Printf("  Last post: %s\n", h.LastPost)
			}
			if h.Redirected {
				fmt.Printf("  Redirect: %s\n", h.FinalURL)
			}
			if h.Detail != "" {
				fmt.Printf("  %s\n", h.Detail)
			}
		}
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}
func main() {
	if e := run(os.Args[1:]); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
