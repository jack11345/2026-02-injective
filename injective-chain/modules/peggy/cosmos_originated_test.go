package peggy_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	gethcommon "github.com/ethereum/go-ethereum/common"

	peggykeeper "github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/keeper"
	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/testpeggy"
	peggytypes "github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/types"
)

// Have the validators put in a erc20<>denom relation with ERC20DeployedEvent
// Send some coins of that denom into the cosmos module
// Check that the coins are locked, not burned
// Have the validators put in a deposit event for that ERC20
// Check that the coins are unlocked and sent to the right account

func Test_CosmosOriginated(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	s.SetupValidators(t, testpeggy.GetDefaultValidatorSet()...)
	s.App.PeggyKeeper.SetParams(s.Ctx, testpeggy.TestingPeggyParams)

	myOrchestratorAddr, _ := sdk.AccAddressFromBech32("inj1f2kdg34689x93cvw2y59z7y46dvz2fk8g3cggx")
	myValAddr := sdk.ValAddress(myOrchestratorAddr) // revisit when proper mapping is impl in keeper

	erc20 := gethcommon.HexToAddress(testpeggy.TestingPeggyParams.CosmosCoinErc20Contract)
	denom := "inj"

	s.App.PeggyKeeper.StakingKeeper = testpeggy.NewStakingKeeperMock(myValAddr)
	s.App.PeggyKeeper.SetOrchestratorValidator(s.Ctx, myValAddr, myOrchestratorAddr)
	h := peggykeeper.NewMsgServerImpl(s.App.PeggyKeeper)

	s.App.BankKeeper.SetDenomMetaData(s.Ctx, banktypes.Metadata{
		Description: "The native staking token of the Injective chain.",
		DenomUnits: []*banktypes.DenomUnit{
			{Denom: "inj", Exponent: uint32(18), Aliases: []string{}},
		},
		Base:    "inj",
		Display: "inj",
	})

	var (
		myNonce = uint64(1)
	)

	ethClaim := peggytypes.MsgERC20DeployedClaim{
		CosmosDenom:   denom,
		TokenContract: erc20.Hex(),
		Name:          "inj",
		Symbol:        "inj",
		Decimals:      18,
		EventNonce:    myNonce,
		Orchestrator:  myOrchestratorAddr.String(),
	}

	_, err := h.ERC20DeployedClaim(s.Ctx, &ethClaim)
	require.NoError(t, err)

	s.EndBlocker(t)

	// check if attestation persisted
	attestation := s.App.PeggyKeeper.GetAttestation(s.Ctx, myNonce, ethClaim.ClaimHash())
	require.NotNil(t, attestation)

	// check if erc20<>denom relation added to db
	isCosmosOriginated, gotERC20, err := s.App.PeggyKeeper.DenomToERC20Lookup(s.Ctx, denom)

	require.NoError(t, err)
	assert.False(t, isCosmosOriginated)

	isCosmosOriginated, gotDenom := s.App.PeggyKeeper.ERC20ToDenomLookup(s.Ctx, erc20)
	assert.False(t, isCosmosOriginated)

	assert.Equal(t, denom, gotDenom)
	assert.Equal(t, erc20, gotERC20)

	var (
		userCosmosAddr, _ = sdk.AccAddressFromBech32("inj1dqryh824u0w7p6ajk2gsr29tgj6d0nkfwsgs46")
		//denom              = "inj"
		startingCoinAmount = sdkmath.NewIntFromUint64(150)
		sendAmount         = sdkmath.NewIntFromUint64(50)
		feeAmount          = sdkmath.NewIntFromUint64(5)
		startingCoins      = sdk.Coins{sdk.NewCoin(denom, startingCoinAmount)}
		sendingCoin        = sdk.NewCoin(denom, sendAmount)
		feeCoin            = sdk.NewCoin(denom, feeAmount)
		ethDestination     = gethcommon.HexToAddress("0x3c9289da00b02dC623d0D8D907619890301D26d4")
	)

	// we start by depositing some funds into the users balance to send
	s.App.BankKeeper.MintCoins(s.Ctx, peggytypes.ModuleName, startingCoins)
	s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, peggytypes.ModuleName, userCosmosAddr, startingCoins)
	balance1 := s.App.BankKeeper.GetAllBalances(s.Ctx, userCosmosAddr)
	assert.Equal(t, sdk.Coins{sdk.NewCoin(denom, startingCoinAmount)}, balance1)

	// send some coins
	msg := &peggytypes.MsgSendToEth{
		Sender:    userCosmosAddr.String(),
		EthDest:   ethDestination.Hex(),
		Amount:    sendingCoin,
		BridgeFee: feeCoin,
	}

	peggyAddr := s.App.AccountKeeper.GetModuleAddress(peggytypes.ModuleName)
	prevBalance := s.App.BankKeeper.GetAllBalances(s.Ctx, peggyAddr)

	_, err = h.SendToEth(s.Ctx, msg)
	require.NoError(t, err)

	// Check that user balance has gone down
	balance2 := s.App.BankKeeper.GetAllBalances(s.Ctx, userCosmosAddr)
	assert.Equal(t, sdk.Coins{sdk.NewCoin(denom, startingCoinAmount.Sub(sendAmount).Sub(feeAmount))}, balance2)

	// Check that peggy balance has not gone up as tokens are burnt

	assert.Equal(t,
		prevBalance,
		s.App.BankKeeper.GetAllBalances(s.Ctx, peggyAddr),
	)
}
