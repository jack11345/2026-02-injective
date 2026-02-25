// injective-core/injective-chain/modules/peggy/testpeggy/poc_test.go

package testpeggy

import (
	"testing"
	"time"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/suite"

	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy"
	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/keeper"
	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/types"
)

type TestPocSuite struct {
	suite.Suite
	Input          TestInput
	Denom          string
	TokenContract  common.Address
	CosmosSender   sdk.AccAddress
	EthSender      common.Address
	Orchestrator   sdk.AccAddress
	Validator      sdk.ValAddress
	EthereumHeight uint64
	Ctx            sdk.Context
	BlockHandler   *peggy.BlockHandler
	MsgServer      types.MsgServer
	Validators     []ValidatorInfo
}

func (t *TestPocSuite) NewMsgSendToEth(amount sdkmath.Int, fee sdkmath.Int) *types.MsgSendToEth {
	msg := &types.MsgSendToEth{
		Sender:    t.CosmosSender.String(),
		EthDest:   t.EthSender.Hex(),
		Amount:    sdk.NewCoin(t.Denom, amount),
		BridgeFee: sdk.NewCoin(t.Denom, fee),
	}
	err := msg.ValidateBasic()
	t.Require().NoError(err)
	return msg
}

func (t *TestPocSuite) NewMsgDepositClaim(eventNonce uint64, amount sdkmath.Int) *types.MsgDepositClaim {
	msg := &types.MsgDepositClaim{
		EventNonce:     eventNonce,
		TokenContract:  t.TokenContract.Hex(),
		Amount:         amount,
		EthereumSender: t.EthSender.Hex(),
		CosmosReceiver: t.CosmosSender.String(),
		BlockHeight:    t.EthereumHeight,
		Orchestrator:   t.Orchestrator.String(),
		Data:           "",
	}
	err := msg.ValidateBasic()
	t.Require().NoError(err)
	return msg
}

func (t *TestPocSuite) AdvanceBlocks() {
	ctx := t.Ctx
	t.BlockHandler.EndBlocker(ctx)
	blockHeight := ctx.BlockHeight() + (10 - (ctx.BlockHeight() % 10))
	t.Ctx = ctx.WithBlockHeight(blockHeight)
	t.EthereumHeight += 5
}

func (t *TestPocSuite) SetupTest() {
	t.Input = CreateTestEnv(t.T())
	t.EthSender = EthAddrs[1]
	t.CosmosSender = AccAddrs[1]
	t.Orchestrator = AccAddrs[0]
	t.Validator = ValAddrs[0]
	t.TokenContract = common.HexToAddress("0x0000000000000000000000000000000000000023")
	t.Denom = types.PeggyDenomString(t.TokenContract)
	t.EthereumHeight = 22000000
	t.Ctx = t.Input.Context.WithBlockHeight(int64(10000000)).WithBlockTime(time.Now())
	t.Input.PeggyKeeper.SetParams(t.Ctx, types.DefaultParams())
	t.Validators = GetDefaultValidatorSet()
	t.BlockHandler = peggy.NewBlockHandler(t.Input.PeggyKeeper)
	t.MsgServer = keeper.NewMsgServerImpl(t.Input.PeggyKeeper)
	t.SetupValidators(t.Validators...)
	t.AdvanceBlocks()
}

func (t *TestPocSuite) SetupValidators(validatorInfos ...ValidatorInfo) {

	// Set the params for our modules
	t.Require().NoError(t.Input.StakingKeeper.SetParams(t.Ctx, TestingStakeParams))

	stakingMsgSrv := stakingkeeper.NewMsgServerImpl(&t.Input.StakingKeeper)

	// Initialize each of the validators
	for _, info := range validatorInfos {
		// Initialize the account for the key
		acc := t.Input.AccountKeeper.NewAccount(t.Ctx, authtypes.NewBaseAccount(
			info.AccAddr,
			info.PubKey,
			0,
			0,
		))

		// Set the balance for the account
		t.Require().NoError(t.Input.BankKeeper.MintCoins(t.Ctx, minttypes.ModuleName, InitCoins))
		t.Require().NoError(t.Input.BankKeeper.SendCoinsFromModuleToAccount(t.Ctx, minttypes.ModuleName, acc.GetAddress(), InitCoins))

		// Set the account in state
		t.Input.AccountKeeper.SetAccount(t.Ctx, acc)

		// Create a validator for that account using some of the tokens in the account
		// and the staking handler
		_, err := stakingMsgSrv.CreateValidator(t.Ctx, NewTestMsgCreateValidator(
			info.ValAddr,
			info.ConsKey,
			StakingAmount,
		))
		t.Require().NoError(err)
	}

	// Run the staking endblocker to ensure valset is correct in state
	_, err := t.Input.StakingKeeper.EndBlocker(t.Ctx)
	t.Require().NoError(err)

	// Register orch/eth addresses for each validator
	for _, info := range validatorInfos {
		_, err := t.MsgServer.SetOrchestratorAddresses(t.Ctx, &types.MsgSetOrchestratorAddresses{
			Sender:       info.AccAddr.String(),
			Orchestrator: info.OrchAddr.String(),
			EthAddress:   info.EthAddr.String(),
		})
		t.Require().NoError(err)
	}
}

func (t *TestPocSuite) AttestDepositClaim(eventNonce uint64, amount sdkmath.Int) {
	for _, val := range t.Validators {
		msg := &types.MsgDepositClaim{
			EventNonce:     eventNonce,
			TokenContract:  t.TokenContract.Hex(),
			Amount:         amount,
			EthereumSender: t.EthSender.Hex(),
			CosmosReceiver: t.CosmosSender.String(),
			BlockHeight:    t.EthereumHeight,
			Orchestrator:   val.OrchAddr.String(),
			Data:           "",
		}
		err := msg.ValidateBasic()
		t.Require().NoError(err)

		_, err = t.MsgServer.DepositClaim(t.Ctx, msg)
		t.Require().NoError(err)
	}
}

func (t *TestPocSuite) TestFeeOverflowInRequestBatch() {
	maxSupply, ok := sdkmath.NewIntFromString("115792089237316195423570985008687907853269984665640564039457584007913129639935")
	t.Require().True(ok)

	t.AttestDepositClaim(1, sdkmath.NewInt(2))
	t.AdvanceBlocks()

	_, err := t.MsgServer.SendToEth(t.Ctx, t.NewMsgSendToEth(sdkmath.OneInt(), sdkmath.OneInt()))
	t.Require().NoError(err)
	t.AdvanceBlocks()

	_, err = t.MsgServer.RequestBatch(t.Ctx, &types.MsgRequestBatch{
		Orchestrator: t.Orchestrator.String(),
		Denom:        t.Denom,
	})
	t.Require().NoError(err)
	t.AdvanceBlocks()

	t.AttestDepositClaim(2, maxSupply)
	t.AdvanceBlocks()

	_, err = t.MsgServer.SendToEth(t.Ctx, t.NewMsgSendToEth(sdkmath.OneInt(), maxSupply.Sub(sdkmath.OneInt())))
	t.Require().NoError(err)
	t.AdvanceBlocks()

	t.AttestDepositClaim(3, maxSupply)
	t.AdvanceBlocks()

	_, err = t.MsgServer.SendToEth(t.Ctx, t.NewMsgSendToEth(sdkmath.OneInt(), maxSupply.Sub(sdkmath.OneInt())))
	t.Require().NoError(err)
	t.AdvanceBlocks()

	_, err = t.MsgServer.RequestBatch(t.Ctx, &types.MsgRequestBatch{
		Orchestrator: t.Orchestrator.String(),
		Denom:        t.Denom,
	})

	_, err = t.MsgServer.RequestBatch(t.Ctx, &types.MsgRequestBatch{
		Orchestrator: t.Orchestrator.String(),
		Denom:        t.Denom,
	})
	t.Require().ErrorContains(err, "integer overflow")

	cosmosCoinDenom := t.Input.PeggyKeeper.GetCosmosCoinDenom(t.Ctx)
	coinsToMint := sdk.NewCoins(sdk.NewCoin(cosmosCoinDenom, sdkmath.NewInt(10)))
	t.Input.BankKeeper.MintCoins(t.Ctx, minttypes.ModuleName, coinsToMint)
	t.Input.BankKeeper.SendCoinsFromModuleToAccount(t.Ctx, minttypes.ModuleName, t.CosmosSender, coinsToMint)
	t.AdvanceBlocks()

	msg := &types.MsgSendToEth{
		Sender:    t.CosmosSender.String(),
		EthDest:   t.EthSender.Hex(),
		Amount:    sdk.NewCoin(cosmosCoinDenom, sdkmath.OneInt()),
		BridgeFee: sdk.NewCoin(cosmosCoinDenom, sdkmath.OneInt()),
	}
	err = msg.ValidateBasic()
	t.Require().NoError(err)

	_, err = t.MsgServer.SendToEth(t.Ctx, msg)
	t.Require().NoError(err)
	t.AdvanceBlocks()

	_, err = t.MsgServer.RequestBatch(t.Ctx, &types.MsgRequestBatch{
		Orchestrator: t.Orchestrator.String(),
		Denom:        cosmosCoinDenom,
	})
	t.Require().NoError(err)
	t.AdvanceBlocks()

	msg = &types.MsgSendToEth{
		Sender:    t.CosmosSender.String(),
		EthDest:   t.EthSender.Hex(),
		Amount:    sdk.NewCoin(cosmosCoinDenom, sdkmath.OneInt()),
		BridgeFee: sdk.NewCoin(cosmosCoinDenom, sdkmath.NewInt(2)),
	}
	err = msg.ValidateBasic()
	t.Require().NoError(err)

	_, err = t.MsgServer.SendToEth(t.Ctx, msg)
	t.Require().NoError(err)
	t.AdvanceBlocks()

	_, err = t.MsgServer.RequestBatch(t.Ctx, &types.MsgRequestBatch{
		Orchestrator: t.Orchestrator.String(),
		Denom:        cosmosCoinDenom,
	})
	t.Require().NoError(err)
}

func Test_PocFullSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(TestPocSuite))
}
