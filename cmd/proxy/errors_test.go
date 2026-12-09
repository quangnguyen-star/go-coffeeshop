package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	gwruntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestErrorHandlerStatusCodes(t *testing.T) {
	cases := map[codes.Code]int{
		codes.FailedPrecondition: http.StatusConflict,
		codes.NotFound:           http.StatusNotFound,
		codes.InvalidArgument:    http.StatusBadRequest,
	}

	for code, want := range cases {
		mux := gwruntime.NewServeMux(gwruntime.WithErrorHandler(errorHandler))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/", nil)

		_, marshaler := gwruntime.MarshalerForRequest(mux, req)
		errorHandler(req.Context(), mux, marshaler, rec, req, status.Error(code, "boom"))

		if rec.Code != want {
			t.Errorf("%v: got status %d, want %d", code, rec.Code, want)
		}
	}
}
