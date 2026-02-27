package peggy_test

import (
	"bytes"
	"testing"
	"time"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	. "github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy"
	peggykeeper "github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/keeper"
	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/testpeggy"
	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/types"

	v040auth "github.com/cosmos/cosmos-sdk/x/auth/migrations/v1"
)

func Test_HandleMsgSendToEth(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		userCosmosAddr, _           = sdk.AccAddressFromBech32("inj12t9868urj32x458n9cjc09zpdxmc4svtxrq3hj")
		blockTime                   = time.Date(2020, 9, 14, 15, 20, 10, 0, time.UTC)
		blockHeight           int64 = 200
		denom                       = "peggy0xB5E9944950C97acab395a324716D186632789712"
		startingCoinAmount, _       = math.NewIntFromString("150000000000000000000") // 150 ETH worth, required to reach above u64 limit (which is about 18 ETH)
		sendAmount, _               = math.NewIntFromString("50000000000000000000")  // 50 ETH
		feeAmount, _                = math.NewIntFromString("5000000000000000000")   // 5 ETH
		startingCoins               = sdk.Coins{sdk.NewCoin(denom, startingCoinAmount)}
		sendingCoin                 = sdk.NewCoin(denom, sendAmount)
		feeCoin                     = sdk.NewCoin(denom, feeAmount)
		ethDestination              = "0x3c9289da00b02dC623d0D8D907619890301D26d4"
	)

	// we start by depositing some funds into the users balance to send

	h := peggykeeper.NewMsgServerImpl(s.App.PeggyKeeper)

	s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, startingCoins)
	s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, userCosmosAddr, startingCoins)
	balance1 := s.App.BankKeeper.GetAllBalances(s.Ctx, userCosmosAddr)
	assert.Equal(t, sdk.Coins{sdk.NewCoin(denom, startingCoinAmount)}, balance1)

	// send some coins
	msg := &types.MsgSendToEth{
		Sender:    userCosmosAddr.String(),
		EthDest:   ethDestination,
		Amount:    sendingCoin,
		BridgeFee: feeCoin}
	s.Ctx = s.Ctx.WithBlockTime(blockTime).WithBlockHeight(blockHeight)
	_, err := h.SendToEth(s.Ctx, msg)
	require.NoError(t, err)
	balance2 := s.App.BankKeeper.GetAllBalances(s.Ctx, userCosmosAddr)
	assert.Equal(t, sdk.Coins{sdk.NewCoin(denom, startingCoinAmount.Sub(sendAmount).Sub(feeAmount))}, balance2)

	// do the same thing again and make sure it works twice
	msg1 := &types.MsgSendToEth{
		Sender:    userCosmosAddr.String(),
		EthDest:   ethDestination,
		Amount:    sendingCoin,
		BridgeFee: feeCoin}
	s.Ctx = s.Ctx.WithBlockTime(blockTime).WithBlockHeight(blockHeight)
	_, err1 := h.SendToEth(s.Ctx, msg1)
	require.NoError(t, err1)
	balance3 := s.App.BankKeeper.GetAllBalances(s.Ctx, userCosmosAddr)
	finalAmount3 := startingCoinAmount.Sub(sendAmount).Sub(sendAmount).Sub(feeAmount).Sub(feeAmount)
	assert.Equal(t, sdk.Coins{sdk.NewCoin(denom, finalAmount3)}, balance3)

	// now we should be out of coins and error
	msg2 := &types.MsgSendToEth{
		Sender:    userCosmosAddr.String(),
		EthDest:   ethDestination,
		Amount:    sendingCoin,
		BridgeFee: feeCoin}
	s.Ctx = s.Ctx.WithBlockTime(blockTime).WithBlockHeight(blockHeight)
	_, err2 := h.SendToEth(s.Ctx, msg2)
	require.Error(t, err2)
	balance4 := s.App.BankKeeper.GetAllBalances(s.Ctx, userCosmosAddr)
	assert.Equal(t, sdk.Coins{sdk.NewCoin(denom, finalAmount3)}, balance4)
}

func Test_MsgDepositClaimSingleValidator(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		myOrchestratorAddr, _ = sdk.AccAddressFromBech32("inj1rgmw7dlgwqpwwf3j8zy4qvg9zkvtgeuy568fff")
		myCosmosAddr, _       = sdk.AccAddressFromBech32("inj1l0zxkd8tkam0tvg68uqh7xvym79mtw8329vd43")
		myValAddr             = sdk.ValAddress(myOrchestratorAddr) // revisit when proper mapping is impl in keeper
		myNonce               = uint64(1)
		anyETHAddr            = "0xf9613b532673Cc223aBa451dFA8539B87e1F666D"
		tokenETHAddr          = "0x0bc529c00c6401aef6d220be8c6ea1667f6ad93e"
		myBlockTime           = time.Date(2020, 9, 14, 15, 20, 10, 0, time.UTC)
		amountA, _            = math.NewIntFromString("50000000000000000000")  // 50 ETH
		amountB, _            = math.NewIntFromString("100000000000000000000") // 100 ETH
	)

	s.App.PeggyKeeper.StakingKeeper = testpeggy.NewStakingKeeperMock(myValAddr)
	s.App.PeggyKeeper.SetOrchestratorValidator(s.Ctx, myValAddr, myOrchestratorAddr)
	h := peggykeeper.NewMsgServerImpl(s.App.PeggyKeeper)

	myErc20 := types.ERC20Token{
		Amount:   amountA,
		Contract: tokenETHAddr,
	}

	ethClaim := types.MsgDepositClaim{
		EventNonce:     myNonce,
		TokenContract:  myErc20.Contract,
		Amount:         myErc20.Amount,
		EthereumSender: anyETHAddr,
		CosmosReceiver: myCosmosAddr.String(),
		Orchestrator:   myOrchestratorAddr.String(),
		Data:           "",
	}

	// when
	s.Ctx = s.Ctx.WithBlockTime(myBlockTime)
	_, err := h.DepositClaim(s.Ctx, &ethClaim)
	NewBlockHandler(s.App.PeggyKeeper).EndBlocker(s.Ctx)
	require.NoError(t, err)

	// and attestation persisted
	a := s.App.PeggyKeeper.GetAttestation(s.Ctx, myNonce, ethClaim.ClaimHash())
	require.NotNil(t, a)
	// and vouchers added to the account
	balance := s.App.BankKeeper.GetAllBalances(s.Ctx, myCosmosAddr)
	assert.Equal(t, sdk.Coins{sdk.NewCoin("peggy0x0bc529c00C6401aEF6D220BE8C6Ea1667F6Ad93e", amountA)}, balance)

	// Test to reject duplicate deposit
	// when
	s.Ctx = s.Ctx.WithBlockTime(myBlockTime)
	_, err = h.DepositClaim(s.Ctx, &ethClaim)
	NewBlockHandler(s.App.PeggyKeeper).EndBlocker(s.Ctx)
	// then
	require.Error(t, err)
	balance = s.App.BankKeeper.GetAllBalances(s.Ctx, myCosmosAddr)
	assert.Equal(t, sdk.Coins{sdk.NewCoin("peggy0x0bc529c00C6401aEF6D220BE8C6Ea1667F6Ad93e", amountA)}, balance)

	// Test to reject skipped nonce
	ethClaim = types.MsgDepositClaim{
		EventNonce:     uint64(3),
		TokenContract:  tokenETHAddr,
		Amount:         amountA,
		EthereumSender: anyETHAddr,
		CosmosReceiver: myCosmosAddr.String(),
		Orchestrator:   myOrchestratorAddr.String(),
	}

	// when
	s.Ctx = s.Ctx.WithBlockTime(myBlockTime)
	_, err = h.DepositClaim(s.Ctx, &ethClaim)
	NewBlockHandler(s.App.PeggyKeeper).EndBlocker(s.Ctx)
	// then
	require.Error(t, err)
	balance = s.App.BankKeeper.GetAllBalances(s.Ctx, myCosmosAddr)
	assert.Equal(t, sdk.Coins{sdk.NewCoin("peggy0x0bc529c00C6401aEF6D220BE8C6Ea1667F6Ad93e", amountA)}, balance)

	// Test to finally accept consecutive nonce
	ethClaim = types.MsgDepositClaim{
		EventNonce:     uint64(2),
		Amount:         amountA,
		TokenContract:  tokenETHAddr,
		EthereumSender: anyETHAddr,
		CosmosReceiver: myCosmosAddr.String(),
		Orchestrator:   myOrchestratorAddr.String(),
	}

	// when
	s.Ctx = s.Ctx.WithBlockTime(myBlockTime)
	_, err = h.DepositClaim(s.Ctx, &ethClaim)
	NewBlockHandler(s.App.PeggyKeeper).EndBlocker(s.Ctx)

	// then
	require.NoError(t, err)
	balance = s.App.BankKeeper.GetAllBalances(s.Ctx, myCosmosAddr)
	assert.Equal(t, sdk.Coins{sdk.NewCoin("peggy0x0bc529c00C6401aEF6D220BE8C6Ea1667F6Ad93e", amountB)}, balance)
}

func Test_MsgDepositClaimsMultiValidator(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		orchestratorAddr1, _ = sdk.AccAddressFromBech32("inj1f2kdg34689x93cvw2y59z7y46dvz2fk8g3cggx")
		orchestratorAddr2, _ = sdk.AccAddressFromBech32("inj13c0m2t3hmaqp43rw0t97utvy5dc7ckte8f9tea")
		orchestratorAddr3, _ = sdk.AccAddressFromBech32("inj12t9868urj32x458n9cjc09zpdxmc4svtxrq3hj")
		myCosmosAddr, _      = sdk.AccAddressFromBech32("inj1dqryh824u0w7p6ajk2gsr29tgj6d0nkfwsgs46")
		valAddr1             = sdk.ValAddress(orchestratorAddr1) // revisit when proper mapping is impl in keeper
		valAddr2             = sdk.ValAddress(orchestratorAddr2) // revisit when proper mapping is impl in keeper
		valAddr3             = sdk.ValAddress(orchestratorAddr3) // revisit when proper mapping is impl in keeper
		myNonce              = uint64(1)
		anyETHAddr           = common.HexToAddress("0xf9613b532673cc223aba451dfa8539b87e1f666d")
		tokenETHAddr         = common.HexToAddress("0x0bc529c00c6401aef6d220be8c6ea1667f6ad93e")
		myBlockTime          = time.Date(2020, 9, 14, 15, 20, 10, 0, time.UTC)
	)

	s.App.PeggyKeeper.StakingKeeper = testpeggy.NewStakingKeeperMock(valAddr1, valAddr2, valAddr3)
	s.App.PeggyKeeper.SetOrchestratorValidator(s.Ctx, valAddr1, orchestratorAddr1)
	s.App.PeggyKeeper.SetOrchestratorValidator(s.Ctx, valAddr2, orchestratorAddr2)
	s.App.PeggyKeeper.SetOrchestratorValidator(s.Ctx, valAddr3, orchestratorAddr3)
	h := peggykeeper.NewMsgServerImpl(s.App.PeggyKeeper)

	myErc20 := types.ERC20Token{
		Amount:   math.NewInt(12),
		Contract: tokenETHAddr.Hex(),
	}

	ethClaim1 := types.MsgDepositClaim{
		EventNonce:     myNonce,
		TokenContract:  myErc20.Contract,
		Amount:         myErc20.Amount,
		EthereumSender: anyETHAddr.Hex(),
		CosmosReceiver: myCosmosAddr.String(),
		Orchestrator:   orchestratorAddr1.String(),
	}
	ethClaim2 := types.MsgDepositClaim{
		EventNonce:     myNonce,
		TokenContract:  myErc20.Contract,
		Amount:         myErc20.Amount,
		EthereumSender: anyETHAddr.Hex(),
		CosmosReceiver: myCosmosAddr.String(),
		Orchestrator:   orchestratorAddr2.String(),
	}
	ethClaim3 := types.MsgDepositClaim{
		EventNonce:     myNonce,
		TokenContract:  myErc20.Contract,
		Amount:         myErc20.Amount,
		EthereumSender: anyETHAddr.Hex(),
		CosmosReceiver: myCosmosAddr.String(),
		Orchestrator:   orchestratorAddr3.String(),
	}

	// when
	s.Ctx = s.Ctx.WithBlockTime(myBlockTime)
	_, err := h.DepositClaim(s.Ctx, &ethClaim1)
	NewBlockHandler(s.App.PeggyKeeper).EndBlocker(s.Ctx)
	require.NoError(t, err)
	// and attestation persisted
	a1 := s.App.PeggyKeeper.GetAttestation(s.Ctx, myNonce, ethClaim1.ClaimHash())
	require.NotNil(t, a1)
	// and vouchers not yet added to the account
	balance1 := s.App.BankKeeper.GetAllBalances(s.Ctx, myCosmosAddr)
	assert.NotEqual(t, sdk.Coins{sdk.NewInt64Coin("peggy0x0bc529c00C6401aEF6D220BE8C6Ea1667F6Ad93e", 12)}, balance1)

	// when
	s.Ctx = s.Ctx.WithBlockTime(myBlockTime)
	_, err = h.DepositClaim(s.Ctx, &ethClaim2)
	NewBlockHandler(s.App.PeggyKeeper).EndBlocker(s.Ctx)
	require.NoError(t, err)

	// and attestation persisted
	a2 := s.App.PeggyKeeper.GetAttestation(s.Ctx, myNonce, ethClaim1.ClaimHash())
	require.NotNil(t, a2)
	// and vouchers now added to the account
	balance2 := s.App.BankKeeper.GetAllBalances(s.Ctx, myCosmosAddr)
	assert.Equal(t, sdk.Coins{sdk.NewInt64Coin("peggy0x0bc529c00C6401aEF6D220BE8C6Ea1667F6Ad93e", 12)}, balance2)

	// when
	s.Ctx = s.Ctx.WithBlockTime(myBlockTime)
	_, err = h.DepositClaim(s.Ctx, &ethClaim3)
	NewBlockHandler(s.App.PeggyKeeper).EndBlocker(s.Ctx)
	require.NoError(t, err)

	// and attestation persisted
	a3 := s.App.PeggyKeeper.GetAttestation(s.Ctx, myNonce, ethClaim1.ClaimHash())
	require.NotNil(t, a3)
	// and no additional added to the account
	balance3 := s.App.BankKeeper.GetAllBalances(s.Ctx, myCosmosAddr)
	assert.Equal(t, sdk.Coins{sdk.NewInt64Coin("peggy0x0bc529c00C6401aEF6D220BE8C6Ea1667F6Ad93e", 12)}, balance3)
}

func Test_MsgSetOrchestratorAddresses(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		ethAddress                             = common.HexToAddress("0xb462864E395d88d6bc7C5dd5F3F5eb4cc2599255")
		cosmosAddress           sdk.AccAddress = bytes.Repeat([]byte{0x1}, v040auth.AddrLen)
		validatorAccountAddress sdk.AccAddress = bytes.Repeat([]byte{0x2}, v040auth.AddrLen)
		blockTime                              = time.Date(2020, 9, 14, 15, 20, 10, 0, time.UTC)
		blockHeight             int64          = 200
	)
	validatorAddr := sdk.ValAddress(validatorAccountAddress)

	s.App.PeggyKeeper.StakingKeeper = testpeggy.NewStakingKeeperMock(validatorAddr)
	h := peggykeeper.NewMsgServerImpl(s.App.PeggyKeeper)
	s.Ctx = s.Ctx.WithBlockTime(blockTime)

	msg := types.NewMsgSetOrchestratorAddress(validatorAccountAddress, cosmosAddress, ethAddress)
	s.Ctx = s.Ctx.WithBlockTime(blockTime).WithBlockHeight(blockHeight)
	_, err := h.SetOrchestratorAddresses(s.Ctx, msg)
	require.NoError(t, err)

	getEthAddress, _ := s.App.PeggyKeeper.GetEthAddressByValidator(s.Ctx, validatorAddr)
	assert.Equal(t, ethAddress, getEthAddress)

	getOrchestratorValidator, _ := s.App.PeggyKeeper.GetOrchestratorValidator(s.Ctx, cosmosAddress)
	assert.Equal(t, validatorAddr, getOrchestratorValidator)
}

func Test_DepositClaimRejectsAlreadyObservedNonce(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)

	var (
		orchestratorAddr1, _ = sdk.AccAddressFromBech32("inj1f2kdg34689x93cvw2y59z7y46dvz2fk8g3cggx")
		orchestratorAddr2, _ = sdk.AccAddressFromBech32("inj13c0m2t3hmaqp43rw0t97utvy5dc7ckte8f9tea")
		validatorAddr1       = sdk.ValAddress(orchestratorAddr1)
		validatorAddr2       = sdk.ValAddress(orchestratorAddr2)
		receiverAddr, _      = sdk.AccAddressFromBech32("inj1dqryh824u0w7p6ajk2gsr29tgj6d0nkfwsgs46")
	)

	s.App.PeggyKeeper.StakingKeeper = testpeggy.NewStakingKeeperWeightedMock(
		testpeggy.MockStakingValidatorData{Operator: validatorAddr1, Power: 100},
		testpeggy.MockStakingValidatorData{Operator: validatorAddr2, Power: 1},
	)
	s.App.PeggyKeeper.SetOrchestratorValidator(s.Ctx, validatorAddr1, orchestratorAddr1)
	s.App.PeggyKeeper.SetOrchestratorValidator(s.Ctx, validatorAddr2, orchestratorAddr2)

	firstClaim := &types.MsgDepositClaim{
		EventNonce:     1,
		TokenContract:  "0x0bc529c00c6401aef6d220be8c6ea1667f6ad93e",
		Amount:         math.NewInt(1),
		EthereumSender: "0xf9613b532673Cc223aBa451dFA8539B87e1F666D",
		CosmosReceiver: receiverAddr.String(),
		Orchestrator:   orchestratorAddr1.String(),
	}

	_, err := s.PeggyMsgServer().DepositClaim(s.Ctx, firstClaim)
	require.NoError(t, err)
	NewBlockHandler(s.App.PeggyKeeper).EndBlocker(s.Ctx)

	claim := &types.MsgDepositClaim{
		EventNonce:     1,
		TokenContract:  "0x0bc529c00c6401aef6d220be8c6ea1667f6ad93e",
		Amount:         math.NewInt(1),
		EthereumSender: "0xf9613b532673Cc223aBa451dFA8539B87e1F666D",
		CosmosReceiver: receiverAddr.String(),
		Orchestrator:   orchestratorAddr2.String(),
	}

	_, err = s.PeggyMsgServer().DepositClaim(s.Ctx, claim)
	require.ErrorIs(t, err, types.ErrOutdated)
}
