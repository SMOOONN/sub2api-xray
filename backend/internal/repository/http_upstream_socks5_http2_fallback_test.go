package repository

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

type socks5H2FallbackRoundTripFunc func(*http.Request) (*http.Response, error)

func (f socks5H2FallbackRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type socks5H2ErrReadCloser struct {
	readErr error
	closed  bool
}

func (r *socks5H2ErrReadCloser) Read(_ []byte) (int, error) {
	return 0, r.readErr
}

func (r *socks5H2ErrReadCloser) Close() error {
	r.closed = true
	return nil
}

func newTestOpenAIHTTP2UpstreamService(t *testing.T, threshold int, allowFallback bool) *httpUpstreamService {
	t.Helper()
	cfg := &config.Config{
		Gateway: config.GatewayConfig{
			MaxIdleConns:           10,
			MaxIdleConnsPerHost:    10,
			MaxConnsPerHost:        20,
			IdleConnTimeoutSeconds: 90,
			MaxUpstreamClients:     100,
			ClientIdleTTLSeconds:   900,
			OpenAIHTTP2: config.GatewayOpenAIHTTP2Config{
				Enabled:                   true,
				AllowProxyFallbackToHTTP1: allowFallback,
				FallbackErrorThreshold:    threshold,
				FallbackWindowSeconds:     60,
				FallbackTTLSeconds:        600,
			},
		},
		Security: config.SecurityConfig{
			URLAllowlist: config.URLAllowlistConfig{
				Enabled: false,
			},
		},
	}
	svc, ok := NewHTTPUpstream(cfg).(*httpUpstreamService)
	require.True(t, ok, "expected *httpUpstreamService")
	return svc
}

func TestOpenAIHTTP2SOCKS5ProxyFallbackActivatesHTTP1(t *testing.T) {
	t.Parallel()

	for _, proxyURL := range []string{
		"socks5://127.0.0.1:21080",
		"socks5h://127.0.0.1:21081",
	} {
		t.Run(proxyURL, func(t *testing.T) {
			t.Parallel()

			svc := newTestOpenAIHTTP2UpstreamService(t, 2, true)
			proxyKey, _, err := normalizeProxyURL(proxyURL)
			require.NoError(t, err)

			// First compatibility error stays on H2.
			svc.recordOpenAIHTTP2Failure(
				service.HTTPUpstreamProfileOpenAI,
				upstreamProtocolModeOpenAIH2,
				proxyKey,
				errors.New(`Post "https://example.com/v1/responses": stream error: stream ID 7; PROTOCOL_ERROR; received from peer`),
			)
			require.False(t, svc.isOpenAIHTTP2FallbackActive(proxyKey))

			// Second compatibility error within window activates H1 fallback.
			svc.recordOpenAIHTTP2Failure(
				service.HTTPUpstreamProfileOpenAI,
				upstreamProtocolModeOpenAIH2,
				proxyKey,
				errors.New("PROTOCOL_ERROR"),
			)
			require.True(t, svc.isOpenAIHTTP2FallbackActive(proxyKey))

			entry, err := svc.getClientEntry(proxyURL, 1, 1, service.HTTPUpstreamProfileOpenAI, false, false)
			require.NoError(t, err)
			transport, ok := entry.client.Transport.(*http.Transport)
			require.True(t, ok, "expected *http.Transport")
			require.False(t, transport.ForceAttemptHTTP2)
			require.NotNil(t, transport.TLSNextProto)
			require.Equal(t, upstreamProtocolModeOpenAIH1Fallback, entry.protocolMode)
		})
	}
}

func TestOpenAIHTTP2SOCKS5FallbackRespectsDisabledAndTimeout(t *testing.T) {
	t.Parallel()

	svcDisabled := newTestOpenAIHTTP2UpstreamService(t, 1, false)
	proxyURL := "socks5://127.0.0.1:21082"
	proxyKey, _, err := normalizeProxyURL(proxyURL)
	require.NoError(t, err)

	svcDisabled.recordOpenAIHTTP2Failure(
		service.HTTPUpstreamProfileOpenAI,
		upstreamProtocolModeOpenAIH2,
		proxyKey,
		errors.New("stream error: stream ID 5; PROTOCOL_ERROR"),
	)
	require.False(t, svcDisabled.isOpenAIHTTP2FallbackActive(proxyKey))

	svcEnabled := newTestOpenAIHTTP2UpstreamService(t, 1, true)
	svcEnabled.recordOpenAIHTTP2Failure(
		service.HTTPUpstreamProfileOpenAI,
		upstreamProtocolModeOpenAIH2,
		proxyKey,
		errors.New("http2: timeout awaiting response headers"),
	)
	require.False(t, svcEnabled.isOpenAIHTTP2FallbackActive(proxyKey))

	// Direct connections must remain excluded from proxy fallback.
	svcEnabled.recordOpenAIHTTP2Failure(
		service.HTTPUpstreamProfileOpenAI,
		upstreamProtocolModeOpenAIH2,
		directProxyKey,
		errors.New("stream error: stream ID 9; PROTOCOL_ERROR"),
	)
	require.False(t, svcEnabled.isOpenAIHTTP2FallbackActive(directProxyKey))
}

func TestOpenAIHTTP2SOCKS5StreamReadErrorTriggersFallback(t *testing.T) {
	t.Parallel()

	svc := newTestOpenAIHTTP2UpstreamService(t, 2, true)
	proxyURL := "socks5://127.0.0.1:21083"

	// Prime the OpenAI H2 cache entry and replace its client with a mock RoundTripper
	// that returns 200 OK headers followed by an HTTP/2 PROTOCOL_ERROR during body Read.
	entry, err := svc.getClientEntry(proxyURL, 1, 1, service.HTTPUpstreamProfileOpenAI, false, false)
	require.NoError(t, err)
	require.Equal(t, upstreamProtocolModeOpenAIH2, entry.protocolMode)

	streamErr := errors.New("stream error: stream ID 11; PROTOCOL_ERROR; received from peer")
	entry.client = &http.Client{
		Transport: socks5H2FallbackRoundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       &socks5H2ErrReadCloser{readErr: streamErr},
			}, nil
		}),
	}

	doStreamReadAttempt := func(ctx context.Context) error {
		req, reqErr := http.NewRequestWithContext(
			service.WithHTTPUpstreamProfile(ctx, service.HTTPUpstreamProfileOpenAI),
			http.MethodPost,
			"https://api.example.com/v1/responses",
			nil,
		)
		require.NoError(t, reqErr)
		resp, doErr := svc.Do(req, proxyURL, 1, 1)
		require.NoError(t, doErr)
		buf := make([]byte, 16)
		_, readErr := resp.Body.Read(buf)
		// Second read on the same broken body must not double-count the attempt.
		_, _ = resp.Body.Read(buf)
		require.NoError(t, resp.Body.Close())
		return readErr
	}

	// Attempt 1: body read fails with PROTOCOL_ERROR (count=1, fallback not active yet).
	require.ErrorIs(t, doStreamReadAttempt(t.Context()), streamErr)
	require.False(t, svc.isOpenAIHTTP2FallbackActive(entry.proxyKey))

	// Canceled client request must NOT count as an H2 compatibility failure.
	canceledCtx, cancel := context.WithCancel(t.Context())
	cancel()
	_ = doStreamReadAttempt(canceledCtx)
	require.False(t, svc.isOpenAIHTTP2FallbackActive(entry.proxyKey))

	// Attempt 2: body read fails again -> reaches threshold=2 and activates HTTP/1.1 fallback.
	require.ErrorIs(t, doStreamReadAttempt(t.Context()), streamErr)
	require.True(t, svc.isOpenAIHTTP2FallbackActive(entry.proxyKey))

	// Next client lookup must switch to the HTTP/1.1 fallback transport.
	fallbackEntry, err := svc.getClientEntry(proxyURL, 1, 1, service.HTTPUpstreamProfileOpenAI, false, false)
	require.NoError(t, err)
	require.Equal(t, upstreamProtocolModeOpenAIH1Fallback, fallbackEntry.protocolMode)
}

func TestOpenAIHTTP2SOCKS5StreamSuccessResetsErrorWindow(t *testing.T) {
	t.Parallel()

	svc := newTestOpenAIHTTP2UpstreamService(t, 2, true)
	proxyURL := "socks5://127.0.0.1:21084"

	entry, err := svc.getClientEntry(proxyURL, 1, 1, service.HTTPUpstreamProfileOpenAI, false, false)
	require.NoError(t, err)

	// Record one failure first.
	svc.recordOpenAIHTTP2Failure(
		service.HTTPUpstreamProfileOpenAI,
		upstreamProtocolModeOpenAIH2,
		entry.proxyKey,
		errors.New("stream error: stream ID 3; PROTOCOL_ERROR"),
	)

	// Complete a clean response body read + close -> resets the error window.
	entry.client = &http.Client{
		Transport: socks5H2FallbackRoundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(http.NoBody),
			}, nil
		}),
	}
	req, err := http.NewRequestWithContext(
		service.WithHTTPUpstreamProfile(t.Context(), service.HTTPUpstreamProfileOpenAI),
		http.MethodPost,
		"https://api.example.com/v1/responses",
		nil,
	)
	require.NoError(t, err)
	resp, err := svc.Do(req, proxyURL, 1, 1)
	require.NoError(t, err)
	_, err = io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())

	// One more failure after a clean success must NOT trigger fallback (count=1 < 2).
	svc.recordOpenAIHTTP2Failure(
		service.HTTPUpstreamProfileOpenAI,
		upstreamProtocolModeOpenAIH2,
		entry.proxyKey,
		errors.New("stream error: stream ID 5; PROTOCOL_ERROR"),
	)
	require.False(t, svc.isOpenAIHTTP2FallbackActive(entry.proxyKey))
}

func TestOpenAIHTTP2FallbackPrunesStaleEphemeralProxyEntries(t *testing.T) {
	t.Parallel()

	svc := newTestOpenAIHTTP2UpstreamService(t, 1, true)
	now := time.Now()
	staleTime := now.Add(-20 * time.Minute)

	// Seed stale entries exceeding maxOpenAIHTTP2FallbackEntries.
	for i := range maxOpenAIHTTP2FallbackEntries + 5 {
		key := fmt.Sprintf("socks5://127.0.0.1:%d", 30000+i)
		svc.openAIHTTP2Fallbacks.Store(key, &openAIHTTP2FallbackState{
			windowStart: staleTime,
			errorCount:  1,
			lastTouched: staleTime,
		})
		svc.openAIHTTP2FallbackCount.Add(1)
	}

	// Keep one actively falling back entry that must survive pruning.
	activeKey := "socks5://127.0.0.1:49999"
	svc.openAIHTTP2Fallbacks.Store(activeKey, &openAIHTTP2FallbackState{
		fallbackUntil: now.Add(5 * time.Minute),
		lastTouched:   now,
	})
	svc.openAIHTTP2FallbackCount.Add(1)

	// Adding a new failing proxy triggers stale pruning.
	triggerKey := "socks5://127.0.0.1:50000"
	svc.recordOpenAIHTTP2Failure(
		service.HTTPUpstreamProfileOpenAI,
		upstreamProtocolModeOpenAIH2,
		triggerKey,
		errors.New("stream error: stream ID 1; PROTOCOL_ERROR"),
	)

	require.True(t, svc.isOpenAIHTTP2FallbackActive(activeKey), "active fallback must survive pruning")
	require.True(t, svc.isOpenAIHTTP2FallbackActive(triggerKey), "new fallback must be active")
	require.LessOrEqual(t, svc.openAIHTTP2FallbackCount.Load(), int64(2), "stale ephemeral entries must be pruned")

	// Verify concurrent reads/writes under -race.
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			key := fmt.Sprintf("socks5://127.0.0.1:%d", 51000+idx%2)
			svc.recordOpenAIHTTP2Failure(
				service.HTTPUpstreamProfileOpenAI,
				upstreamProtocolModeOpenAIH2,
				key,
				errors.New("PROTOCOL_ERROR"),
			)
			_ = svc.isOpenAIHTTP2FallbackActive(key)
			svc.recordOpenAIHTTP2Success(service.HTTPUpstreamProfileOpenAI, upstreamProtocolModeOpenAIH2, key)
		}(i)
	}
	wg.Wait()
}
