//go:build unit

package service

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/model"
	"github.com/stretchr/testify/require"
)

func TestRetryFilterSkipsClaudeSafeguardAndOpenAICyberPolicy(t *testing.T) {
	broadRule := &model.RetryFilterRule{
		StatusCodes: []int{400, 403},
		Action:      model.RetryFilterActionSwitchAccount,
	}

	t.Run("gateway_http_claude_safeguard_bypasses_retry_filter", func(t *testing.T) {
		runtime := retryFilterAttemptRuntimeForTest(broadRule)
		c, _, account := retryFilterAttemptContextForTest(runtime)
		account.Platform = PlatformAnthropic
		svc := &GatewayService{}

		safeguardBody := `{"type":"error","error":{"type":"invalid_request_error","message":"Output blocked by content filtering policy"}}`
		resp := &http.Response{
			StatusCode: http.StatusBadRequest,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(safeguardBody)),
		}
		candidate := svc.prepareGatewayHTTPFailure(c.Request.Context(), c, account, resp)
		require.Nil(t, candidate)

		normalBody := `{"type":"error","error":{"type":"invalid_request_error","message":"temporary validation quirk"}}`
		normalResp := &http.Response{
			StatusCode: http.StatusBadRequest,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(normalBody)),
		}
		normalCandidate := svc.prepareGatewayHTTPFailure(c.Request.Context(), c, account, normalResp)
		require.NotNil(t, normalCandidate)
		require.True(t, normalCandidate.retryFilterDecision.Actionable())
	})

	t.Run("openai_http_cyber_policy_and_claude_safeguard_bypass_retry_filter", func(t *testing.T) {
		runtime := retryFilterAttemptRuntimeForTest(broadRule)
		c, _, account := retryFilterAttemptContextForTest(runtime)
		svc := &OpenAIGatewayService{}

		cyberBody := []byte(`{"error":{"type":"invalid_request_error","code":"cyber_policy","message":"Blocked by cyber policy"}}`)
		resp := &http.Response{StatusCode: http.StatusBadRequest, Header: http.Header{}}
		cyberCandidate := svc.prepareOpenAIHTTPFailure(c.Request.Context(), c, account, resp, cyberBody, "Blocked by cyber policy", false, "gpt-5.4")
		require.NotNil(t, cyberCandidate)
		require.False(t, cyberCandidate.retryFilterDecision.Actionable())

		safeguardBody := []byte(`{"type":"error","error":{"type":"invalid_request_error","message":"This request violates our usage policy."}}`)
		safeguardCandidate := svc.prepareOpenAIHTTPFailure(c.Request.Context(), c, account, resp, safeguardBody, "This request violates our usage policy.", false, "claude-opus-4-6")
		require.NotNil(t, safeguardCandidate)
		require.False(t, safeguardCandidate.retryFilterDecision.Actionable())

		normalBody := []byte(`{"error":{"type":"invalid_request_error","message":"bad param"}}`)
		normalCandidate := svc.prepareOpenAIHTTPFailure(c.Request.Context(), c, account, resp, normalBody, "bad param", false, "gpt-5.4")
		require.NotNil(t, normalCandidate)
		require.True(t, normalCandidate.retryFilterDecision.Actionable())
	})

	t.Run("anthropic_passthrough_sse_safeguard_bypasses_retry_filter", func(t *testing.T) {
		runtime := retryFilterAttemptRuntimeForTest(&model.RetryFilterRule{
			StatusCodes: []int{400, 403, 502},
			Action:      model.RetryFilterActionSwitchAccount,
		})
		c, rec, account := retryFilterAttemptContextForTest(runtime)
		account.Platform = PlatformAnthropic
		svc := &GatewayService{}

		sseBody := "event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"invalid_request_error\",\"message\":\"Output blocked by content filtering policy\"}}\n\n"
		resp := &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"text/event-stream"}},
			Body:       io.NopCloser(strings.NewReader(sseBody)),
		}
		res, err := svc.handleStreamingResponseAnthropicAPIKeyPassthrough(c.Request.Context(), resp, c, account, time.Now(), "claude-opus-4-6")
		require.Error(t, err)
		var failoverErr *UpstreamFailoverError
		require.NotErrorAs(t, err, &failoverErr)
		require.NotNil(t, res)
		require.NotNil(t, GetOpsCyberPolicy(c))
		require.Contains(t, rec.Body.String(), "content filtering policy")
	})
}
