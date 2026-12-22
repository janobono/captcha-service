package server

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/janobono/captcha-service/generated/openapi"
)

// (GET /captcha/generate)
func (h *handler) GenerateCaptcha(ctx *gin.Context) {
	result, err := h.dependencies.CaptchaService().Generate(ctx.Request.Context())
	if err != nil {
		RespondWithServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// (POST /captcha/validate)
func (h *handler) ValidateCaptcha(ctx *gin.Context) {
	var data openapi.CaptchaValidate
	if err := ctx.ShouldBindJSON(&data); err != nil {
		RespondWithError(ctx, http.StatusBadRequest, openapi.INVALIDBODY, "Invalid request body")
		return
	}
	if strings.TrimSpace(data.Text) == "" {
		RespondWithError(ctx, http.StatusBadRequest, openapi.INVALIDFIELD, "'text' must not be blank")
		return
	}
	if strings.TrimSpace(data.Token) == "" {
		RespondWithError(ctx, http.StatusBadRequest, openapi.INVALIDFIELD, "'token' must not be blank")
		return
	}

	err := h.dependencies.CaptchaService().Validate(ctx.Request.Context(), &data)
	if err != nil {
		RespondWithServiceError(ctx, err)
		return
	}

	ctx.Status(http.StatusOK)
}
