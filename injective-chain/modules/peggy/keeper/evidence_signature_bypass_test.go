package keeper_test

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"cosmossdk.io/math"
	cmtproto "github.com/cometbft/cometbft/api/cometbft/types/v1"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	"github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	stake "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/ethereum/go-ethereum/crypto"

	injapp "github.com/InjectiveLabs/injective-core/injective-chain/app"
	peggytypes "github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/types"
)

// Copied from the original Immunefi bug report
func Test_RepeatedSlashPoC_Fixed(t *testing.T) {
	t.Parallel()

	app := injapp.Setup(false, sims.AppOptionsMap{
		flags.FlagHome: t.TempDir(), // enables parallel execution of tests (wasm VM)
	})
	require.NotNil(t, app)
	require.NotNil(t, app.BaseApp)

	header := cmtproto.Header{Height: 1}
	ctx := app.BaseApp.NewUncachedContext(false, header)

	peggyParams := peggytypes.DefaultParams()
	peggyParams.PeggyId = "defaultpeggyid"
	app.PeggyKeeper.SetParams(ctx, peggyParams)

	valPriv := secp256k1.GenPrivKey()
	valPub := valPriv.PubKey()
	valAddr := sdk.ValAddress(valPub.Address())

	initTokens := sdk.NewCoins(sdk.NewCoin("inj", math.NewInt(1_000_000_000_000)))
	err := app.BankKeeper.MintCoins(ctx, "mint", initTokens)
	require.NoError(t, err)
	err = app.BankKeeper.SendCoinsFromModuleToModule(ctx, "mint", stake.BondedPoolName, initTokens)
	require.NoError(t, err)

	validator, err := stake.NewValidator(valAddr.String(), valPub, stake.Description{})
	require.NoError(t, err)
	validator, _ = validator.AddTokensFromDel(math.NewInt(1_000_000_000_000))
	require.NoError(t, err)

	validator = validator.UpdateStatus(stake.Bonded)
	require.NoError(t, app.StakingKeeper.SetValidator(ctx, validator))
	require.NoError(t, app.StakingKeeper.SetValidatorByConsAddr(ctx, validator))
	require.NoError(t, app.StakingKeeper.SetValidatorByPowerIndex(ctx, validator))

	err = app.DistrKeeper.SetValidatorHistoricalRewards(ctx, valAddr, 0,
		distrtypes.NewValidatorHistoricalRewards(sdk.DecCoins{}, 1))
	require.NoError(t, err)

	err = app.DistrKeeper.SetValidatorCurrentRewards(ctx, valAddr,
		distrtypes.NewValidatorCurrentRewards(sdk.DecCoins{}, 1))
	require.NoError(t, err)

	err = app.DistrKeeper.SetValidatorAccumulatedCommission(ctx, valAddr,
		distrtypes.InitialValidatorAccumulatedCommission())
	require.NoError(t, err)

	_, err = app.EndBlocker(ctx)
	require.NoError(t, err)
	_, err = app.Commit()
	require.NoError(t, err)

	ethPriv, _ := crypto.GenerateKey()
	ethAddr := crypto.PubkeyToAddress(ethPriv.PublicKey)
	app.PeggyKeeper.SetEthAddressForValidator(ctx, valAddr, ethAddr)

	valset := &peggytypes.Valset{
		Nonce: 1,
		Members: []*peggytypes.BridgeValidator{
			{
				Power:           1,
				EthereumAddress: ethAddr.Hex(),
			},
		},
		RewardAmount: math.NewInt(0),
		RewardToken:  "0x0000000000000000000000000000000000000000",
	}
	peggyID := app.PeggyKeeper.GetPeggyID(ctx)
	checkHash := valset.GetCheckpoint(peggyID)

	sigBytes, err := peggytypes.NewEthereumSignature(checkHash, ethPriv)
	require.NoError(t, err)
	sigBytes[64] += 27 // convert 0/1 → 27/28 expected on‑chain
	sigHex := hex.EncodeToString(sigBytes)

	annie, err := types.NewAnyWithValue(valset)
	require.NoError(t, err)

	msg := &peggytypes.MsgSubmitBadSignatureEvidence{
		Subject:   annie,
		Signature: sigHex,
		Sender:    sdk.AccAddress(valPriv.PubKey().Address()).String(),
	}

	submit := func(h int64) error {
		header := cmtproto.Header{Height: h}
		newCtx := app.BaseApp.NewUncachedContext(false, header)
		return app.PeggyKeeper.CheckBadSignatureEvidence(newCtx, msg)
	}

	require.NoError(t, submit(2))
	assert.Error(t, submit(3), "validator got slashed twice")
}

func Test_FakeCheckpoint_SignatureBypass(t *testing.T) {
	t.Parallel()

	app := injapp.Setup(false, sims.AppOptionsMap{
		flags.FlagHome: t.TempDir(), // enables parallel execution of tests (wasm VM)
	})
	require.NotNil(t, app)
	require.NotNil(t, app.BaseApp)

	header := cmtproto.Header{Height: 1}
	ctx := app.BaseApp.NewUncachedContext(false, header)

	peggyParams := peggytypes.DefaultParams()
	peggyParams.PeggyId = "defaultpeggyid"
	app.PeggyKeeper.SetParams(ctx, peggyParams)

	valPriv := secp256k1.GenPrivKey()
	valPub := valPriv.PubKey()
	valAddr := sdk.ValAddress(valPub.Address())

	initTokens := sdk.NewCoins(sdk.NewCoin("inj", math.NewInt(1_000_000_000_000)))
	err := app.BankKeeper.MintCoins(ctx, "mint", initTokens)
	require.NoError(t, err)
	err = app.BankKeeper.SendCoinsFromModuleToModule(ctx, "mint", stake.BondedPoolName, initTokens)
	require.NoError(t, err)

	validator, err := stake.NewValidator(valAddr.String(), valPub, stake.Description{})
	require.NoError(t, err)
	validator, _ = validator.AddTokensFromDel(math.NewInt(1_000_000_000_000))
	require.NoError(t, err)

	validator = validator.UpdateStatus(stake.Bonded)
	require.NoError(t, app.StakingKeeper.SetValidator(ctx, validator))
	require.NoError(t, app.StakingKeeper.SetValidatorByConsAddr(ctx, validator))
	require.NoError(t, app.StakingKeeper.SetValidatorByPowerIndex(ctx, validator))

	err = app.DistrKeeper.SetValidatorHistoricalRewards(ctx, valAddr, 0,
		distrtypes.NewValidatorHistoricalRewards(sdk.DecCoins{}, 1))
	require.NoError(t, err)

	err = app.DistrKeeper.SetValidatorCurrentRewards(ctx, valAddr,
		distrtypes.NewValidatorCurrentRewards(sdk.DecCoins{}, 1))
	require.NoError(t, err)

	err = app.DistrKeeper.SetValidatorAccumulatedCommission(ctx, valAddr,
		distrtypes.InitialValidatorAccumulatedCommission())
	require.NoError(t, err)

	_, err = app.EndBlocker(ctx)
	require.NoError(t, err)
	_, err = app.Commit()
	require.NoError(t, err)

	ethPriv, _ := crypto.GenerateKey()
	ethAddr := crypto.PubkeyToAddress(ethPriv.PublicKey)
	app.PeggyKeeper.SetEthAddressForValidator(ctx, valAddr, ethAddr)

	valset := &peggytypes.Valset{
		Nonce: 1,
		Members: []*peggytypes.BridgeValidator{
			{
				Power:           1,
				EthereumAddress: ethAddr.Hex(),
			},
		},
		RewardAmount: math.NewInt(0),
		RewardToken:  "0x0000000000000000000000000000000000000000",
	}
	peggyID := app.PeggyKeeper.GetPeggyID(ctx)
	checkHash := valset.GetCheckpoint(peggyID)

	sigBytes, err := peggytypes.NewEthereumSignature(checkHash, ethPriv)
	require.NoError(t, err)

	annie, err := types.NewAnyWithValue(valset)
	require.NoError(t, err)

	// first time slashing
	msg := &peggytypes.MsgSubmitBadSignatureEvidence{
		Subject:   annie,
		Signature: hex.EncodeToString(sigBytes),
		Sender:    sdk.AccAddress(valPriv.PubKey().Address()).String(),
	}

	require.NoError(t, app.PeggyKeeper.CheckBadSignatureEvidence(ctx, msg), "validator should be slashed")

	sigBytes[64] += 27 // now we try again but with a modified sig

	msg = &peggytypes.MsgSubmitBadSignatureEvidence{
		Subject:   annie,
		Signature: hex.EncodeToString(sigBytes),
		Sender:    sdk.AccAddress(valPriv.PubKey().Address()).String(),
	}

	assert.ErrorContains(t, app.PeggyKeeper.CheckBadSignatureEvidence(ctx, msg), "validator already slashed")
}
