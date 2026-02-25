package keeper_test

import (
	"testing"

	"cosmossdk.io/math"
	gethcommon "github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oracletypes "github.com/InjectiveLabs/injective-core/injective-chain/modules/oracle/types"
	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/keeper"
	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/testpeggy"
	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/types"
)

func Test_CheckRateLimit_ErrRateLimitOverflow(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)

	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		tokenAddress = gethcommon.HexToAddress("0x3b98C72760f7BBA69D62ED6F48278451251948e7")
		pythID       = gethcommon.HexToHash("0xb0057716d5917badaf911b193b12b910811c1497b5bada8d7711f758981c3773")
		decimals     = uint32(6)
	)

	// set pyth oracle
	s.App.OracleKeeper.SetPythPriceState(s.Ctx, &oracletypes.PythPriceState{
		PriceId: pythID.Hex(),
		PriceState: oracletypes.PriceState{
			Price: math.LegacyNewDec(10), // 10 USD
		},
	})

	// create a rate limit
	msg := &types.MsgCreateRateLimit{
		Authority:       s.App.GovKeeper.GetGovernanceAccount(s.Ctx).GetAddress().String(),
		TokenAddress:    tokenAddress.Hex(),
		TokenDecimals:   decimals,
		TokenPriceId:    pythID.Hex(),
		RateLimitUsd:    math.LegacyNewDec(100),
		RateLimitWindow: 100,
	}

	_, err := s.PeggyMsgServer().CreateRateLimit(s.Ctx, msg)
	require.NoError(t, err)

	quantity := math.NewInt(15)
	quantityInChainFormat := quantity.ToLegacyDec().Mul(math.LegacyNewDec(10).Power(uint64(decimals))).TruncateInt()
	withdrawal := &types.OutgoingTransferTx{
		Id:          5,
		Sender:      "inj1czaq2kfzrejhv9jh3sh5y0r8n5yfnc7l68p2jl",
		DestAddress: "0x8F25c4e9207aFb02B8A9D2CdfD4B7Fdfc7b0BfE1",
		Erc20Token: &types.ERC20Token{
			Contract: tokenAddress.Hex(),
			Amount:   quantityInChainFormat,
		},
		Erc20Fee: &types.ERC20Token{
			Contract: tokenAddress.Hex(),
			Amount:   quantityInChainFormat.MulRaw(2),
		},
	}

	assert.ErrorIs(t,
		s.App.PeggyKeeper.CheckRateLimit(s.Ctx, tokenAddress, []*types.OutgoingTransferTx{withdrawal}),
		keeper.ErrRateLimitOverflow,
	)
}

func Test_CheckRateLimit_Ok(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)

	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		tokenAddress = gethcommon.HexToAddress("0x3b98C72760f7BBA69D62ED6F48278451251948e7")
		pythID       = gethcommon.HexToHash("0xb0057716d5917badaf911b193b12b910811c1497b5bada8d7711f758981c3773")
		decimals     = uint32(6)
	)

	// set pyth oracle
	s.App.OracleKeeper.SetPythPriceState(s.Ctx, &oracletypes.PythPriceState{
		PriceId: pythID.Hex(),
		PriceState: oracletypes.PriceState{
			Price: math.LegacyNewDec(1), // 1 USD
		},
	})

	// create a rate limit
	msg := &types.MsgCreateRateLimit{
		Authority:         s.App.GovKeeper.GetGovernanceAccount(s.Ctx).GetAddress().String(),
		TokenAddress:      tokenAddress.Hex(),
		TokenDecimals:     decimals,
		TokenPriceId:      pythID.Hex(),
		RateLimitUsd:      math.LegacyNewDec(1_000_000),
		RateLimitWindow:   100,
		AbsoluteMintLimit: math.NewIntWithDecimal(1_000_000, 6),
	}

	_, err := s.PeggyMsgServer().CreateRateLimit(s.Ctx, msg)
	require.NoError(t, err)

	quantity := math.NewInt(15)
	quantityInChainFormat := quantity.ToLegacyDec().Mul(math.LegacyNewDec(10).Power(uint64(decimals))).TruncateInt()
	withdrawal := &types.OutgoingTransferTx{
		Id:          5,
		Sender:      "inj1czaq2kfzrejhv9jh3sh5y0r8n5yfnc7l68p2jl",
		DestAddress: "0x8F25c4e9207aFb02B8A9D2CdfD4B7Fdfc7b0BfE1",
		Erc20Token: &types.ERC20Token{
			Contract: tokenAddress.Hex(),
			Amount:   quantityInChainFormat,
		},
		Erc20Fee: &types.ERC20Token{
			Contract: tokenAddress.Hex(),
			Amount:   quantityInChainFormat.MulRaw(2),
		},
	}

	// add some existing batch
	batch := &types.OutgoingTxBatch{
		BatchNonce:    123,
		BatchTimeout:  10000000,
		TokenContract: tokenAddress.Hex(),
		Block:         uint64(s.Ctx.BlockHeight()),
		Transactions: []*types.OutgoingTransferTx{
			{
				Id:          4,
				Sender:      "inj1czaq2kfzrejhv9jh3sh5y0r8n5yfnc7l68p2jl",
				DestAddress: "0x8F25c4e9207aFb02B8A9D2CdfD4B7Fdfc7b0BfE1",
				Erc20Token: &types.ERC20Token{
					Contract: tokenAddress.Hex(),
					Amount:   quantityInChainFormat,
				},
				Erc20Fee: &types.ERC20Token{
					Contract: tokenAddress.Hex(),
					Amount:   quantityInChainFormat.QuoRaw(2),
				},
			},
		},
	}

	s.App.PeggyKeeper.StoreBatch(s.Ctx, batch)

	assert.NoError(t, s.App.PeggyKeeper.CheckRateLimit(s.Ctx, tokenAddress, []*types.OutgoingTransferTx{withdrawal}))
}

func Test_TrackTokenInflow(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)

	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	// create rate limit
	tokenAddress := gethcommon.HexToAddress("0x3b98C72760f7BBA69D62ED6F48278451251948e7")
	createRateLimit := &types.MsgCreateRateLimit{
		Authority:         s.App.GovKeeper.GetGovernanceAccount(s.Ctx).GetAddress().String(),
		TokenAddress:      tokenAddress.Hex(),
		TokenDecimals:     6,
		TokenPriceId:      "0xb0057716d5917badaf911b193b12b910811c1497b5bada8d7711f758981c3773",
		RateLimitUsd:      math.LegacyNewDec(100),
		RateLimitWindow:   10_000,
		AbsoluteMintLimit: math.NewIntWithDecimal(1_000_000, 6),
	}

	_, err := s.PeggyMsgServer().CreateRateLimit(s.Ctx, createRateLimit)
	require.NoError(t, err)

	deposit := &types.MsgDepositClaim{
		EventNonce:     uint64(1),
		TokenContract:  tokenAddress.Hex(),
		Amount:         math.NewInt(10000000), // 10
		EthereumSender: "0x8F25c4e9207aFb02B8A9D2CdfD4B7Fdfc7b0BfE1",
		CosmosReceiver: "inj1czaq2kfzrejhv9jh3sh5y0r8n5yfnc7l68p2jl",
		Orchestrator:   vs[0].OrchAddr.String(),
	}

	_, err = s.PeggyMsgServer().DepositClaim(s.Ctx, deposit)
	require.NoError(t, err)

	deposit.Orchestrator = vs[1].OrchAddr.String()
	_, err = s.PeggyMsgServer().DepositClaim(s.Ctx, deposit)
	require.NoError(t, err)

	deposit.Orchestrator = vs[2].OrchAddr.String()
	_, err = s.PeggyMsgServer().DepositClaim(s.Ctx, deposit)
	require.NoError(t, err)

	deposit.Orchestrator = vs[3].OrchAddr.String()
	_, err = s.PeggyMsgServer().DepositClaim(s.Ctx, deposit)
	require.NoError(t, err)

	// 4/5 validators attested, deposit is successful
	s.EndBlocker(t)

	rateLimit := s.App.PeggyKeeper.GetRateLimit(s.Ctx, tokenAddress)
	require.NotNil(t, rateLimit)
	require.Len(t, rateLimit.Transfers, 1)
	assert.Equal(t, math.NewInt(10000000), rateLimit.TotalInflow())
	assert.Equal(t, math.ZeroInt(), rateLimit.TotalOutflow())
	assert.Equal(t, deposit.Amount.BigInt().String(), s.App.PeggyKeeper.GetMintAmountERC20(s.Ctx, tokenAddress).String())
}

func Test_TrackTokenOutflow(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)

	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	// create rate limit
	tokenAddress := gethcommon.HexToAddress("0x3b98C72760f7BBA69D62ED6F48278451251948e7")
	createRateLimit := &types.MsgCreateRateLimit{
		Authority:       s.App.GovKeeper.GetGovernanceAccount(s.Ctx).GetAddress().String(),
		TokenAddress:    tokenAddress.Hex(),
		TokenDecimals:   6,
		TokenPriceId:    "0xb0057716d5917badaf911b193b12b910811c1497b5bada8d7711f758981c3773",
		RateLimitUsd:    math.LegacyNewDec(100),
		RateLimitWindow: 10_000,
	}

	_, err := s.PeggyMsgServer().CreateRateLimit(s.Ctx, createRateLimit)
	require.NoError(t, err)

	batch := &types.OutgoingTxBatch{
		BatchNonce:    1024,
		BatchTimeout:  100_000,
		TokenContract: tokenAddress.Hex(),
		Block:         uint64(s.Ctx.BlockHeight()),
		Transactions: []*types.OutgoingTransferTx{
			{
				Id:          1,
				Sender:      "",
				DestAddress: "",
				Erc20Token: &types.ERC20Token{
					Contract: tokenAddress.Hex(),
					Amount:   math.NewIntWithDecimal(10, 6),
				},
				Erc20Fee: &types.ERC20Token{
					Contract: tokenAddress.Hex(),
					Amount:   math.NewIntWithDecimal(10, 6),
				},
			},
		},
	}

	s.App.PeggyKeeper.StoreBatch(s.Ctx, batch)

	withdrawal := &types.MsgWithdrawClaim{
		EventNonce:    1,
		BlockHeight:   uint64(s.Ctx.BlockHeight()),
		BatchNonce:    1024,
		TokenContract: tokenAddress.Hex(),
		Orchestrator:  vs[0].OrchAddr.String(),
	}

	_, err = s.PeggyMsgServer().WithdrawClaim(s.Ctx, withdrawal)
	require.NoError(t, err)

	withdrawal.Orchestrator = vs[1].OrchAddr.String()
	_, err = s.PeggyMsgServer().WithdrawClaim(s.Ctx, withdrawal)
	require.NoError(t, err)

	withdrawal.Orchestrator = vs[2].OrchAddr.String()
	_, err = s.PeggyMsgServer().WithdrawClaim(s.Ctx, withdrawal)
	require.NoError(t, err)

	withdrawal.Orchestrator = vs[3].OrchAddr.String()
	_, err = s.PeggyMsgServer().WithdrawClaim(s.Ctx, withdrawal)
	require.NoError(t, err)

	// normally, this would have come in via deposit, so we "fake" it here
	alreadyMintedAmount := math.NewIntWithDecimal(1000, 6).BigInt()
	s.App.PeggyKeeper.SetMintAmountERC20(s.Ctx, tokenAddress, alreadyMintedAmount)

	// 4/5 validators attested, deposit is successful
	s.EndBlocker(t)

	rateLimit := s.App.PeggyKeeper.GetRateLimit(s.Ctx, tokenAddress)
	require.NotNil(t, rateLimit)
	require.Len(t, rateLimit.Transfers, 1)

	expectedBurnAmount := math.NewIntWithDecimal(20, 6)
	assert.Equal(t, expectedBurnAmount.String(), rateLimit.TotalOutflow().String())
	assert.Equal(t, math.ZeroInt(), rateLimit.TotalInflow())

	expectedMintAmount := alreadyMintedAmount.Sub(alreadyMintedAmount, expectedBurnAmount.BigInt())
	assert.Equal(t, expectedMintAmount.String(), s.App.PeggyKeeper.GetMintAmountERC20(s.Ctx, tokenAddress).String())
}

func Test_DeleteRateLimit(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)

	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	tokenAddress := "0x3b98C72760f7BBA69D62ED6F48278451251948e7"
	rateLimit := &types.RateLimit{
		TokenAddress:    tokenAddress,
		TokenDecimals:   6,
		TokenPriceId:    "0xb0057716d5917badaf911b193b12b910811c1497b5bada8d7711f758981c3773",
		RateLimitWindow: 10_000,
		RateLimitUsd:    math.LegacyNewDec(101),
	}

	s.App.PeggyKeeper.SetRateLimit(s.Ctx, rateLimit)
	require.NotNil(t, s.App.PeggyKeeper.GetRateLimit(s.Ctx, gethcommon.HexToAddress(tokenAddress)))

	s.App.PeggyKeeper.DeleteRateLimit(s.Ctx, gethcommon.HexToAddress(tokenAddress))
	assert.Nil(t, s.App.PeggyKeeper.GetRateLimit(s.Ctx, gethcommon.HexToAddress(tokenAddress)))
}

func Test_DoubleMaxDeposit(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)

	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	// create rate limit
	maxAmountOfTokens := math.NewIntWithDecimal(1_000_000, 6)
	tokenAddress := gethcommon.HexToAddress("0x3b98C72760f7BBA69D62ED6F48278451251948e7")
	createRateLimit := &types.MsgCreateRateLimit{
		Authority:         s.App.GovKeeper.GetGovernanceAccount(s.Ctx).GetAddress().String(),
		TokenAddress:      tokenAddress.Hex(),
		TokenDecimals:     6,
		TokenPriceId:      "0xb0057716d5917badaf911b193b12b910811c1497b5bada8d7711f758981c3773",
		RateLimitUsd:      math.LegacyNewDec(100),
		RateLimitWindow:   10_000,
		AbsoluteMintLimit: maxAmountOfTokens,
	}

	_, err := s.PeggyMsgServer().CreateRateLimit(s.Ctx, createRateLimit)
	require.NoError(t, err)

	// 1st max deposit
	deposit := &types.MsgDepositClaim{
		EventNonce:     uint64(1),
		TokenContract:  tokenAddress.Hex(),
		Amount:         maxAmountOfTokens,
		EthereumSender: "0x8F25c4e9207aFb02B8A9D2CdfD4B7Fdfc7b0BfE1",
		CosmosReceiver: "inj1czaq2kfzrejhv9jh3sh5y0r8n5yfnc7l68p2jl",
		Orchestrator:   vs[0].OrchAddr.String(),
	}

	// 2nd max deposit (possible to receive from Ethereum)
	deposit2 := &types.MsgDepositClaim{
		EventNonce:     uint64(2),
		TokenContract:  tokenAddress.Hex(),
		Amount:         maxAmountOfTokens,
		EthereumSender: "0x8F25c4e9207aFb02B8A9D2CdfD4B7Fdfc7b0BfE1",
		CosmosReceiver: "inj1czaq2kfzrejhv9jh3sh5y0r8n5yfnc7l68p2jl",
		Orchestrator:   vs[0].OrchAddr.String(),
	}

	_, err = s.PeggyMsgServer().DepositClaim(s.Ctx, deposit)
	require.NoError(t, err)

	deposit.Orchestrator = vs[1].OrchAddr.String()
	_, err = s.PeggyMsgServer().DepositClaim(s.Ctx, deposit)
	require.NoError(t, err)

	deposit.Orchestrator = vs[2].OrchAddr.String()
	_, err = s.PeggyMsgServer().DepositClaim(s.Ctx, deposit)
	require.NoError(t, err)

	deposit.Orchestrator = vs[3].OrchAddr.String()
	_, err = s.PeggyMsgServer().DepositClaim(s.Ctx, deposit)
	require.NoError(t, err)

	s.EndBlocker(t)

	_, err = s.PeggyMsgServer().DepositClaim(s.Ctx, deposit2)
	require.NoError(t, err)

	deposit2.Orchestrator = vs[1].OrchAddr.String()
	_, err = s.PeggyMsgServer().DepositClaim(s.Ctx, deposit2)
	require.NoError(t, err)

	deposit2.Orchestrator = vs[2].OrchAddr.String()
	_, err = s.PeggyMsgServer().DepositClaim(s.Ctx, deposit2)
	require.NoError(t, err)

	deposit2.Orchestrator = vs[3].OrchAddr.String()
	_, err = s.PeggyMsgServer().DepositClaim(s.Ctx, deposit2)
	require.NoError(t, err)

	handler := keeper.NewAttestationHandler(s.App.BankKeeper, s.App.PeggyKeeper)
	assert.ErrorIs(t, handler.Handle(s.Ctx, deposit2), keeper.ErrAbsoluteMintLimitOverflow)

	s.EndBlocker(t) // end blocker is a no-op
	expectedAmountOfMintedTokens := s.App.PeggyKeeper.GetMintAmountERC20(s.Ctx, tokenAddress)
	assert.Equal(t, expectedAmountOfMintedTokens.String(), maxAmountOfTokens.BigInt().String())

	supply := s.App.BankKeeper.GetSupply(s.Ctx, types.NewPeggyDenom(tokenAddress).String())
	assert.Equal(t, expectedAmountOfMintedTokens.String(), supply.Amount.BigInt().String())
}
