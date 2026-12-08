package service

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func userOllamaPricingPayload() map[string]any {
	return map[string]any{
		"name": "owned ollama", "platform": PlatformOllamaCloud, "type": AccountTypeAPIKey,
		"credentials": map[string]any{"api_key": "fixture"},
		"extra":       map[string]any{"allowed_models": []string{"gpt-oss:120b"}},
		"status":      StatusActive, "schedulable": true,
		"concurrency": 1, "priority": 1, "rate_multiplier": 1.0,
	}
}

func TestUserResourceOllamaPricingRejectsCreateBeforeStorage(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	svc := NewUserResourceService(db, nil, nil, nil)
	svc.billingService = NewBillingService(&config.Config{}, nil)
	payload := userOllamaPricingPayload()
	payload["extra"] = map[string]any{"allowed_models": []string{"unpriced-private-model"}}

	_, err = svc.CreateAccount(context.Background(), 41, payload)
	requireModelPricingMissing(t, err, "unpriced-private-model")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserResourceOllamaPricingUpdateMatchesAdminPolicy(t *testing.T) {
	svc := NewUserResourceService(nil, nil, nil, nil)
	svc.billingService = NewBillingService(&config.Config{}, nil)
	ctx := context.Background()

	t.Run("priced create", func(t *testing.T) {
		require.NoError(t, svc.normalizeAndValidateAccountPayload(ctx, 41, nil, userOllamaPricingPayload()))
	})
	t.Run("new mapped target", func(t *testing.T) {
		payload := map[string]any{"credentials": map[string]any{
			"api_key": "fixture", "model_mapping": map[string]any{"alias": "unpriced-private-model"},
		}}
		err := svc.normalizeAndValidateAccountPayload(ctx, 41, userOllamaPricingPayload(), payload)
		requireModelPricingMissing(t, err, "unpriced-private-model")
	})
	t.Run("unchanged legacy model set", func(t *testing.T) {
		existing := userOllamaPricingPayload()
		existing["extra"] = map[string]any{}
		require.NoError(t, svc.normalizeAndValidateAccountPayload(ctx, 41, existing, map[string]any{"name": "renamed"}))
	})
	t.Run("enabling unpriced account", func(t *testing.T) {
		existing := userOllamaPricingPayload()
		existing["schedulable"] = false
		existing["extra"] = map[string]any{"allowed_models": []string{"unpriced-private-model"}}
		err := svc.normalizeAndValidateAccountPayload(ctx, 41, existing, map[string]any{"schedulable": true})
		requireModelPricingMissing(t, err, "unpriced-private-model")
	})
}
