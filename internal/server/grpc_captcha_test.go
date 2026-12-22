package server

import (
	"errors"
	"net/http"
	"testing"

	"github.com/janobono/captcha-service/generated/openapi"
	"github.com/janobono/captcha-service/internal/common"
	"github.com/stretchr/testify/require"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGrpcServiceError(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		code    codes.Code
		reason  openapi.ErrorCode
		message string
	}{
		{"bad request", common.NewServiceError(http.StatusBadRequest, "INVALID_CAPTCHA", "Invalid captcha"), codes.InvalidArgument, openapi.INVALIDCAPTCHA, "Invalid captcha"},
		{"not found", common.NewServiceError(http.StatusNotFound, "NOT_FOUND", "missing"), codes.NotFound, openapi.NOTFOUND, "missing"},
		{"internal details stay hidden", errors.New("db password rejected"), codes.Internal, openapi.UNKNOWN, "unexpected server error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := status.Convert(grpcServiceError(tt.err))
			require.Equal(t, tt.code, result.Code())
			require.Equal(t, tt.message, result.Message())
			require.Len(t, result.Details(), 1)
			info, ok := result.Details()[0].(*errdetails.ErrorInfo)
			require.True(t, ok)
			require.Equal(t, string(tt.reason), info.Reason)
		})
	}
}
