package service

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVideoReadDirectHTTPAppliesOwnershipNetworkPolicy(t *testing.T) {
	requireOwnershipNetworkPolicy(t, func() *Account {
		return &Account{ID: 1010, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Concurrency: 1}
	}, func(account *Account, upstream HTTPUpstream) error {
		req, err := http.NewRequest(http.MethodPost, "https://chatgpt.com/backend-api/ps/mcp", nil)
		require.NoError(t, err)
		svc := &OpenAIGatewayService{httpUpstream: upstream}
		_, err = svc.doOpenAIVideoDirectHTTP(req, "", account, false)
		return err
	})
}
