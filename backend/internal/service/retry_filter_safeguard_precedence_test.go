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

func TestRetryFilterPreservesOpenAIRequestDecisions(t *testing.T) {
	for _, action := range []string{model.RetryFilterActionSameAccountRetry, model.RetryFilterActionSwitchAccount, model.RetryFilterActionTerminate} {
		t.Run(action, func(t *testing.T) {
			runtime := retryFilterAttemptRuntimeForTest(&model.RetryFilterRule{StatusCodes: []int{400, 403, 502}, Action: action})
			c, _, account := retryFilterAttemptContextForTest(runtime)
			ctx := c.Request.Context()
			blocked := requestFilteredFailure()
			blocked.NextAccountAction = NextAccountStop
			for _, failure := range []*UpstreamFailoverError{
				blocked, requestFilteredFailure(),
				{StatusCode: 400, ResponseBody: []byte(`{"error":{"code":"request_filtered"}}`)},
				{StatusCode: 403, ResponseBody: []byte(`{"error":{"code":"content_policy_violation"}}`)},
				{StatusCode: 400, ResponseBody: []byte(`{"error":{"type":"invalid_prompt"}}`)},
			} {
				reason, next := failure.Reason, failure.NextAccountAction
				require.Nil(t, runtime.Evaluate(ctx, account, nil, "gpt-5.4", failure))
				require.Nil(t, runtime.Apply(ctx, c, RetryFilterInput{Account: account, FailoverErr: failure}))
				require.Equal(t, reason, failure.Reason)
				require.Equal(t, next, failure.NextAccountAction)
				require.False(t, failure.RetryableOnSameAccount)
			}
			require.Empty(t, retryFilterAttemptEvents(t, c))
			ordinary := &UpstreamFailoverError{StatusCode: 400, ResponseBody: []byte(`{"error":{"code":"bad_param","message":"request_filtered"}}`)}
			decision := runtime.Prepare(ctx, RetryFilterInput{Account: account, FailoverErr: ordinary})
			require.NotNil(t, decision)
			require.Equal(t, action, decision.Action)
		})
	}
}

func TestRetryFilterOpenAISafetyStream(t *testing.T) {
	svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), toolCorrector: NewCodexToolCorrector()}
	stream := func(body string) *http.Response {
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(body))}
	}
	t.Run("failed before output", func(t *testing.T) {
		runtime := retryFilterAttemptRuntimeForTest(&model.RetryFilterRule{StatusCodes: []int{400, 403, 502}, Action: model.RetryFilterActionSwitchAccount})
		c, _, account := retryFilterAttemptContextForTest(runtime)
		c.Request.URL.Path = "/v1/responses"
		payload := `{"type":"response.failed","response":{"status":"failed","error":{"code":"moderation_blocked","message":"Request rejected"}}}`
		_, err := svc.handleStreamingResponse(c.Request.Context(), stream("data: "+payload+"\n\n"), c, account, time.Now(), "gpt-5.4", "gpt-5.4")
		var failure *UpstreamFailoverError
		require.Error(t, err)
		require.NotErrorAs(t, err, &failure)
		require.NotNil(t, GetOpsOpenAISafety(c))
		require.Equal(t, "moderation_blocked", GetOpsOpenAISafety(c).Code)
	})
	t.Run("websocket failure", func(t *testing.T) {
		runtime := retryFilterAttemptRuntimeForTest(&model.RetryFilterRule{StatusCodes: []int{502}, Action: model.RetryFilterActionSameAccountRetry})
		c, _, account := retryFilterAttemptContextForTest(runtime)
		payload := []byte(`{"type":"error","error":{"code":"content_filter"}}`)
		require.Nil(t, svc.interceptOpenAIWSRetryFilterFailure(c.Request.Context(), c, account, 502, nil, payload, ""))
		require.False(t, shouldFailoverOpenAIPassthroughResponse(account, 403, payload))
		require.True(t, shouldFailoverOpenAIPassthroughResponse(account, 403, []byte(`{"error":{"code":"account_disabled"}}`)))
	})
	for _, protocol := range []string{"responses", "passthrough", "messages", "native messages", "chat fallback"} {
		t.Run(protocol, func(t *testing.T) {
			runtime := retryFilterAttemptRuntimeForTest(&model.RetryFilterRule{EmptyResponseMode: model.RetryFilterEmptyResponseBoth, Action: model.RetryFilterActionSwitchAccount})
			c, _, account := retryFilterAttemptContextForTest(runtime)
			ctx := c.Request.Context()
			resp := stream(`data: {"type":"response.incomplete","response":{"id":"resp_1","status":"incomplete","incomplete_details":{"reason":"content_filter"},"output":[]}}` + "\n\n")
			var err error
			switch protocol {
			case "responses":
				_, err = svc.handleStreamingResponse(ctx, resp, c, account, time.Now(), "gpt-5.4", "gpt-5.4")
			case "passthrough":
				_, err = svc.handleStreamingResponsePassthrough(ctx, resp, c, account, time.Now(), "gpt-5.4", "gpt-5.4")
			case "messages":
				_, err = svc.handleAnthropicStreamingResponse(resp, c, account, "gpt-5.4", "gpt-5.4", "gpt-5.4", time.Now())
			case "native messages":
				resp = stream(`data: {"type":"message_delta","delta":{"stop_reason":"refusal"}}` + "\n\n" + `data: {"type":"message_stop"}` + "\n\n")
				_, err = svc.handleNativeAnthropicStreamingResponse(ctx, resp, c, account, "gpt-5.4", "gpt-5.4", "gpt-5.4", nil, time.Now())
			case "chat fallback":
				resp = stream(`data: {"choices":[{"delta":{},"finish_reason":"content_filter"}]}` + "\n\ndata: [DONE]\n\n")
				_, err = svc.streamChatCompletionsAsAnthropic(c, resp, account, "gpt-5.4", "gpt-5.4", "gpt-5.4", nil, nil, time.Now())
			}
			require.NoError(t, err)
			require.NotNil(t, GetOpsOpenAISafety(c))
			require.Empty(t, retryFilterAttemptEvents(t, c))
		})
	}
	t.Run("json refusal", func(t *testing.T) {
		runtime := retryFilterAttemptRuntimeForTest(&model.RetryFilterRule{EmptyResponseMode: model.RetryFilterEmptyResponseBoth, Action: model.RetryFilterActionTerminate})
		c, rec, account := retryFilterAttemptContextForTest(runtime)
		body := `{"object":"chat.completion","choices":[{"message":{"content":null,"refusal":"declined"},"finish_reason":"stop"}]}`
		resp := &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}
		_, _, err := callRetryFilterJSONConsumer("chat", c, account, resp)
		require.NoError(t, err)
		require.Contains(t, rec.Body.String(), "declined")
		require.NotNil(t, GetOpsOpenAISafety(c))
	})
	t.Run("refusal is not empty", func(t *testing.T) {
		runtime := retryFilterAttemptRuntimeForTest(&model.RetryFilterRule{EmptyResponseMode: model.RetryFilterEmptyResponseBoth, Action: model.RetryFilterActionSameAccountRetry})
		c, rec, account := retryFilterAttemptContextForTest(runtime)
		c.Request.URL.Path = "/v1/chat/completions"
		body := `data: {"choices":[{"delta":{},"finish_reason":"content_filter"}]}` + "\n\ndata: [DONE]\n\n"
		_, err := svc.streamRawChatCompletions(c, stream(body), account, "gpt-5.4", "gpt-5.4", "gpt-5.4", nil, nil, time.Now(), 64)
		require.NoError(t, err)
		require.Equal(t, body, rec.Body.String())
		require.NotNil(t, GetOpsOpenAISafety(c))
		require.Empty(t, retryFilterAttemptEvents(t, c))
	})
}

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
