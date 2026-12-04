//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"syscall"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/model"
	"github.com/stretchr/testify/require"
)

func TestRetryFilterConnectionResetPreservesActions(t *testing.T) {
	for _, phase := range []string{"headers", "stream"} {
		for _, action := range []string{
			model.RetryFilterActionSameAccountRetry,
			model.RetryFilterActionSwitchAccount,
			model.RetryFilterActionTerminate,
			model.RetryFilterActionObserve,
			"disabled", "unmatched",
		} {
			t.Run(phase+"/"+action, func(t *testing.T) {
				zero := 0
				rule := &model.RetryFilterRule{
					StatusCodes: []int{http.StatusBadGateway}, Action: action,
					RetryCountOverride: &zero,
				}
				if action == "disabled" || action == "unmatched" {
					rule.Action = model.RetryFilterActionTerminate
				}
				if action == "unmatched" {
					rule.StatusCodes = []int{http.StatusTooManyRequests}
				}
				runtime := retryFilterAttemptRuntimeForTest(rule)
				if action == "disabled" {
					runtime.enabled = func(context.Context) bool { return false }
				}
				upstream := &openAIResetRetryUpstream{
					responses: []*http.Response{
						nil,
						openAIResetRetryStreamResponse("reset-recovered", io.NopCloser(strings.NewReader(openAIResetRetryCompletedStream))),
					},
				}
				if phase == "headers" {
					upstream.errors = []error{syscall.ECONNRESET}
				} else {
					upstream.responses[0] = openAIResetRetryStreamResponse("reset-first", &openAIStreamReadThenErrorCloser{
						reader: strings.NewReader(""), err: syscall.ECONNRESET,
					})
				}
				c, recorder, body, svc := newOpenAIResetRetryForward(t, upstream, nil)
				c.Request = c.Request.WithContext(WithRetryFilterAttempt(c.Request.Context(), runtime, &Group{ID: 9}, 9, "gpt-5.5"))
				account := newOpenAIResetRetryAccount()
				account.Type = AccountTypeAPIKey
				account.Credentials = map[string]any{"api_key": "synthetic-key", "base_url": "https://upstream.example"}
				account.Extra = map[string]any{"openai_responses_mode": "force_responses"}
				account.Credentials["pool_mode"] = true
				account.Credentials["retry_filter_preset_id"] = int64(1)
				require.True(t, account.IsPoolMode(), "retry filters apply to API-key pools")
				require.Equal(t, int64(1), runtime.ResolvePresetID(c.Request.Context(), account, &Group{ID: 9}))

				result, err := svc.Forward(c.Request.Context(), c, account, body)

				actionable := action == model.RetryFilterActionSameAccountRetry || action == model.RetryFilterActionSwitchAccount || action == model.RetryFilterActionTerminate
				if actionable {
					var failure *UpstreamFailoverError
					require.ErrorAs(t, err, &failure)
					require.Len(t, upstream.requests, 1, "explicit actions must reach the handler before any automatic replay")
					require.Empty(t, recorder.Body.String())
					require.NotNil(t, failure.retryFilterDecision)
					require.Equal(t, action, failure.retryFilterDecision.Action)
					require.False(t, failure.ConnectionResetBeforeOutput)
					switch action {
					case model.RetryFilterActionSameAccountRetry:
						require.True(t, failure.RetryableOnSameAccount)
						require.Equal(t, zero, *failure.retryFilterDecision.Rule.RetryCountOverride)
					case model.RetryFilterActionSwitchAccount:
						require.False(t, failure.RetryableOnSameAccount)
						require.True(t, failure.SuppressAccountPenalty)
					case model.RetryFilterActionTerminate:
						require.Equal(t, NextAccountStop, failure.NextAccountAction)
					}
				} else {
					require.NoError(t, err)
					require.NotNil(t, result)
					require.Len(t, upstream.requests, 2)
					require.Equal(t, upstream.bodies[0], upstream.bodies[1])
					require.Contains(t, recorder.Body.String(), "recovered")
				}
				matches := 0
				for _, event := range retryFilterAttemptEvents(t, c) {
					if event.RetryFilterRuleID == rule.ID {
						matches++
						require.Equal(t, rule.Action, event.RetryFilterAction)
					}
				}
				if actionable || action == model.RetryFilterActionObserve {
					require.Equal(t, 1, matches, "one decision record must survive reset recovery")
				} else {
					require.Zero(t, matches)
				}
			})
		}
	}
}
