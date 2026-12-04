package service

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Explicit retry-filter actions retain ownership of the failed attempt before
// the upstream's automatic reset recovery can resend it on the same account.
func prepareRetryFilterConnectionReset(ctx context.Context, c *gin.Context, account *Account) *UpstreamFailoverError {
	candidate := &UpstreamFailoverError{
		StatusCode:   http.StatusBadGateway,
		ResponseBody: openAITransportFailoverBody,
	}
	decision := prepareRetryFilterFailure(ctx, c, account, candidate)
	if decision.Actionable() {
		recordRetryFilterFailure(c, account, candidate)
		return candidate
	}
	recordRetryFilterDecision(c, account, candidate)
	return nil
}
