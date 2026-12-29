package service

import (
	"bufio"
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

func retryFilterWSFirstTurnReplaySafe(payload []byte) bool {
	if gjson.GetBytes(payload, "previous_response_id").String() != "" {
		return false
	}
	coverage := AnalyzeToolCallOutputContextCoverageBytes(payload)
	return !coverage.HasFunctionCallOutput || coverage.ContextCoversAllCallIDs
}

// withRetryFilterWSTurn keeps the selected group but replaces the model and
// pending failure for this turn. A turn without a complete replay payload must
// retain the upstream's normal failure path, even if a retry rule would match.
func withRetryFilterWSTurn(ctx context.Context, modelName string, replaySafe bool) context.Context {
	attempt := retryFilterAttemptFromContext(ctx)
	if attempt == nil {
		return ctx
	}
	runtime := attempt.runtime
	if !replaySafe {
		runtime = nil
	}
	return WithRetryFilterAttempt(ctx, runtime, attempt.group, attempt.groupID, modelName)
}

// RetryFilterFailureDecision returns the service's verdict without evaluating
// again after account side effects or against the first model of a WS session.
func RetryFilterFailureDecision(failure *UpstreamFailoverError) *RetryFilterDecision {
	if failure == nil {
		return nil
	}
	return failure.retryFilterDecision
}

// Native WS paths do not create an HTTP Ops attempt. Record their rule match
// here before any legacy cooldown or client write; unmatched/observe actions
// continue through the caller's existing handling.
func (s *OpenAIGatewayService) interceptOpenAIWSRetryFilterFailure(ctx context.Context, c *gin.Context, account *Account, status int, headers http.Header, body []byte, message string) *UpstreamFailoverError {
	attempt := retryFilterAttemptFromContext(ctx)
	if ctx.Err() != nil || attempt == nil || !attempt.runtime.appliesToAccount(ctx, account) {
		return nil
	}
	if isOpenAIUpstreamSafetyRefusal(http.StatusOK, body) {
		return nil
	}
	candidate := s.newOpenAIAccountFailoverError(account, status, headers, body, message, false,
		account.IsPoolMode() && account.IsPoolModeRetryableStatus(status))
	candidate.NextAccountAction = NextAccountStop
	decision := prepareRetryFilterFailure(ctx, c, account, candidate)
	if decision != nil {
		recordRetryFilterFailure(c, account, candidate)
	}
	if decision.Actionable() {
		return candidate
	}
	return nil
}

// Only the bridge's existing pre-output failover sites call this wrapper. The
// general transport handler also serves media status/download operations whose
// request may already have started work; their retry contract stays unchanged.
func (s *OpenAIGatewayService) handleOpenAIWSBridgeTransportError(ctx context.Context, c *gin.Context, account *Account, err error) error {
	var pluginErr *PluginTransportError
	if ctx.Err() != nil || errors.Is(err, context.Canceled) ||
		(errors.As(err, &pluginErr) && pluginErr.RequestSent) ||
		errors.Is(err, bufio.ErrTooLong) || errors.Is(err, errOpenAIFirstOutputScannerLimit) {
		return s.handleOpenAIUpstreamTransportError(ctx, c, account, err, true)
	}
	candidate := &UpstreamFailoverError{StatusCode: http.StatusBadGateway, ResponseBody: openAITransportFailoverBody}
	if decision := prepareRetryFilterFailure(ctx, c, account, candidate); decision.Actionable() {
		recordRetryFilterFailure(c, account, candidate)
		return candidate
	}
	legacyErr := s.handleOpenAIUpstreamTransportError(ctx, c, account, err, true, candidate)
	var failoverErr *UpstreamFailoverError
	if errors.As(legacyErr, &failoverErr) {
		copyRetryFilterEvaluation(failoverErr, candidate)
	}
	return legacyErr
}

func (s *OpenAIGatewayService) newOpenAIWSFirstOutputTimeoutError(ctx context.Context, c *gin.Context, account *Account, proxyID *int64, proxyName string, deadline openAIWSPassthroughFirstOutputDeadline, headers http.Header, replaySafe bool) *UpstreamFailoverError {
	var candidate *UpstreamFailoverError
	if replaySafe && ctx.Err() == nil {
		candidate = newOpenAIFirstOutputTimeoutFailoverError(headers)
		if decision := prepareRetryFilterFailure(ctx, c, account, candidate); decision.Actionable() {
			recordRetryFilterFailure(c, account, candidate)
			return candidate
		}
	}
	failure := s.newOpenAIFirstOutputTimeoutError(ctx, c, account, proxyID, proxyName,
		deadline.startedAt, deadline.requestModel, deadline.reasoningEffort, deadline.timeout,
		"websocket_first_semantic_output", headers)
	copyRetryFilterEvaluation(failure, candidate)
	return failure
}
