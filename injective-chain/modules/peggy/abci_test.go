package peggy_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/ethereum/go-ethereum/common"

	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/testpeggy"
	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/types"
)

func Test_ValsetCreation_IfNotAvailable(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	pk := s.App.PeggyKeeper
	require.Len(t, pk.GetValsets(s.Ctx), 0, "there should be no valsets")

	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	assert.Len(t, pk.GetValsets(s.Ctx), 1)
}

func Test_ValsetCreation_WhenValidatorBeginsUnbonding(t *testing.T) {
	t.Parallel()

	vs := testpeggy.GetDefaultValidatorSet()
	s := testpeggy.NewTestSuite(t)
	s.SetupValidators(t, vs...)

	valsets := s.App.PeggyKeeper.GetValsets(s.Ctx)
	require.Len(t, valsets, 1)
	require.Equal(t, uint64(2), valsets[0].Nonce)

	// begin unbonding
	_, err := stakingkeeper.NewMsgServerImpl(s.App.StakingKeeper).Undelegate(
		s.Ctx,
		testpeggy.NewTestMsgUnDelegateValidator(vs[0].ValAddr, testpeggy.StakingAmount),
	)
	require.NoError(t, err)

	s.EndBlocker(t)
	assert.Len(t, s.App.PeggyKeeper.GetValsets(s.Ctx), 2)
	assert.Equal(t, uint64(3), s.App.PeggyKeeper.GetLatestValsetNonce(s.Ctx))
}

func Test_Slashing_MissingValsetConfirm_WhenBondedBeforeValset(t *testing.T) {
	t.Parallel()

	vs := testpeggy.GetDefaultValidatorSet()
	s := testpeggy.NewTestSuite(t)

	s.SetupValidators(t, vs[:3]...)
	require.Len(t, s.App.PeggyKeeper.GetValsets(s.Ctx), 1)

	// future jump
	slashingWindow := s.App.PeggyKeeper.GetParams(s.Ctx).SignedValsetsWindow
	for range slashingWindow + 1 {
		s.EndBlocker(t)
	}

	// all validators are slashed
	v, err := s.App.StakingKeeper.GetValidator(s.Ctx, vs[0].ValAddr)
	require.NoError(t, err)
	assert.True(t, v.IsJailed())
	v, err = s.App.StakingKeeper.GetValidator(s.Ctx, vs[1].ValAddr)
	require.NoError(t, err)
	assert.True(t, v.IsJailed())
	v, err = s.App.StakingKeeper.GetValidator(s.Ctx, vs[2].ValAddr)
	require.NoError(t, err)
	assert.True(t, v.IsJailed())
}

func Test_Slashing_MissingValsetConfirm_WhenUnbondingAfterValset(t *testing.T) {
	t.Parallel()

	vs := testpeggy.GetDefaultValidatorSet()
	vs = vs[:3] // lesser assertions
	s := testpeggy.NewTestSuite(t)
	s.SetupValidators(t, vs...)

	valsets := s.App.PeggyKeeper.GetValsets(s.Ctx)
	require.Len(t, valsets, 1)
	require.Len(t, valsets[0].Members, 3)

	// 1st valset is confirmed by everyone
	for _, info := range vs {
		valsetConfirm := types.NewMsgValsetConfirm(valsets[0].Nonce, info.EthAddr.Hex(), info.AccAddr, "sig")
		s.App.PeggyKeeper.SetValsetConfirm(s.Ctx, valsetConfirm)
	}

	// future jump
	slashingWindow := s.App.PeggyKeeper.GetParams(s.Ctx).SignedValsetsWindow
	for range slashingWindow / 2 {
		s.EndBlocker(t)
	}

	unbondingValidator := vs[0]
	_, err := stakingkeeper.NewMsgServerImpl(s.App.StakingKeeper).Undelegate(
		s.Ctx,
		testpeggy.NewTestMsgUnDelegateValidator(vs[0].ValAddr, testpeggy.StakingAmount),
	)
	require.NoError(t, err)
	s.EndBlocker(t)

	v, err := s.App.StakingKeeper.GetValidator(s.Ctx, unbondingValidator.ValAddr)
	require.NoError(t, err)

	// unjailing here because I don't know how to unbond a validator without getting them jailed
	consAddr, err := v.GetConsAddr()
	require.NoError(t, err)
	require.NoError(t, s.App.StakingKeeper.Unjail(s.Ctx, consAddr))

	v, err = s.App.StakingKeeper.GetValidator(s.Ctx, unbondingValidator.ValAddr)
	require.NoError(t, err)
	require.Equal(t, stakingtypes.Unbonding.String(), v.Status.String())

	valsets = s.App.PeggyKeeper.GetValsets(s.Ctx)
	require.Len(t, valsets, 2, "there should be two valsets")
	require.Len(t, valsets[0].Members, 2)
	require.Len(t, valsets[1].Members, 3)

	// everyone but the unbonding validator attests
	for _, info := range vs[1:] {
		valsetConfirm := types.NewMsgValsetConfirm(valsets[0].Nonce, info.EthAddr.Hex(), info.AccAddr, "sig")
		s.App.PeggyKeeper.SetValsetConfirm(s.Ctx, valsetConfirm)
	}

	for range slashingWindow + 1 {
		s.EndBlocker(t)
	}

	//
	v, err = s.App.StakingKeeper.GetValidator(s.Ctx, vs[1].ValAddr)
	require.NoError(t, err)
	require.False(t, v.IsJailed())

	v, err = s.App.StakingKeeper.GetValidator(s.Ctx, vs[2].ValAddr)
	require.NoError(t, err)
	require.False(t, v.IsJailed())

	// unbonding validator is still slashed
	v, err = s.App.StakingKeeper.GetValidator(s.Ctx, vs[0].ValAddr)
	require.NoError(t, err)
	assert.True(t, v.IsJailed(), "unbonding validator should be jailed")
}

func Test_Slashing_MissingBatchConfirm(t *testing.T) {
	t.Parallel()

	vs := testpeggy.GetDefaultValidatorSet()
	vs = vs[:3]
	s := testpeggy.NewTestSuite(t)
	s.SetupValidators(t, vs...)

	valsets := s.App.PeggyKeeper.GetValsets(s.Ctx)
	require.Len(t, valsets, 1)
	require.Len(t, valsets[0].Members, 3)

	// 1st valset is confirmed by everyone (otherwise they are slashed for missing their own valset)
	for _, info := range vs {
		valsetConfirm := types.NewMsgValsetConfirm(valsets[0].Nonce, info.EthAddr.Hex(), info.AccAddr, "sig")
		s.App.PeggyKeeper.SetValsetConfirm(s.Ctx, valsetConfirm)
	}

	batchToken := testpeggy.TokenContractAddrs[0]

	// First store a batch
	batch := &types.OutgoingTxBatch{
		BatchNonce:    1,
		Transactions:  []*types.OutgoingTransferTx{},
		TokenContract: batchToken,
		Block:         uint64(s.Ctx.BlockHeight()),
	}

	s.App.PeggyKeeper.StoreBatchUnsafe(s.Ctx, batch)

	// everyone but the first validator confirms batch
	for _, v := range vs[1:] {
		s.App.PeggyKeeper.SetBatchConfirm(s.Ctx, &types.MsgConfirmBatch{
			Nonce:         batch.BatchNonce,
			TokenContract: batch.TokenContract,
			EthSigner:     v.EthAddr.String(),
			Orchestrator:  v.OrchAddr.String(),
		})
	}

	s.EndBlocker(t)

	slashingWindow := s.App.PeggyKeeper.GetParams(s.Ctx).SignedBatchesWindow
	for range slashingWindow + 1 {
		s.EndBlocker(t)
	}

	v, err := s.App.StakingKeeper.Validator(s.Ctx, vs[1].ValAddr)
	require.NoError(t, err)
	require.False(t, v.IsJailed())

	v, err = s.App.StakingKeeper.Validator(s.Ctx, vs[2].ValAddr)
	require.NoError(t, err)
	require.False(t, v.IsJailed())

	v, err = s.App.StakingKeeper.Validator(s.Ctx, vs[0].ValAddr)
	require.NoError(t, err)
	require.True(t, v.IsJailed(), "first validator should be jailed")

	assert.Equal(t, batch.Block, s.App.PeggyKeeper.GetLastSlashedBatchBlock(s.Ctx))
}

func Test_ValsetEmission(t *testing.T) {
	t.Parallel()

	validators := testpeggy.GetDefaultValidatorSet()
	s := testpeggy.NewTestSuite(t)
	s.SetupValidators(t, validators...)

	// Store a validator set with a power change as the most recent validator set
	vs := s.App.PeggyKeeper.GetCurrentValset(s.Ctx)
	vs.Nonce--

	powerDelta := float64(types.BridgeValidators(vs.Members).TotalPower()) * 0.05
	vs.Members[0].Power = uint64(float64(vs.Members[0].Power) - powerDelta/2)
	vs.Members[1].Power = uint64(float64(vs.Members[1].Power) + powerDelta/2)
	s.App.PeggyKeeper.StoreValset(s.Ctx, vs)

	// EndBlocker should set a new validator set
	s.EndBlocker(t)
	require.NotNil(t, s.App.PeggyKeeper.GetValset(s.Ctx, vs.Nonce))
	require.Len(t, s.App.PeggyKeeper.GetValsets(s.Ctx), 2)
}

func Test_BatchTimeout(t *testing.T) {
	t.Parallel()

	vs := testpeggy.GetDefaultValidatorSet()
	s := testpeggy.NewTestSuite(t)
	s.SetupValidators(t, vs...)

	var (
		now                 = time.Now().UTC()
		mySender, _         = sdk.AccAddressFromBech32("inj1f2kdg34689x93cvw2y59z7y46dvz2fk8g3cggx")
		myReceiver          = common.HexToAddress("0xd041c41EA1bf0F006ADBb6d2c9ef9D425dE5eaD7")
		myTokenContractAddr = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5") // Pickle
		allVouchers         = sdk.NewCoins(types.NewERC20Token(99999, myTokenContractAddr).PeggyCoin())
	)

	params := s.App.PeggyKeeper.GetParams(s.Ctx)
	require.Greater(t, params.AverageBlockTime, uint64(0))
	require.Greater(t, params.AverageEthereumBlockTime, uint64(0))

	// mint some vouchers first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))
	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, mySender)
	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, mySender, allVouchers))

	// add some TX to the pool
	for i, v := range []uint64{1, 1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 3} {
		amount := types.NewERC20Token(uint64(i+100), myTokenContractAddr).PeggyCoin()
		fee := types.NewERC20Token(v, myTokenContractAddr).PeggyCoin()
		_, err := s.App.PeggyKeeper.AddToOutgoingPool(s.Ctx, mySender, myReceiver, amount, fee)
		require.NoError(t, err)
	}

	// when
	s.Ctx = s.Ctx.WithBlockTime(now)
	s.Ctx = s.Ctx.WithBlockHeight(250)

	// check that we can make a batch without first setting an ethereum block height
	b1, err1 := s.App.PeggyKeeper.BuildOutgoingTXBatch(s.Ctx, myTokenContractAddr, 2)
	require.NoError(t, err1)
	require.Equal(t, b1.BatchTimeout, uint64(0))

	s.App.PeggyKeeper.SetLastObservedEthereumBlockHeight(s.Ctx, 500)

	b2, err2 := s.App.PeggyKeeper.BuildOutgoingTXBatch(s.Ctx, myTokenContractAddr, 3)
	require.NoError(t, err2)

	// make sure the batches got stored in the first place
	gotFirstBatch := s.App.PeggyKeeper.GetOutgoingTXBatch(s.Ctx, common.HexToAddress(b1.TokenContract), b1.BatchNonce)
	require.NotNil(t, gotFirstBatch)
	gotSecondBatch := s.App.PeggyKeeper.GetOutgoingTXBatch(s.Ctx, common.HexToAddress(b2.TokenContract), b2.BatchNonce)
	require.NotNil(t, gotSecondBatch)

	// when, way into the future
	s.Ctx = s.Ctx.WithBlockTime(now)
	s.Ctx = s.Ctx.WithBlockHeight(9)

	b3, err2 := s.App.PeggyKeeper.BuildOutgoingTXBatch(s.Ctx, myTokenContractAddr, 50)
	require.NoError(t, err2)

	s.EndBlocker(t)

	// this had a timeout of zero should be deleted.
	gotFirstBatch = s.App.PeggyKeeper.GetOutgoingTXBatch(s.Ctx, common.HexToAddress(b1.TokenContract), b1.BatchNonce)
	require.Nil(t, gotFirstBatch)
	// make sure the end blocker does not delete these, as the block height has not officially
	// been updated by a relay event
	gotSecondBatch = s.App.PeggyKeeper.GetOutgoingTXBatch(s.Ctx, common.HexToAddress(b2.TokenContract), b2.BatchNonce)
	require.NotNil(t, gotSecondBatch)
	gotThirdBatch := s.App.PeggyKeeper.GetOutgoingTXBatch(s.Ctx, common.HexToAddress(b3.TokenContract), b3.BatchNonce)
	require.NotNil(t, gotThirdBatch)

	s.App.PeggyKeeper.SetLastObservedEthereumBlockHeight(s.Ctx, 5000)
	s.EndBlocker(t)

	// make sure the end blocker does delete these, as we've got a new Ethereum block height
	gotFirstBatch = s.App.PeggyKeeper.GetOutgoingTXBatch(s.Ctx, common.HexToAddress(b1.TokenContract), b1.BatchNonce)
	require.Nil(t, gotFirstBatch)
	gotSecondBatch = s.App.PeggyKeeper.GetOutgoingTXBatch(s.Ctx, common.HexToAddress(b2.TokenContract), b2.BatchNonce)
	require.Nil(t, gotSecondBatch)
	gotThirdBatch = s.App.PeggyKeeper.GetOutgoingTXBatch(s.Ctx, common.HexToAddress(b3.TokenContract), b3.BatchNonce)
	require.NotNil(t, gotThirdBatch)
}

func Test_LastEventForNewValidator(t *testing.T) {
	t.Parallel()

	var (
		vs = testpeggy.GetDefaultValidatorSet()
		s  = testpeggy.NewTestSuite(t)

		sender      = common.HexToAddress("0xf9613b532673Cc223aBa451dFA8539B87e1F666D")
		receiver, _ = sdk.AccAddressFromBech32("inj14hj2tavq8fpesdwxxcu44rty3hh90vhujaxlnz")

		amount, _ = math.NewIntFromString("50000000000000000000") // 50 ETH
		myErc20   = types.ERC20Token{
			Amount:   amount,
			Contract: "0x0bc529c00c6401aef6d220be8c6ea1667f6ad93e",
		}
	)

	s.SetupValidators(t, vs...)

	// 4 validators attest to a deposit event
	for _, v := range vs {
		_, err := s.PeggyMsgServer().DepositClaim(s.Ctx, &types.MsgDepositClaim{
			Orchestrator:   v.OrchAddr.String(),
			EventNonce:     1,
			TokenContract:  myErc20.Contract,
			Amount:         myErc20.Amount,
			EthereumSender: sender.Hex(),
			CosmosReceiver: receiver.String(),
			BlockHeight:    123456,
		})
		require.NoError(t, err)
	}

	s.EndBlocker(t)

	// create new validator
	newValInfo := testpeggy.GenerateNewValidatorInfo()
	s.AddAnotherValidator(t, newValInfo)

	// new validator's last claim matches attestation
	lastEvent := s.App.PeggyKeeper.GetLastEventByValidator(s.Ctx, newValInfo.ValAddr)
	assert.Equal(t, uint64(1), lastEvent.EthereumEventNonce)
	assert.Equal(t, uint64(123456), lastEvent.EthereumEventHeight)
}

func Test_BadPeggyDepositGoesToSegregatedWallet(t *testing.T) {
	t.Parallel()

	var (
		vs               = testpeggy.GetDefaultValidatorSet()
		segregatedWallet = sdk.MustAccAddressFromBech32("inj1k76gksekskykj5q5dv4tj5squf8fw307nkl99n")
		badSender        = common.HexToAddress("0x199d5ed7f45f4ee35960cf22eade2076e95b253f")
		tokenContract    = common.HexToAddress("0x0bc529c00c6401aef6d220be8c6ea1667f6ad93e")
		deposit          = types.NewERC20Token(1000, tokenContract)
	)

	// setup the app
	s := testpeggy.NewTestSuite(t)

	// setup validators
	s.SetupValidators(t, vs...)

	// set module params seg wallet
	params := s.App.PeggyKeeper.GetParams(s.Ctx)
	params.SegregatedWalletAddress = segregatedWallet.String()
	s.App.PeggyKeeper.SetParams(s.Ctx, params)

	// update blacklist
	s.App.PeggyKeeper.SetEthereumBlacklistAddress(s.Ctx, badSender)

	depositClaim := &types.MsgDepositClaim{
		EventNonce:     1,
		BlockHeight:    101,
		TokenContract:  tokenContract.Hex(),
		Amount:         deposit.Amount,
		EthereumSender: badSender.Hex(),
		CosmosReceiver: "inj1dzqd00lfd4y4qy2pxa0dsdwzfnmsu27hgttswz",
	}

	// attest deposit claims for each val
	for _, v := range vs {
		depositClaim.Orchestrator = v.OrchAddr.String()
		_, err := s.PeggyMsgServer().DepositClaim(s.Ctx, depositClaim)
		require.NoError(t, err)
	}

	// do the end blocker and observe wallet got funds
	s.EndBlocker(t)

	segregatedWalletBalance := s.App.BankKeeper.GetBalance(s.Ctx, segregatedWallet, types.PeggyDenomString(tokenContract))
	assert.Equal(t, segregatedWalletBalance.Amount.String(), math.NewInt(1000).String())
}

func Test_RefreshRateLimits(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)

	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	// set some rate limit with outdated transfers
	var (
		tokenContract      = "0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5"
		tokenDecimals      = uint32(6)
		pythID             = "0xb0057716d5917badaf911b193b12b910811c1497b5bada8d7711f758981c3773"
		window             = uint64(100)
		limitUSD           = math.LegacyMustNewDecFromStr("100.123")
		currentBlockNumber = uint64(s.Ctx.BlockHeight())
	)

	transfers := []*types.BridgeTransfer{
		{
			Amount:      math.NewInt(10),
			BlockNumber: currentBlockNumber,
			IsDeposit:   false,
		},
		{
			Amount:      math.NewInt(20),
			BlockNumber: currentBlockNumber,
			IsDeposit:   true,
		},
		{
			Amount:      math.NewInt(30),
			BlockNumber: currentBlockNumber + 50,
			IsDeposit:   true,
		},
	}

	rateLimit := &types.RateLimit{
		TokenAddress:    tokenContract,
		TokenDecimals:   tokenDecimals,
		TokenPriceId:    pythID,
		RateLimitWindow: window,
		RateLimitUsd:    limitUSD,
		Transfers:       transfers,
	}

	s.App.PeggyKeeper.SetRateLimit(s.Ctx, rateLimit)

	// time jump
	s.Ctx = s.Ctx.WithBlockHeight(int64(currentBlockNumber + window + 1))
	s.EndBlocker(t)

	rateLimits := s.App.PeggyKeeper.GetRateLimits(s.Ctx)
	require.Len(t, rateLimits, 1)
	require.Len(t, rateLimits[0].Transfers, 1)
	assert.Equal(t, transfers[2], rateLimits[0].Transfers[0])
}

func Test_Slashing_ValidatorWasInValidatorSet(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()

	s.SetupValidators(t, vs...)

	valsets := s.App.PeggyKeeper.GetValsets(s.Ctx)
	require.Len(t, valsets, 1)

	valsetNonce := valsets[0].GetHeight()

	sk := s.App.StakingKeeper
	slashVal, err := sk.GetValidator(s.Ctx, vs[0].ValAddr)
	require.NoError(t, err)

	// bonded -> unbonding -> bonded
	undelegate := stakingtypes.NewMsgUndelegate(
		vs[0].AccAddr.String(),
		vs[0].ValAddr.String(),
		sdk.NewCoin("stake", slashVal.Tokens),
	)

	_, err = stakingkeeper.NewMsgServerImpl(s.App.StakingKeeper).Undelegate(s.Ctx, undelegate)
	require.NoError(t, err)

	slashVal, err = sk.BeginUnbondingValidator(s.Ctx, slashVal)
	require.NoError(t, err)

	s.Ctx = s.Ctx.WithBlockTime(slashVal.UnbondingTime.Add(1 * time.Second))
	s.EndBlocker(t)

	slashVal, err = sk.GetValidator(s.Ctx, vs[0].ValAddr)
	require.NoError(t, err)
	require.Equal(t, stakingtypes.Bonded.String(), slashVal.Status.String())

	// now what validator is bonded again, it's new start height will be
	// greater than the height of the valset this validator was part off originally
	cons, err := slashVal.GetConsAddr()
	require.NoError(t, err)
	si, err := s.App.SlashingKeeper.GetValidatorSigningInfo(s.Ctx, cons)
	require.NoError(t, err)

	require.Less(t, valsetNonce, uint64(si.StartHeight), "new validator start height should be greater than old valset height")

	// no we just trigger the slashing
	params := s.App.PeggyKeeper.GetParams(s.Ctx)
	params.SignedValsetsWindow = 10 // shorten test time
	s.App.PeggyKeeper.SetParams(s.Ctx, params)

	for range params.SignedValsetsWindow + 1 {
		s.EndBlocker(t)
	}

	slashVal, err = sk.GetValidator(s.Ctx, vs[0].ValAddr)
	require.NoError(t, err)

	assert.True(t, slashVal.IsJailed())
}
