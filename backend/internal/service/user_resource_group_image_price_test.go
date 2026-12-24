package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrivateGroupImagePrice8K(t *testing.T) {
	const field = "image_price_8k"
	require.Equal(t, columnSpec{Kind: colFloat, Create: true, Update: true}, groupWritableColumns[field])
	svc := &UserResourceService{}
	existing := map[string]any{
		"name": "Group", "platform": PlatformGemini, "status": StatusActive,
		"subscription_type": SubscriptionTypeStandard, "rate_multiplier": 1.0,
		"image_rate_multiplier": 1.0, "video_rate_multiplier": 1.0,
		"batch_image_discount_multiplier": 0.5, "batch_image_hold_multiplier": 0.6,
		"default_validity_days": 30, "rpm_limit": 0, "peak_rate_multiplier": 1.0,
		field: 0.35,
	}
	for _, tc := range []struct {
		name    string
		payload map[string]any
		want    any
		invalid bool
	}{
		{name: "omitted", payload: map[string]any{}},
		{name: "clear", payload: map[string]any{field: nil}},
		{name: "negative clears", payload: map[string]any{field: -1.0}},
		{name: "zero price", payload: map[string]any{field: 0.0}, want: 0.0},
		{name: "custom price", payload: map[string]any{field: 0.425}, want: 0.425},
		{name: "invalid", payload: map[string]any{field: "invalid"}, invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := svc.normalizeAndValidateGroupPayload(context.Background(), 41, 1, existing, tc.payload)
			if tc.invalid {
				require.ErrorContains(t, err, field)
				return
			}
			require.NoError(t, err)
			if tc.name == "omitted" {
				require.NotContains(t, tc.payload, field)
				return
			}
			require.Contains(t, tc.payload, field)
			require.Equal(t, tc.want, tc.payload[field])
		})
	}
}
