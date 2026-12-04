// Package main.
//
// Command line entry point for last-fm-collage-generator.
package main

import (
	"context"
	"fmt"
	"natasha-audrey/lastfm-collage-generator/pkg/clients"
	"natasha-audrey/lastfm-collage-generator/pkg/flags"
	"natasha-audrey/lastfm-collage-generator/pkg/logging"
	"natasha-audrey/lastfm-collage-generator/pkg/server"
	"natasha-audrey/lastfm-collage-generator/pkg/workers"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
)

// version is the CLI release version, maintained by release-please.
const version = "v1.1.0" // x-release-please-version

func generateCollage(f *flags.Flags) error {
	return generateCollageContext(context.Background(), f)
}

func generateCollageContext(ctx context.Context, f *flags.Flags) error {
	albums, err := workers.FetchAlbums(ctx, clients.NewLastFmClientFromHTTP(&http.Client{}), f.Time, f.User)
	if err != nil {
		return err
	}
	_, err = (workers.Collage{}).MakeCollageContext(ctx, albums, f.Size, f.Path)
	return err
}

func main() {
	cmd := flags.NewCommandContext(version, func(ctx context.Context, options *flags.Flags) error {
		if err := os.MkdirAll(filepath.Join(".", "generated"), os.ModePerm); err != nil {
			return err
		}
		logging.FromContext(ctx).Info("starting collage generation")
		return generateCollageContext(ctx, options)
	})
	cmd.AddCommand(flags.NewServeCommandContext(func(parent context.Context, address string) error {
		ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
		defer stop()
		return server.Run(ctx, address)
	}))
	if err := cmd.Execute(); err != nil {
		if !logging.IsReported(err) {
			fmt.Fprintln(os.Stderr, logging.Sanitize(err.Error()))
		}
		os.Exit(1)
	}
}
