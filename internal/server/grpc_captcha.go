package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/janobono/captcha-service/generated/openapi"
	"github.com/janobono/captcha-service/generated/proto/captcha"
	"github.com/janobono/captcha-service/internal/common"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const grpcErrorDomain = "captcha-service"

type captchaServer struct {
	captcha.UnimplementedCaptchaServiceServer
	dependencies Dependencies
}

var _ captcha.CaptchaServiceServer = (*captchaServer)(nil)

func NewCaptchaServer(dependencies Dependencies) captcha.CaptchaServiceServer {
	return &captchaServer{dependencies: dependencies}
}

func (s *captchaServer) Create(ctx context.Context, _ *captcha.CreateRequest) (*captcha.CreateResponse, error) {
	result, err := s.dependencies.CaptchaService().Generate(ctx)
	if err != nil {
		return nil, grpcServiceError(err)
	}

	return &captcha.CreateResponse{
		Image: *result.CaptchaImage,
		Token: *result.CaptchaToken,
	}, nil
}

func (s *captchaServer) Validate(ctx context.Context, request *captcha.ValidateRequest) (*captcha.ValidateResponse, error) {
	if strings.TrimSpace(request.GetText()) == "" {
		return nil, grpcError(codes.InvalidArgument, openapi.INVALIDFIELD, "'text' must not be blank")
	}
	if strings.TrimSpace(request.GetToken()) == "" {
		return nil, grpcError(codes.InvalidArgument, openapi.INVALIDFIELD, "'token' must not be blank")
	}

	err := s.dependencies.CaptchaService().Validate(ctx, &openapi.CaptchaValidate{
		Text:  request.GetText(),
		Token: request.GetToken(),
	})
	if err != nil {
		return nil, grpcServiceError(err)
	}

	return &captcha.ValidateResponse{}, nil
}

func grpcServiceError(err error) error {
	var serviceError *common.ServiceError
	if !errors.As(err, &serviceError) {
		slog.Error("Unhandled error", "error", err)
		return grpcError(codes.Internal, openapi.UNKNOWN, "unexpected server error")
	}

	code := codes.Internal
	switch serviceError.Status {
	case http.StatusBadRequest:
		code = codes.InvalidArgument
	case http.StatusNotFound:
		code = codes.NotFound
	}
	return grpcError(code, openapi.ErrorCode(serviceError.Code), serviceError.Message)
}

// grpcError carries the same error code as the REST API in the ErrorInfo reason.
func grpcError(code codes.Code, errorCode openapi.ErrorCode, message string) error {
	if code == codes.Internal {
		slog.Error("gRPC server error", "status", code, "error_code", errorCode, "message", message)
	} else {
		slog.Warn("gRPC client error", "status", code, "error_code", errorCode, "message", message)
	}

	result := status.New(code, message)
	detailed, err := result.WithDetails(&errdetails.ErrorInfo{Reason: string(errorCode), Domain: grpcErrorDomain})
	if err != nil {
		slog.Error("Unable to attach error details", "error", err)
		return result.Err()
	}
	return detailed.Err()
}
