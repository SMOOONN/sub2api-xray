//go:build unit

package service

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/model"
	coderws "github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestRetryFilterWSHTTPBridgeRulesPrecedeModelCooldown(t *testing.T) {
	for _, action := range []string{model.RetryFilterActionSameAccountRetry, model.RetryFilterActionSwitchAccount, model.RetryFilterActionTerminate, model.RetryFilterActionObserve, "unmatched"} {
		t.Run(action, func(t *testing.T) {
			rule := &model.RetryFilterRule{StatusCodes: []int{429}, Action: action}
			if action == "unmatched" {
				rule.StatusCodes = []int{404}
				rule.Action = model.RetryFilterActionTerminate
			}
			runtime := retryFilterAttemptRuntimeForTest(rule)
			c, _, account := retryFilterAttemptContextForTest(runtime)
			account.Credentials["temp_unschedulable_enabled"] = true
			account.Credentials["temp_unschedulable_rules"] = []any{map[string]any{
				"error_code": float64(429), "keywords": []any{"retry-later"}, "duration_minutes": float64(30),
			}}
			repo := &errorPolicyRepoStub{}
			cfg := rawChatCompletionsTestConfig()
			svc := &OpenAIGatewayService{cfg: cfg, rateLimitService: NewRateLimitService(repo, nil, cfg, nil, nil),
				httpUpstream: &httpUpstreamRecorder{resp: &http.Response{StatusCode: 429, Header: http.Header{},
					Body: io.NopCloser(strings.NewReader(`{"error":{"message":"retry-later"}}`))}}}
			body := []byte(`{"model":"gpt-5.4","input":"hello"}`)
			_, err := svc.proxyOpenAIWSHTTPBridgeTurn(c.Request.Context(), c, account, "test-token", body, len(body), "gpt-5.4", "", "", "", "", 1, nil,
				func([]byte) error { t.Fatal("failure must reach the handler before client output"); return nil })
			var failure *UpstreamFailoverError
			require.ErrorAs(t, err, &failure)
			if action == model.RetryFilterActionObserve || action == "unmatched" {
				require.Len(t, repo.modelRateLimitCalls, 1, "legacy cooldown must remain active")
			} else {
				require.Empty(t, repo.modelRateLimitCalls, "explicit filter must run before cooldown")
				require.Equal(t, action, RetryFilterFailureDecision(failure).Action)
				require.Equal(t, action == model.RetryFilterActionSameAccountRetry, failure.RetryableOnSameAccount)
				require.Equal(t, action != model.RetryFilterActionTerminate, failure.ShouldRetryNextAccount())
			}
		})
	}
}

func TestRetryFilterWSHTTPBridgeNonFailoverStatusAndReplayBoundary(t *testing.T) {
	for _, mode := range []string{"retry", "observe", "unmatched", "unsafe"} {
		t.Run(mode, func(t *testing.T) {
			rule := &model.RetryFilterRule{StatusCodes: []int{404}, Action: model.RetryFilterActionSameAccountRetry}
			if mode == "observe" {
				rule.Action = model.RetryFilterActionObserve
			}
			if mode == "unmatched" {
				rule.StatusCodes = []int{503}
			}
			c, _, account := retryFilterAttemptContextForTest(retryFilterAttemptRuntimeForTest(rule))
			ctx := withRetryFilterWSTurn(c.Request.Context(), "gpt-5.4", mode != "unsafe")
			c.Request = c.Request.WithContext(ctx)
			svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: &httpUpstreamRecorder{resp: &http.Response{
				StatusCode: 404, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"error":{"message":"endpoint unavailable"}}`)),
			}}}
			writes := 0
			body := []byte(`{"model":"gpt-5.4","input":"hello"}`)
			_, err := svc.proxyOpenAIWSHTTPBridgeTurn(ctx, c, account, "test-token", body, len(body), "gpt-5.4", "", "", "", "", 2, nil,
				func([]byte) error { writes++; return nil })
			var failure *UpstreamFailoverError
			require.Error(t, err)
			require.Equal(t, mode == "retry", errors.As(err, &failure))
			if mode == "retry" {
				require.Zero(t, writes)
			} else {
				require.Equal(t, 1, writes)
			}
		})
	}
}

func TestRetryFilterWSHTTPBridgeDoesNotReplayAfterOutput(t *testing.T) {
	c, _, account := retryFilterAttemptContextForTest(retryFilterAttemptRuntimeForTest(&model.RetryFilterRule{
		StatusCodes: []int{429}, Action: model.RetryFilterActionSameAccountRetry,
	}))
	svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(
			"data: {\"type\":\"response.output_text.delta\",\"delta\":\"visible\"}\n\n" +
				"data: {\"type\":\"error\",\"error\":{\"type\":\"rate_limit_error\",\"message\":\"limited\"}}\n\n")),
	}}}
	body := []byte(`{"model":"gpt-5.4","input":"hello"}`)
	writes := 0
	_, err := svc.proxyOpenAIWSHTTPBridgeTurn(c.Request.Context(), c, account, "test-token", body, len(body), "gpt-5.4", "", "", "", "", 2, nil,
		func([]byte) error { writes++; return nil })
	var failure *UpstreamFailoverError
	require.Error(t, err)
	require.False(t, errors.As(err, &failure))
	require.Positive(t, writes)
	require.Empty(t, retryFilterAttemptEvents(t, c))
}

func TestRetryFilterWSHTTPBridgeStreamInterceptsBeforeOutput(t *testing.T) {
	c, _, account := retryFilterAttemptContextForTest(retryFilterAttemptRuntimeForTest(&model.RetryFilterRule{
		StatusCodes: []int{429}, Action: model.RetryFilterActionSwitchAccount,
	}))
	svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(
			"data: {\"type\":\"error\",\"error\":{\"type\":\"rate_limit_error\",\"message\":\"limited\"}}\n\n")),
	}}}
	body := []byte(`{"model":"gpt-5.4","input":"hello"}`)
	_, err := svc.proxyOpenAIWSHTTPBridgeTurn(c.Request.Context(), c, account, "test-token", body, len(body), "gpt-5.4", "", "", "", "", 2, nil,
		func([]byte) error { t.Fatal("must intercept before output"); return nil })
	var failure *UpstreamFailoverError
	require.ErrorAs(t, err, &failure)
	require.True(t, failure.SuppressAccountPenalty)
	require.Equal(t, model.RetryFilterActionSwitchAccount, RetryFilterFailureDecision(failure).Action)
}

func TestRetryFilterWSFirstTurnRejectsOpaqueAndOrphanReplay(t *testing.T) {
	require.True(t, retryFilterWSFirstTurnReplaySafe([]byte(`{"input":"hello"}`)))
	require.False(t, retryFilterWSFirstTurnReplaySafe([]byte(`{"previous_response_id":"resp_parent","input":"continue"}`)))
	require.False(t, retryFilterWSFirstTurnReplaySafe([]byte(`{"input":[{"type":"function_call_output","call_id":"orphan","output":"done"}]}`)))
}

func retryFilterWSConfig() *config.Config {
	cfg := rawChatCompletionsTestConfig()
	cfg.Gateway.OpenAIWS.Enabled = true
	cfg.Gateway.OpenAIWS.APIKeyEnabled = true
	cfg.Gateway.OpenAIWS.ResponsesWebsocketsV2 = true
	cfg.Gateway.OpenAIWS.ModeRouterV2Enabled = true
	cfg.Gateway.OpenAIWS.ReadTimeoutSeconds = 3
	cfg.Gateway.OpenAIWS.WriteTimeoutSeconds = 3
	return cfg
}

func TestRetryFilterWSHTTPBridgeUsesCurrentTurnMappedModel(t *testing.T) {
	runtime := retryFilterAttemptRuntimeForTest(&model.RetryFilterRule{StatusCodes: []int{404}, Models: []string{"route-b"}, MatchMode: model.MatchModeAll, Action: model.RetryFilterActionSwitchAccount})
	_, _, account := retryFilterAttemptContextForTest(runtime)
	account.Extra = map[string]any{"openai_apikey_responses_websockets_v2_mode": OpenAIWSIngressModeHTTPBridge}
	account.Credentials["model_mapping"] = map[string]any{"route-a": "upstream-a", "route-b": "upstream-b"}
	cfg := retryFilterWSConfig()
	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader("data: {\"type\":\"response.completed\",\"response\":{\"id\":\"resp_first\",\"output\":[{\"type\":\"message\",\"role\":\"assistant\",\"content\":[{\"type\":\"output_text\",\"text\":\"first-ok\"}]}]}}\n\n"))},
		{StatusCode: 404, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"error":{"message":"endpoint unavailable"}}`))},
	}}
	svc := &OpenAIGatewayService{cfg: cfg, httpUpstream: upstream, cache: &stubGatewayCache{}, openaiWSResolver: NewOpenAIWSProtocolResolver(cfg), toolCorrector: NewCodexToolCorrector()}
	result := make(chan error, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := coderws.Accept(w, r, nil)
		if err != nil {
			result <- err
			return
		}
		defer func() { _ = conn.CloseNow() }()
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		_, first, err := conn.Read(ctx)
		if err != nil {
			result <- err
			return
		}
		ctx = WithRetryFilterAttempt(ctx, runtime, &Group{ID: 9}, 9, "route-a")
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = r.WithContext(ctx)
		hooks := &OpenAIWSIngressHooks{MapRequestModel: func(_ int, original string) (string, error) {
			return strings.Replace(original, "client-", "route-", 1), nil
		}}
		result <- svc.ProxyResponsesWebSocketFromClient(ctx, c, conn, account, "test-token", first, hooks)
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client, _, err := coderws.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), nil)
	require.NoError(t, err)
	defer func() { _ = client.CloseNow() }()
	require.NoError(t, client.Write(ctx, coderws.MessageText, []byte(`{"type":"response.create","model":"client-a","input":[{"role":"user","content":"first"}]}`)))
	_, first, err := client.Read(ctx)
	require.NoError(t, err)
	require.Equal(t, "response.completed", gjson.GetBytes(first, "type").String())
	require.NoError(t, client.Write(ctx, coderws.MessageText, []byte(`{"type":"response.create","model":"client-b","previous_response_id":"resp_first","input":[{"role":"user","content":"second"}]}`)))
	select {
	case err := <-result:
		var failure *UpstreamFailoverError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, "route-b", RetryFilterFailureDecision(failure).MatchModel)
		replay, currentTurn := OpenAIWSCurrentTurnRetryPayload(err)
		require.True(t, currentTurn)
		require.Equal(t, "client-b", gjson.GetBytes(replay, "model").String())
		require.Contains(t, string(replay), "first-ok")
		require.Contains(t, string(replay), "second")
		require.NotContains(t, string(replay), "previous_response_id")
	case <-ctx.Done():
		t.Fatal("websocket filter did not finish the current turn")
	}
}

func TestRetryFilterWSNativeAndPassthroughInterceptBeforeOutput(t *testing.T) {
	for _, mode := range []string{OpenAIWSIngressModeCtxPool, OpenAIWSIngressModePassthrough} {
		for _, dialFailure := range []bool{false, true} {
			name := mode + "/event"
			if dialFailure {
				name = mode + "/handshake"
			}
			t.Run(name, func(t *testing.T) {
				runtime := retryFilterAttemptRuntimeForTest(&model.RetryFilterRule{Keywords: []string{"retry-later"}, Action: model.RetryFilterActionTerminate})
				_, _, account := retryFilterAttemptContextForTest(runtime)
				upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if dialFailure {
						w.WriteHeader(422)
						_, _ = io.WriteString(w, `{"error":{"message":"retry-later"}}`)
						return
					}
					conn, err := coderws.Accept(w, r, nil)
					if err != nil {
						return
					}
					defer func() { _ = conn.CloseNow() }()
					ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
					defer cancel()
					if _, _, err := conn.Read(ctx); err != nil {
						return
					}
					_ = conn.Write(ctx, coderws.MessageText, []byte(`{"type":"error","error":{"status_code":422,"message":"retry-later"}}`))
					_, _, _ = conn.Read(ctx)
				}))
				defer upstream.Close()
				account.Credentials["base_url"] = upstream.URL
				account.Extra = map[string]any{"openai_apikey_responses_websockets_v2_mode": mode, "responses_websockets_v2": true}
				cfg := retryFilterWSConfig()
				cfg.Security.URLAllowlist.Enabled = false
				cfg.Security.URLAllowlist.AllowInsecureHTTP = true
				svc := &OpenAIGatewayService{cfg: cfg, cache: &stubGatewayCache{}, openaiWSResolver: NewOpenAIWSProtocolResolver(cfg), toolCorrector: NewCodexToolCorrector()}
				defer svc.CloseOpenAIWSPool()
				result := make(chan error, 1)
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					conn, err := coderws.Accept(w, r, nil)
					if err != nil {
						result <- err
						return
					}
					defer func() { _ = conn.CloseNow() }()
					ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
					defer cancel()
					_, first, err := conn.Read(ctx)
					if err != nil {
						result <- err
						return
					}
					ctx = WithRetryFilterAttempt(ctx, runtime, &Group{ID: 9}, 9, "gpt-5.4")
					c, _ := gin.CreateTestContext(httptest.NewRecorder())
					c.Request = r.WithContext(ctx)
					result <- svc.ProxyResponsesWebSocketFromClient(ctx, c, conn, account, "test-token", first, nil)
				}))
				defer server.Close()
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				client, _, err := coderws.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), nil)
				require.NoError(t, err)
				defer func() { _ = client.CloseNow() }()
				require.NoError(t, client.Write(ctx, coderws.MessageText, []byte(`{"type":"response.create","model":"gpt-5.4","input":[{"role":"user","content":"hello"}]}`)))
				select {
				case err := <-result:
					var failure *UpstreamFailoverError
					require.ErrorAs(t, err, &failure)
					require.Equal(t, RetryFilterTerminateReason, failure.Reason)
					require.False(t, failure.ShouldRetryNextAccount())
				case <-ctx.Done():
					t.Fatal("websocket failure did not reach the retry filter")
				}
				_, _, readErr := client.Read(ctx)
				require.Error(t, readErr, "no upstream error frame may be committed before the handler consumes the decision")
			})
		}
	}
}

func TestRetryFilterWSBridgeTransportFailuresUseRulesOnce(t *testing.T) {
	for _, route := range []string{"connect", "read", "eof", "done"} {
		for _, mode := range []string{model.RetryFilterActionTerminate, model.RetryFilterActionSwitchAccount, model.RetryFilterActionSameAccountRetry, model.RetryFilterActionObserve, "unmatched", "unsafe"} {
			t.Run(route+"/"+mode, func(t *testing.T) {
				rule := &model.RetryFilterRule{StatusCodes: []int{502}, Action: mode}
				if mode == "unmatched" {
					rule.StatusCodes, rule.Action = []int{504}, model.RetryFilterActionTerminate
				}
				if mode == "unsafe" {
					rule.Action = model.RetryFilterActionTerminate
				}
				runtime := retryFilterAttemptRuntimeForTest(rule)
				c, _, account := retryFilterAttemptContextForTest(runtime)
				ctx := withRetryFilterWSTurn(c.Request.Context(), "gpt-5.4", mode != "unsafe")
				c.Request = c.Request.WithContext(ctx)
				upstream := &httpUpstreamRecorder{}
				switch route {
				case "connect":
					upstream.err = errors.New("proxy authentication required")
				case "read":
					upstream.resp = &http.Response{StatusCode: 200, Header: http.Header{}, Body: passthroughErrReadCloser{err: io.ErrUnexpectedEOF}}
				case "eof":
					upstream.resp = &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}
				case "done":
					upstream.resp = &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("data: [DONE]\n\n"))}
				}
				repo := &openaiTransportAccountRepoStub{}
				svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), accountRepo: repo, httpUpstream: upstream}
				body := []byte(`{"model":"gpt-5.4","input":"hello"}`)
				_, err := svc.proxyOpenAIWSHTTPBridgeTurn(ctx, c, account, "test-token", body, len(body), "gpt-5.4", "", "", "", "", 1, nil,
					func([]byte) error { t.Fatal("transport failure must not commit client output"); return nil })
				var failure *UpstreamFailoverError
				require.ErrorAs(t, err, &failure)
				require.Equal(t, 502, failure.StatusCode)
				actionable := mode != model.RetryFilterActionObserve && mode != "unmatched" && mode != "unsafe"
				decision := RetryFilterFailureDecision(failure)
				if actionable {
					require.NotNil(t, decision)
					require.Equal(t, mode, decision.Action)
					require.Equal(t, mode == model.RetryFilterActionSameAccountRetry, failure.RetryableOnSameAccount)
					require.Equal(t, mode != model.RetryFilterActionTerminate, failure.ShouldRetryNextAccount())
					require.Empty(t, repo.tempUnschedCalls)
				} else if route == "connect" {
					require.Len(t, repo.tempUnschedCalls, 1, "observe/unmatched/unsafe retain proxy-auth cooldown")
				}
				events := retryFilterAttemptEvents(t, c)
				require.Len(t, events, 1)
				if actionable || mode == model.RetryFilterActionObserve {
					require.Equal(t, rule.ID, events[0].RetryFilterRuleID)
				} else {
					require.Zero(t, events[0].RetryFilterRuleID)
				}
				if !actionable {
					require.Equal(t, "request_error", events[0].Kind)
					require.Zero(t, events[0].UpstreamStatusCode)
				}
			})
		}
	}
}

func TestRetryFilterWSBridgeTransportPreservesNonReplayableErrors(t *testing.T) {
	for _, test := range []struct {
		name         string
		err          error
		cancel       bool
		wantFailover bool
	}{
		{name: "canceled", err: context.Canceled, cancel: true},
		{name: "plugin sent", err: &PluginTransportError{Code: "RPC_ERROR", Message: "interrupted", RequestSent: true}},
		{name: "scanner limit", err: bufio.ErrTooLong, wantFailover: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			c, _, account := retryFilterAttemptContextForTest(retryFilterAttemptRuntimeForTest(&model.RetryFilterRule{StatusCodes: []int{502}, Action: model.RetryFilterActionSameAccountRetry}))
			ctx, cancel := context.WithCancel(c.Request.Context())
			defer cancel()
			if test.cancel {
				cancel()
			}
			c.Request = c.Request.WithContext(ctx)
			svc := &OpenAIGatewayService{}
			err := svc.handleOpenAIWSBridgeTransportError(ctx, c, account, test.err)
			var failure *UpstreamFailoverError
			require.Equal(t, test.wantFailover, errors.As(err, &failure))
			if test.wantFailover {
				require.Nil(t, RetryFilterFailureDecision(failure))
				require.False(t, failure.RetryableOnSameAccount)
			} else {
				require.ErrorIs(t, err, test.err)
			}
			for _, event := range retryFilterAttemptEvents(t, c) {
				require.Zero(t, event.RetryFilterRuleID)
			}
		})
	}
}

func TestRetryFilterWSBridgeTransportDoesNotReplayLaterOrWrittenTurn(t *testing.T) {
	for _, written := range []bool{false, true} {
		c, _, account := retryFilterAttemptContextForTest(retryFilterAttemptRuntimeForTest(&model.RetryFilterRule{StatusCodes: []int{502}, Action: model.RetryFilterActionSameAccountRetry}))
		turn := 2
		prefix := ""
		if written {
			turn = 1
			prefix = "data: {\"type\":\"response.output_text.delta\",\"delta\":\"visible\"}\n\n"
		}
		svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: &httpUpstreamRecorder{resp: &http.Response{
			StatusCode: 200, Header: http.Header{}, Body: &errTailReader{data: []byte(prefix), err: io.ErrUnexpectedEOF},
		}}}
		body := []byte(`{"model":"gpt-5.4","input":"hello"}`)
		_, err := svc.proxyOpenAIWSHTTPBridgeTurn(c.Request.Context(), c, account, "test-token", body, len(body), "gpt-5.4", "", "", "", "", turn, nil, func([]byte) error { return nil })
		var failure *UpstreamFailoverError
		require.Error(t, err)
		require.False(t, errors.As(err, &failure))
		require.Empty(t, retryFilterAttemptEvents(t, c))
	}
}

func TestRetryFilterWSPassthroughFirstOutputTimeoutUses504Rule(t *testing.T) {
	for _, action := range []string{model.RetryFilterActionTerminate, model.RetryFilterActionSameAccountRetry, model.RetryFilterActionObserve} {
		t.Run(action, func(t *testing.T) {
			runtime := retryFilterAttemptRuntimeForTest(&model.RetryFilterRule{StatusCodes: []int{504}, Action: action})
			ctx, cancel := context.WithTimeout(WithRetryFilterAttempt(context.Background(), runtime, &Group{ID: 9}, 9, "gpt-5.1"), 5*time.Second)
			defer cancel()
			upstream := newStagedPassthroughConn()
			account := passthroughLifecycleAccount()
			account.Credentials["pool_mode"] = true
			account.Credentials["retry_filter_preset_id"] = int64(1)
			svc := newPassthroughLifecycleService(passthroughLifecycleConfig(), upstream)
			server, serverErr := startPassthroughLifecycleServer(t, ctx, svc, account)
			defer server.Close()
			client := dialPassthroughLifecycleClient(t, server)
			defer func() { _ = client.CloseNow() }()
			select {
			case err := <-serverErr:
				var failure *UpstreamFailoverError
				require.ErrorAs(t, err, &failure)
				require.Equal(t, 504, failure.StatusCode)
				require.Equal(t, action, RetryFilterFailureDecision(failure).Action)
				require.Equal(t, action == model.RetryFilterActionSameAccountRetry, failure.RetryableOnSameAccount)
				require.Equal(t, action != model.RetryFilterActionTerminate, failure.ShouldRetryNextAccount())
			case <-ctx.Done():
				t.Fatal("first output timeout did not reach the rule")
			}
		})
	}
}
