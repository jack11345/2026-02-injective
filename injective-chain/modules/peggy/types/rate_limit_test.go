package types_test

import (
	"testing"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/assert"

	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/types"
	chaintypes "github.com/InjectiveLabs/injective-core/injective-chain/types"
)

func init() {
	sdkConfig := sdk.GetConfig()
	chaintypes.SetBech32Prefixes(sdkConfig)
	chaintypes.SetBip44CoinType(sdkConfig)
}

func Test_RateLimit(t *testing.T) {
	t.Parallel()

	rateLimit := &types.RateLimit{
		Transfers: []*types.BridgeTransfer{
			{
				Amount:    math.NewInt(10),
				IsDeposit: true,
			},
			{
				Amount:    math.NewInt(30),
				IsDeposit: false,
			},
		},
	}

	t.Run("total inflow", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, math.NewInt(10), rateLimit.TotalInflow())
	})

	t.Run("total outflow", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, math.NewInt(30), rateLimit.TotalOutflow())
	})
}

func Test_ValidateBasic_MsgCreateRateLimit(t *testing.T) {
	t.Parallel()

	t.Run("invalid authority address", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgCreateRateLimit{
			Authority: "abcd123",
		}

		assert.ErrorContains(t, msg.ValidateBasic(), "invalid authority address")
	})

	t.Run("invalid token_address", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgCreateRateLimit{
			Authority:    "inj1wd94qyepnu8y62hcvkfhwya94juhx9dx8aeedv",
			TokenAddress: "definitely_not_an_address",
		}

		assert.ErrorContains(t, msg.ValidateBasic(), "invalid token_address")
	})

	t.Run("token_decimals cannot be zero", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgCreateRateLimit{
			Authority:     "inj1wd94qyepnu8y62hcvkfhwya94juhx9dx8aeedv",
			TokenAddress:  "0xA588C66983a81e800Db4dF74564F09f91c026351",
			TokenDecimals: 0,
		}

		assert.ErrorContains(t, msg.ValidateBasic(), "token_decimals cannot be zero")
	})

	t.Run("invalid token_price_id", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgCreateRateLimit{
			Authority:     "inj1wd94qyepnu8y62hcvkfhwya94juhx9dx8aeedv",
			TokenAddress:  "0xA588C66983a81e800Db4dF74564F09f91c026351",
			TokenDecimals: 6,
			TokenPriceId:  "not_pyth_id",
		}

		assert.ErrorContains(t, msg.ValidateBasic(), "invalid token_price_id")
	})

	t.Run("rate_limit_usd cannot be zero", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgCreateRateLimit{
			Authority:     "inj1wd94qyepnu8y62hcvkfhwya94juhx9dx8aeedv",
			TokenAddress:  "0xA588C66983a81e800Db4dF74564F09f91c026351",
			TokenPriceId:  "0xff61491a931112ddf1bd8147cd1b641375f79f5825126d665480874634fd0ace",
			TokenDecimals: 6,
		}

		assert.ErrorContains(t, msg.ValidateBasic(), "rate_limit_usd cannot be zero")
	})

	t.Run("absolute_mint_limit cannot be zero", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgCreateRateLimit{
			Authority:       "inj1wd94qyepnu8y62hcvkfhwya94juhx9dx8aeedv",
			TokenAddress:    "0xA588C66983a81e800Db4dF74564F09f91c026351",
			TokenPriceId:    "0xff61491a931112ddf1bd8147cd1b641375f79f5825126d665480874634fd0ace",
			TokenDecimals:   6,
			RateLimitUsd:    math.LegacyNewDec(100),
			RateLimitWindow: 100_000,
		}

		assert.ErrorContains(t, msg.ValidateBasic(), "absolute_mint_limit cannot be zero")
	})

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgCreateRateLimit{
			Authority:         "inj1wd94qyepnu8y62hcvkfhwya94juhx9dx8aeedv",
			TokenAddress:      "0xA588C66983a81e800Db4dF74564F09f91c026351",
			TokenPriceId:      "0xff61491a931112ddf1bd8147cd1b641375f79f5825126d665480874634fd0ace",
			TokenDecimals:     6,
			RateLimitUsd:      math.LegacyNewDec(100),
			RateLimitWindow:   100_000,
			AbsoluteMintLimit: math.NewIntWithDecimal(1_000_000, 6),
		}

		assert.NoError(t, msg.ValidateBasic())
	})
}

func Test_ValidateBasic_MsgUpdateRateLimit(t *testing.T) {
	t.Parallel()

	t.Run("invalid authority address", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgUpdateRateLimit{
			Authority: "abcd123",
		}

		assert.ErrorContains(t, msg.ValidateBasic(), "invalid authority address")
	})

	t.Run("invalid token_address", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgUpdateRateLimit{
			Authority:    "inj1wd94qyepnu8y62hcvkfhwya94juhx9dx8aeedv",
			TokenAddress: "definitely_not_an_address",
		}

		assert.ErrorContains(t, msg.ValidateBasic(), "invalid token_address")
	})

	t.Run("invalid new_token_price_id", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgUpdateRateLimit{
			Authority:       "inj1wd94qyepnu8y62hcvkfhwya94juhx9dx8aeedv",
			TokenAddress:    "0xA588C66983a81e800Db4dF74564F09f91c026351",
			NewTokenPriceId: "not_pyth_id",
		}

		assert.ErrorContains(t, msg.ValidateBasic(), "invalid new_token_price_id")
	})

	t.Run("new_rate_limit_usd cannot be zero", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgUpdateRateLimit{
			Authority:       "inj1wd94qyepnu8y62hcvkfhwya94juhx9dx8aeedv",
			TokenAddress:    "0xA588C66983a81e800Db4dF74564F09f91c026351",
			NewTokenPriceId: "0xff61491a931112ddf1bd8147cd1b641375f79f5825126d665480874634fd0ace",
			NewRateLimitUsd: math.LegacyZeroDec(),
		}

		assert.ErrorContains(t, msg.ValidateBasic(), "new_rate_limit_usd cannot be zero")
	})

	t.Run("new_rate_limit_window cannot be zero ", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgUpdateRateLimit{
			Authority:          "inj1wd94qyepnu8y62hcvkfhwya94juhx9dx8aeedv",
			TokenAddress:       "0xA588C66983a81e800Db4dF74564F09f91c026351",
			NewTokenPriceId:    "0xff61491a931112ddf1bd8147cd1b641375f79f5825126d665480874634fd0ace",
			NewRateLimitUsd:    math.LegacyNewDec(100),
			NewRateLimitWindow: 0,
		}

		assert.ErrorContains(t, msg.ValidateBasic(), "new_rate_limit_window cannot be zero")
	})

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgUpdateRateLimit{
			Authority:          "inj1wd94qyepnu8y62hcvkfhwya94juhx9dx8aeedv",
			TokenAddress:       "0xA588C66983a81e800Db4dF74564F09f91c026351",
			NewTokenPriceId:    "0xff61491a931112ddf1bd8147cd1b641375f79f5825126d665480874634fd0ace",
			NewRateLimitUsd:    math.LegacyNewDec(100),
			NewRateLimitWindow: 1_000_000,
		}

		assert.NoError(t, msg.ValidateBasic())
	})
}

func Test_ValidateBasic_MsgRemoveRateLimit(t *testing.T) {
	t.Parallel()

	t.Run("invalid authority address", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgRemoveRateLimit{
			Authority: "abcd123",
		}

		assert.ErrorContains(t, msg.ValidateBasic(), "invalid authority address")
	})

	t.Run("invalid token_address", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgRemoveRateLimit{
			Authority:    "inj1wd94qyepnu8y62hcvkfhwya94juhx9dx8aeedv",
			TokenAddress: "definitely_not_an_address",
		}

		assert.ErrorContains(t, msg.ValidateBasic(), "invalid token_address")
	})

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		msg := &types.MsgRemoveRateLimit{
			Authority:    "inj1wd94qyepnu8y62hcvkfhwya94juhx9dx8aeedv",
			TokenAddress: "0xA588C66983a81e800Db4dF74564F09f91c026351",
		}

		assert.NoError(t, msg.ValidateBasic())
	})
}
