package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"mdash/assets"
	"mdash/markdown"
	"mdash/web"
	"os"
	"os/signal"
	"syscall"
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

	handler, err := web.Routes(root.FS(), assets.Default, markdown.DefaultHighlightTheme)
	if err != nil {
		return fmt.Errorf("create routes: %w", err)
	}

	server := web.NewServer(*port, handler)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return server.Start(ctx)
}
