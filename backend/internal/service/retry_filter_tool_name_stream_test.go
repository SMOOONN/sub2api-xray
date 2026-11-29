//go:build unit

package service

import (
	"bufio"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/model"
	"github.com/stretchr/testify/require"
)

func TestRetryFilterToolNameRestorationPreservesAttemptBoundary(t *testing.T) {
	start := tnSSEEvent(`{"type":"message_start","message":{"id":"attempt","model":"model","usage":{"input_tokens":7,"output_tokens":3}}}`)
	thinking := tnSSEEvent(`{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"analyze_r"}}`)
	textStart := tnSSEEvent(`{"type":"content_block_start","index":1,"content_block":{"type":"text","text":""}}`)
	firstText := tnSSEEvent(tnSSEDelta(t, 1, "text_delta", "text", "analyze_r"))
	lastText := tnSSEEvent(tnSSEDelta(t, 1, "text_delta", "text", "ea01"))
	usage := tnSSEEvent(`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":11}}`)
	stop := tnSSEEvent(`{"type":"message_stop"}`)

	for _, tc := range []struct {
		name       string
		body       string
		readErr    error
		wantRetry  RetryFilterEventType
		wantText   string
		wantOutput int
		hiddenOnly bool
	}{
		{name: "empty completed", body: start + thinking + stop, wantRetry: RetryFilterEventEmptyCompletedResponse},
		{name: "empty interrupted", body: start + thinking, readErr: io.ErrUnexpectedEOF, wantRetry: RetryFilterEventEmptyInterruptedStream},
		{name: "split name with staged prelude", body: start + thinking + textStart + firstText + lastText + usage + stop, wantText: "read", wantOutput: 11},
		{name: "visible carry before interruption", body: start + textStart + firstText, readErr: io.ErrUnexpectedEOF, wantText: "analyze_r", wantOutput: 3},
		{name: "visible carry before oversized event", body: start + textStart + firstText, readErr: bufio.ErrTooLong, wantText: "analyze_r", wantOutput: 3},
		{name: "unmatched hidden prelude has no first token", body: start + thinking + stop, wantOutput: 3, hiddenOnly: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rule := &model.RetryFilterRule{
				EmptyResponseMode: model.RetryFilterEmptyResponseBoth,
				Action:            model.RetryFilterActionSameAccountRetry,
			}
			if tc.hiddenOnly {
				rule.EmptyResponseMode = model.RetryFilterEmptyResponseInterrupted
			}
			runtime := retryFilterAttemptRuntimeForTest(rule)
			c, rec, account := retryFilterAttemptContextForTest(runtime)
			rewrite := buildToolNameRewriteFromBody([]byte(toolNameSplitToolsBody))
			require.NotNil(t, rewrite)
			c.Set(toolNameRewriteKey, rewrite)
			body := io.NopCloser(strings.NewReader(tc.body))
			if tc.readErr != nil {
				body = &errTailReader{data: []byte(tc.body), err: tc.readErr}
			}
			resp := &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: body}
			result, err := newToolNameSplitGatewayService().handleStreamingResponse(c.Request.Context(), resp, c, account, time.Now(), "model", "model", false)
			if tc.wantRetry != "" {
				var candidate *UpstreamFailoverError
				require.ErrorAs(t, err, &candidate)
				require.True(t, candidate.RetryableOnSameAccount)
				require.Equal(t, tc.wantRetry, candidate.RetryFilterEventType)
				require.Empty(t, rec.Body.String(), "the staged attempt must not commit before retry")
				return
			}
			if tc.readErr != nil {
				require.ErrorIs(t, err, tc.readErr)
			} else {
				require.NoError(t, err)
			}
			require.NotNil(t, result)
			require.Equal(t, tc.wantText, tnClientJoined(rec.Body.String(), "delta.text"))
			require.Equal(t, 7, result.usage.InputTokens)
			require.Equal(t, tc.wantOutput, result.usage.OutputTokens)
			if tc.hiddenOnly {
				require.Nil(t, result.firstTokenMs, "a staged prelude is not the first visible token")
			}
			require.Equal(t, 1, strings.Count(rec.Body.String(), "event: message_start\n"))
		})
	}
}
