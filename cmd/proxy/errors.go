package main

import (
	"context"
	"net/http"

	gwruntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// conflictWriter rewrites the status line of the gateway's default error
// response so the body and headers stay exactly as the gateway produced them.
type conflictWriter struct {
	http.ResponseWriter
}

func (w conflictWriter) WriteHeader(int) {
	w.ResponseWriter.WriteHeader(http.StatusConflict)
}

// errorHandler answers HTTP 409 for gRPC FailedPrecondition and defers to the
// gateway default for every other code.
func errorHandler(
	ctx context.Context,
	mux *gwruntime.ServeMux,
	m gwruntime.Marshaler,
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	if status.Code(err) == codes.FailedPrecondition {
		w = conflictWriter{w}
	}

	gwruntime.DefaultHTTPErrorHandler(ctx, mux, m, w, r, err)
}
