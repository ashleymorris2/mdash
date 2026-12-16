package web

import (
	"bytes"
	"net/http"
	"time"
)

func newBytesHandler(contentType string, data []byte) http.Handler {
	modified := time.Now()
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", contentType)
			http.ServeContent(w, r, "", modified, bytes.NewReader(data))
		},
	)
}
