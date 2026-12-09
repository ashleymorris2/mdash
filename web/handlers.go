package web

import (
	"net/http"
)

type Handlers struct {
	MarkdownHandler http.Handler
}

func WithHandlers(markdownHandler http.Handler) Handlers {
	return Handlers{
		MarkdownHandler: markdownHandler,
	}
}
