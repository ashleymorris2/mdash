package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"mdash/assets"
	"mdash/content"
	"mdash/markdown"
	"mdash/web"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	if err := runServer(); err != nil {
		log.Fatal(err)
	}
}

func runServer() error {
	dir := flag.String("dir", ".", "directory of markdown files to serve")
	port := flag.Int("port", 8080, "port to listen on")
	flag.Parse()

	root, err := os.OpenRoot(*dir)
	if err != nil {
		return fmt.Errorf("open content root %q: %w", *dir, err)
	}
	defer root.Close()

	site, err := content.NewSite(root.FS())
	if err != nil {
		return fmt.Errorf("build content tree: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	var watching sync.WaitGroup
	defer watching.Wait()
	defer stop()
	watching.Go(
		func() {
			site.WatchTree(ctx, time.Second)
		},
	)

	handler, err := web.Routes(root.FS(), site, assets.Default, markdown.DefaultHighlightTheme)
	if err != nil {
		return fmt.Errorf("create routes: %w", err)
	}

	server := web.NewServer(*port, handler)

	return server.Start(ctx)
}
