package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime"
	"slices"
	"strings"
	"syscall"

	"github.com/roachadam/mimicry/internal/harness/internal/dist"
)

// installed is one browser -install fetched, or why it could not; a
// line of its JSON output, which cmd/refresh decodes.
type installed struct {
	Name string `json:"name"`
	// Want is what was asked for: "" the newest stable, a major or an
	// exact version.
	Want string `json:"want,omitempty"`
	// Version is the fetched build's, App the path -app takes for it.
	Version string `json:"version,omitempty"`
	App     string `json:"app,omitempty"`
	Error   string `json:"error,omitempty"`
}

// installBrowsers fetches each of list's browser[@version] for this OS
// into dir (internal/dist) and prints the results as a JSON array: a
// browser that cannot be fetched gets its error there, so the others are
// still fetched. Progress goes to standard error.
func installBrowsers(list, dir string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	c := dist.New()

	var out []installed

	for spec := range strings.SplitSeq(list, ",") {
		name, want, _ := strings.Cut(spec, "@")
		if !slices.Contains(dist.Browsers(), name) {
			return fmt.Errorf("-install %q: %s is not one of %s", spec, name, strings.Join(dist.Browsers(), ", "))
		}

		in := installed{
			Name: name,
			Want: want,
		}

		r, err := c.Resolve(ctx, name, runtime.GOOS, want)
		if err == nil {
			log.Printf("%s: %s %s from %s", spec, name, r.Version, r.URL)

			in.Version = r.Version
			in.App, err = c.Install(ctx, r, dir, log.Printf)
		}

		if err != nil {
			in.Error = err.Error()
			log.Printf("%s: %v", spec, err)
		}

		out = append(out, in)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")

	return enc.Encode(out)
}
