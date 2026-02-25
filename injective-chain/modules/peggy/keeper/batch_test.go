package keeper_test

import (
	"math/rand"
	"reflect"
	"testing"
	"time"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/testpeggy"
	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/types"
)

func Test_Batches(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		now                 = time.Now().UTC()
		mySender, _         = sdk.AccAddressFromBech32("inj1f2kdg34689x93cvw2y59z7y46dvz2fk8g3cggx")
		myReceiver          = common.HexToAddress("0xd041c41EA1bf0F006ADBb6d2c9ef9D425dE5eaD7")
		myTokenContractAddr = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5") // Pickle
		allVouchers         = sdk.NewCoins(
			types.NewERC20Token(99999, myTokenContractAddr).PeggyCoin(),
		)
	)

	// mint some voucher first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))
	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, mySender)

	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, mySender, allVouchers))

	s.App.PeggyKeeper.SetLastOutgoingPoolID(s.Ctx, uint64(0))
	s.App.PeggyKeeper.SetLastOutgoingBatchID(s.Ctx, uint64(0))
	// CREATE FIRST BATCH
	// ==================

	// add some TX to the pool
	for i, v := range []uint64{2, 3, 2, 1} {
		amount := types.NewERC20Token(uint64(i+100), myTokenContractAddr).PeggyCoin()
		fee := types.NewERC20Token(v, myTokenContractAddr).PeggyCoin()
		_, err := s.App.PeggyKeeper.AddToOutgoingPool(s.Ctx, mySender, myReceiver, amount, fee)
		require.NoError(t, err)
	}

	// when
	s.Ctx = s.Ctx.WithBlockTime(now)

	// tx batch size is 2, so that some of them stay behind
	firstBatch, err := s.App.PeggyKeeper.BuildOutgoingTXBatch(s.Ctx, myTokenContractAddr, 2)
	require.NoError(t, err)

	// then batch is persisted
	gotFirstBatch := s.App.PeggyKeeper.GetOutgoingTXBatch(s.Ctx, common.HexToAddress(firstBatch.TokenContract), firstBatch.BatchNonce)
	require.NotNil(t, gotFirstBatch)

	expFirstBatch := &types.OutgoingTxBatch{
		BatchNonce: 1,
		Transactions: []*types.OutgoingTransferTx{
			{
				Id:          2,
				Erc20Fee:    types.NewERC20Token(3, myTokenContractAddr),
				Sender:      mySender.String(),
				DestAddress: myReceiver.Hex(),
				Erc20Token:  types.NewERC20Token(101, myTokenContractAddr),
			},
			{
				Id:          1,
				Erc20Fee:    types.NewERC20Token(2, myTokenContractAddr),
				Sender:      mySender.String(),
				DestAddress: myReceiver.Hex(),
				Erc20Token:  types.NewERC20Token(100, myTokenContractAddr),
			},
		},
		TokenContract: myTokenContractAddr.Hex(),
		Block:         1234567,
	}
	expFirstBatch.Block = gotFirstBatch.Block // this gets determined during execution
	require.Equal(t, expFirstBatch.String(), gotFirstBatch.String())

	// and verify remaining available Tx in the pool
	var gotUnbatchedTx []*types.OutgoingTransferTx
	s.App.PeggyKeeper.IterateOutgoingPoolByFee(s.Ctx, myTokenContractAddr, func(_ uint64, tx *types.OutgoingTransferTx) bool {
		gotUnbatchedTx = append(gotUnbatchedTx, tx)
		return false
	})
	expUnbatchedTx := []*types.OutgoingTransferTx{
		{
			Id:          3,
			Erc20Fee:    types.NewERC20Token(2, myTokenContractAddr),
			Sender:      mySender.String(),
			DestAddress: myReceiver.Hex(),
			Erc20Token:  types.NewERC20Token(102, myTokenContractAddr),
		},
		{
			Id:          4,
			Erc20Fee:    types.NewERC20Token(1, myTokenContractAddr),
			Sender:      mySender.String(),
			DestAddress: myReceiver.Hex(),
			Erc20Token:  types.NewERC20Token(103, myTokenContractAddr),
		},
	}
	assert.Equal(t, expUnbatchedTx, gotUnbatchedTx)

	// CREATE SECOND, MORE PROFITABLE BATCH
	// ====================================

	// add some more TX to the pool to create a more profitable batch
	for i, v := range []uint64{4, 5} {

		amount := types.NewERC20Token(uint64(i+100), myTokenContractAddr).PeggyCoin()
		fee := types.NewERC20Token(v, myTokenContractAddr).PeggyCoin()
		_, err = s.App.PeggyKeeper.AddToOutgoingPool(s.Ctx, mySender, myReceiver, amount, fee)
		require.NoError(t, err)
	}

	// create the more profitable batch
	s.Ctx = s.Ctx.WithBlockTime(now)
	// tx batch size is 2, so that some of them stay behind
	secondBatch, err := s.App.PeggyKeeper.BuildOutgoingTXBatch(s.Ctx, myTokenContractAddr, 2)
	require.NoError(t, err)

	// check that the more profitable batch has the right txs in it
	expSecondBatch := &types.OutgoingTxBatch{
		BatchNonce: 2,
		Transactions: []*types.OutgoingTransferTx{
			{
				Id:          6,
				Erc20Fee:    types.NewERC20Token(5, myTokenContractAddr),
				Sender:      mySender.String(),
				DestAddress: myReceiver.Hex(),
				Erc20Token:  types.NewERC20Token(101, myTokenContractAddr),
			},
			{
				Id:          5,
				Erc20Fee:    types.NewERC20Token(4, myTokenContractAddr),
				Sender:      mySender.String(),
				DestAddress: myReceiver.Hex(),
				Erc20Token:  types.NewERC20Token(100, myTokenContractAddr),
			},
		},
		TokenContract: myTokenContractAddr.Hex(),
		Block:         1234567,
	}
	expSecondBatch.Block = secondBatch.Block
	require.Equal(t, expSecondBatch.String(), secondBatch.String())

	// EXECUTE THE MORE PROFITABLE BATCH
	// =================================

	// Execute the batch
	s.App.PeggyKeeper.OutgoingTxBatchExecuted(s.Ctx, common.HexToAddress(secondBatch.TokenContract), secondBatch.BatchNonce)
	// check batch has been deleted
	gotSecondBatch := s.App.PeggyKeeper.GetOutgoingTXBatch(s.Ctx, common.HexToAddress(secondBatch.TokenContract), secondBatch.BatchNonce)
	require.Nil(t, gotSecondBatch)

	// check that txs from first batch have been freed
	gotUnbatchedTx = nil
	s.App.PeggyKeeper.IterateOutgoingPoolByFee(s.Ctx, myTokenContractAddr, func(_ uint64, tx *types.OutgoingTransferTx) bool {
		gotUnbatchedTx = append(gotUnbatchedTx, tx)
		return false
	})
	expUnbatchedTx = []*types.OutgoingTransferTx{
		{
			Id:          2,
			Erc20Fee:    types.NewERC20Token(3, myTokenContractAddr),
			Sender:      mySender.String(),
			DestAddress: myReceiver.Hex(),
			Erc20Token:  types.NewERC20Token(101, myTokenContractAddr),
		},
		{
			Id:          1,
			Erc20Fee:    types.NewERC20Token(2, myTokenContractAddr),
			Sender:      mySender.String(),
			DestAddress: myReceiver.Hex(),
			Erc20Token:  types.NewERC20Token(100, myTokenContractAddr),
		},
		{
			Id:          3,
			Erc20Fee:    types.NewERC20Token(2, myTokenContractAddr),
			Sender:      mySender.String(),
			DestAddress: myReceiver.Hex(),
			Erc20Token:  types.NewERC20Token(102, myTokenContractAddr),
		},
		{
			Id:          4,
			Erc20Fee:    types.NewERC20Token(1, myTokenContractAddr),
			Sender:      mySender.String(),
			DestAddress: myReceiver.Hex(),
			Erc20Token:  types.NewERC20Token(103, myTokenContractAddr),
		},
	}
	assert.Equal(t, expUnbatchedTx, gotUnbatchedTx)
}

// tests that batches work with large token amounts, mostly a duplicate of the above
// tests but using much bigger numbers
func Test_BatchesFullCoins(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		now                 = time.Now().UTC()
		mySender, _         = sdk.AccAddressFromBech32("inj1f2kdg34689x93cvw2y59z7y46dvz2fk8g3cggx")
		myReceiver          = common.HexToAddress("0xd041c41EA1bf0F006ADBb6d2c9ef9D425dE5eaD7")
		myTokenContractAddr = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5") // Pickle
		totalCoins, _       = math.NewIntFromString("1500000000000000000000")                   // 1,500 ETH worth
		oneEth, _           = math.NewIntFromString("1000000000000000000")
		allVouchers         = sdk.NewCoins(
			types.NewSDKIntERC20Token(totalCoins, myTokenContractAddr).PeggyCoin(),
		)
	)

	// mint some voucher first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))
	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, mySender)
	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, mySender, allVouchers))

	s.App.PeggyKeeper.SetLastOutgoingPoolID(s.Ctx, uint64(0))
	s.App.PeggyKeeper.SetLastOutgoingBatchID(s.Ctx, uint64(0))
	// CREATE FIRST BATCH
	// ==================

	// add some TX to the pool
	for _, v := range []uint64{20, 300, 25, 10} {
		vAsSDKInt := math.NewIntFromUint64(v)
		amount := types.NewSDKIntERC20Token(oneEth.Mul(vAsSDKInt), myTokenContractAddr).PeggyCoin()
		fee := types.NewSDKIntERC20Token(oneEth.Mul(vAsSDKInt), myTokenContractAddr).PeggyCoin()
		_, err := s.App.PeggyKeeper.AddToOutgoingPool(s.Ctx, mySender, myReceiver, amount, fee)
		require.NoError(t, err)
	}

	// when
	s.Ctx = s.Ctx.WithBlockTime(now)

	// tx batch size is 2, so that some of them stay behind
	firstBatch, err := s.App.PeggyKeeper.BuildOutgoingTXBatch(s.Ctx, myTokenContractAddr, 2)
	require.NoError(t, err)

	// then batch is persisted
	gotFirstBatch := s.App.PeggyKeeper.GetOutgoingTXBatch(s.Ctx, common.HexToAddress(firstBatch.TokenContract), firstBatch.BatchNonce)
	require.NotNil(t, gotFirstBatch)

	expFirstBatch := &types.OutgoingTxBatch{
		BatchNonce: 1,
		Transactions: []*types.OutgoingTransferTx{
			{
				Id:          2,
				Erc20Fee:    types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(300)), myTokenContractAddr),
				Sender:      mySender.String(),
				DestAddress: myReceiver.Hex(),
				Erc20Token:  types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(300)), myTokenContractAddr),
			},
			{
				Id:          3,
				Erc20Fee:    types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(25)), myTokenContractAddr),
				Sender:      mySender.String(),
				DestAddress: myReceiver.Hex(),
				Erc20Token:  types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(25)), myTokenContractAddr),
			},
		},
		TokenContract: myTokenContractAddr.Hex(),
	}
	expFirstBatch.Block = gotFirstBatch.Block // this is set during msg server execution
	require.True(t, reflect.DeepEqual(expFirstBatch, gotFirstBatch))

	// and verify remaining available Tx in the pool
	var gotUnbatchedTx []*types.OutgoingTransferTx
	s.App.PeggyKeeper.IterateOutgoingPoolByFee(s.Ctx, myTokenContractAddr, func(_ uint64, tx *types.OutgoingTransferTx) bool {
		gotUnbatchedTx = append(gotUnbatchedTx, tx)
		return false
	})
	expUnbatchedTx := []*types.OutgoingTransferTx{
		{
			Id:          1,
			Erc20Fee:    types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(20)), myTokenContractAddr),
			Sender:      mySender.String(),
			DestAddress: myReceiver.Hex(),
			Erc20Token:  types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(20)), myTokenContractAddr),
		},
		{
			Id:          4,
			Erc20Fee:    types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(10)), myTokenContractAddr),
			Sender:      mySender.String(),
			DestAddress: myReceiver.Hex(),
			Erc20Token:  types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(10)), myTokenContractAddr),
		},
	}
	assert.Equal(t, expUnbatchedTx, gotUnbatchedTx)

	// CREATE SECOND, MORE PROFITABLE BATCH
	// ====================================

	// add some more TX to the pool to create a more profitable batch
	for _, v := range []uint64{160, 170} {
		vAsSDKInt := math.NewIntFromUint64(v)
		amount := types.NewSDKIntERC20Token(oneEth.Mul(vAsSDKInt), myTokenContractAddr).PeggyCoin()
		fee := types.NewSDKIntERC20Token(oneEth.Mul(vAsSDKInt), myTokenContractAddr).PeggyCoin()
		_, err := s.App.PeggyKeeper.AddToOutgoingPool(s.Ctx, mySender, myReceiver, amount, fee)
		require.NoError(t, err)
	}

	// create the more profitable batch
	s.Ctx = s.Ctx.WithBlockTime(now)
	// tx batch size is 2, so that some of them stay behind
	secondBatch, err := s.App.PeggyKeeper.BuildOutgoingTXBatch(s.Ctx, myTokenContractAddr, 2)
	require.NoError(t, err)

	// check that the more profitable batch has the right txs in it
	expSecondBatch := &types.OutgoingTxBatch{
		BatchNonce: 2,
		Transactions: []*types.OutgoingTransferTx{
			{
				Id:          6,
				Erc20Fee:    types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(170)), myTokenContractAddr),
				Sender:      mySender.String(),
				DestAddress: myReceiver.Hex(),
				Erc20Token:  types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(170)), myTokenContractAddr),
			},
			{
				Id:          5,
				Erc20Fee:    types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(160)), myTokenContractAddr),
				Sender:      mySender.String(),
				DestAddress: myReceiver.Hex(),
				Erc20Token:  types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(160)), myTokenContractAddr),
			},
		},
		TokenContract: myTokenContractAddr.Hex(),
	}
	expSecondBatch.Block = secondBatch.Block
	require.True(t, reflect.DeepEqual(expSecondBatch, secondBatch))

	// EXECUTE THE MORE PROFITABLE BATCH
	// =================================

	// Execute the batch
	s.App.PeggyKeeper.OutgoingTxBatchExecuted(s.Ctx, common.HexToAddress(secondBatch.TokenContract), secondBatch.BatchNonce)
	// check batch has been deleted
	gotSecondBatch := s.App.PeggyKeeper.GetOutgoingTXBatch(s.Ctx, common.HexToAddress(secondBatch.TokenContract), secondBatch.BatchNonce)
	require.Nil(t, gotSecondBatch)

	// check that txs from first batch have been freed
	gotUnbatchedTx = nil
	s.App.PeggyKeeper.IterateOutgoingPoolByFee(s.Ctx, myTokenContractAddr, func(_ uint64, tx *types.OutgoingTransferTx) bool {
		gotUnbatchedTx = append(gotUnbatchedTx, tx)
		return false
	})
	expUnbatchedTx = []*types.OutgoingTransferTx{
		{
			Id:          2,
			Erc20Fee:    types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(300)), myTokenContractAddr),
			Sender:      mySender.String(),
			DestAddress: myReceiver.Hex(),
			Erc20Token:  types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(300)), myTokenContractAddr),
		},
		{
			Id:          3,
			Erc20Fee:    types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(25)), myTokenContractAddr),
			Sender:      mySender.String(),
			DestAddress: myReceiver.Hex(),
			Erc20Token:  types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(25)), myTokenContractAddr),
		},
		{
			Id:          1,
			Erc20Fee:    types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(20)), myTokenContractAddr),
			Sender:      mySender.String(),
			DestAddress: myReceiver.Hex(),
			Erc20Token:  types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(20)), myTokenContractAddr),
		},
		{
			Id:          4,
			Erc20Fee:    types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(10)), myTokenContractAddr),
			Sender:      mySender.String(),
			DestAddress: myReceiver.Hex(),
			Erc20Token:  types.NewSDKIntERC20Token(oneEth.Mul(math.NewIntFromUint64(10)), myTokenContractAddr),
		},
	}
	assert.Equal(t, expUnbatchedTx, gotUnbatchedTx)
}

func Test_PoolTxRefund(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		now                 = time.Now().UTC()
		mySender, _         = sdk.AccAddressFromBech32("inj1dqryh824u0w7p6ajk2gsr29tgj6d0nkfwsgs46")
		myReceiver          = common.HexToAddress("0xd041c41EA1bf0F006ADBb6d2c9ef9D425dE5eaD7")
		myTokenContractAddr = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5") // Pickle
		allVouchers         = sdk.NewCoins(types.NewERC20Token(414, myTokenContractAddr).PeggyCoin())
		myDenom             = types.NewERC20Token(1, myTokenContractAddr).PeggyCoin().Denom
	)

	// mint some voucher first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))
	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, mySender)
	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, mySender, allVouchers))

	s.App.PeggyKeeper.SetLastOutgoingPoolID(s.Ctx, uint64(0))
	s.App.PeggyKeeper.SetLastOutgoingBatchID(s.Ctx, uint64(0))
	// CREATE FIRST BATCH
	// ==================

	// add some TX to the pool
	for i, v := range []uint64{2, 3, 2, 1} {
		amount := types.NewERC20Token(uint64(i+100), myTokenContractAddr).PeggyCoin()
		fee := types.NewERC20Token(v, myTokenContractAddr).PeggyCoin()
		_, err := s.App.PeggyKeeper.AddToOutgoingPool(s.Ctx, mySender, myReceiver, amount, fee)
		require.NoError(t, err)
	}

	// when
	s.Ctx = s.Ctx.WithBlockTime(now)

	// tx batch size is 2, so that some of them stay behind
	_, err := s.App.PeggyKeeper.BuildOutgoingTXBatch(s.Ctx, myTokenContractAddr, 2)
	require.NoError(t, err)

	// try to refund a tx that's in a batch
	err1 := s.App.PeggyKeeper.RemoveFromOutgoingPoolAndRefund(s.Ctx, 1, mySender)
	require.Error(t, err1)

	// try to refund a tx that's in the pool
	err2 := s.App.PeggyKeeper.RemoveFromOutgoingPoolAndRefund(s.Ctx, 4, mySender)
	require.NoError(t, err2)

	// make sure refund was issued
	balances := s.App.BankKeeper.GetAllBalances(s.Ctx, mySender)
	require.Equal(t, math.NewInt(104), balances.AmountOf(myDenom))
}

// TestManyBatches handles test cases around batch execution, specifically executing multiple batches
// out of sequential order, which is exactly what happens on the
func Test_ManyBatches(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		now                = time.Now().UTC()
		mySender, _        = sdk.AccAddressFromBech32("inj1f2kdg34689x93cvw2y59z7y46dvz2fk8g3cggx")
		myReceiver         = common.HexToAddress("0xd041c41EA1bf0F006ADBb6d2c9ef9D425dE5eaD7")
		tokenContractAddr1 = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5")
		tokenContractAddr2 = common.HexToAddress("0xF815240800ddf3E0be80e0d848B13ecaa504BF37")
		tokenContractAddr3 = common.HexToAddress("0xd086dDA7BccEB70e35064f540d07E4baED142cB3")
		tokenContractAddr4 = common.HexToAddress("0x384981B9d133701c4bD445F77bF61C3d80e79D46")
		totalCoins, _      = math.NewIntFromString("1500000000000000000000000")
		oneEth, _          = math.NewIntFromString("1000000000000000000")
		allVouchers        = sdk.NewCoins(
			types.NewSDKIntERC20Token(totalCoins, tokenContractAddr1).PeggyCoin(),
			types.NewSDKIntERC20Token(totalCoins, tokenContractAddr2).PeggyCoin(),
			types.NewSDKIntERC20Token(totalCoins, tokenContractAddr3).PeggyCoin(),
			types.NewSDKIntERC20Token(totalCoins, tokenContractAddr4).PeggyCoin(),
		)
	)

	// mint vouchers first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))
	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, mySender)
	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, mySender, allVouchers))

	// CREATE FIRST BATCH
	// ==================

	tokens := [4]common.Address{tokenContractAddr1, tokenContractAddr2, tokenContractAddr3, tokenContractAddr4}

	for _, contract := range tokens {
		for v := 1; v < 500; v++ {
			vAsSDKInt := math.NewIntFromUint64(uint64(v))
			amount := types.NewSDKIntERC20Token(oneEth.Mul(vAsSDKInt), contract).PeggyCoin()
			fee := types.NewSDKIntERC20Token(oneEth.Mul(math.OneInt()), contract).PeggyCoin()
			_, err := s.App.PeggyKeeper.AddToOutgoingPool(s.Ctx, mySender, myReceiver, amount, fee)
			require.NoError(t, err)
		}
	}

	// when
	s.Ctx = s.Ctx.WithBlockTime(now)

	var batches []types.OutgoingTxBatch
	for _, contract := range tokens {
		for v := 1; v < 5; v++ {
			batch, err := s.App.PeggyKeeper.BuildOutgoingTXBatch(s.Ctx, contract, 100)
			require.NoError(t, err)
			batches = append(batches, *batch)
		}
	}
	for _, batch := range batches {
		// then batch is persisted
		gotBatch := s.App.PeggyKeeper.GetOutgoingTXBatch(s.Ctx, common.HexToAddress(batch.TokenContract), batch.BatchNonce)
		require.NotNil(t, gotBatch)
	}

	// EXECUTE BOTH BATCHES
	// =================================

	// shuffle batches to simulate out of order execution on Ethereum
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(batches), func(i, j int) { batches[i], batches[j] = batches[j], batches[i] })

	// Execute the batches, if there are any problems OutgoingTxBatchExecuted will panic
	for _, batch := range batches {
		gotBatch := s.App.PeggyKeeper.GetOutgoingTXBatch(s.Ctx, common.HexToAddress(batch.TokenContract), batch.BatchNonce)
		// we may have already deleted some of the batches in this list by executing later ones
		if gotBatch != nil {
			s.App.PeggyKeeper.OutgoingTxBatchExecuted(s.Ctx, common.HexToAddress(batch.TokenContract), batch.BatchNonce)
		}
	}
}

func Test_InvalidClaimData(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	s.SetupValidators(t, testpeggy.GetDefaultValidatorSet()...)

	claimData := `{
		"@type": "/injective.exchange.v1beta1.MsgDeposit",
		"sender": "0xa9707711bf7d464f4ea3cafc4947267dbd71958a",
		"subaccountId": "0xa9707711bf7d464f4ea3cafc4947267dbd71958a000000000000000000000000",
		"amount": {"denom": "inj", "amount": "10000000000000000000"}}`

	_, err := s.App.PeggyKeeper.ValidateClaimData(s.Ctx, claimData, sdk.MustAccAddressFromBech32("inj1f2kdg34689x93cvw2y59z7y46dvz2fk8g3cggx"))
	require.Error(t, err)
}

func Test_RequestBatch_FeeIterationLimit(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	sender := sdk.MustAccAddressFromBech32("inj1f2kdg34689x93cvw2y59z7y46dvz2fk8g3cggx")
	funds := sdk.NewCoin("inj", math.NewInt(1_000_000_000_000))
	s.FundUser(t, sender, sdk.NewCoins(funds))

	msg := &types.MsgSendToEth{
		Sender:    sender.String(),
		EthDest:   "0xa9707711bf7d464f4ea3cafc4947267dbd71958a",
		Amount:    sdk.NewCoin("inj", math.NewInt(10_000)),
		BridgeFee: sdk.NewCoin("inj", math.NewInt(1_000)),
	}

	// send 150 distinct fees
	for range 150 {
		msg.BridgeFee = msg.BridgeFee.Add(sdk.NewCoin("inj", math.OneInt()))

		_, err := s.PeggyMsgServer().SendToEth(s.Ctx, msg)
		require.NoError(t, err)
	}

	require.Len(t, s.App.PeggyKeeper.GetAllBatchFees(s.Ctx), 1, "there should be only one fee")

	_, err := s.PeggyMsgServer().RequestBatch(s.Ctx, &types.MsgRequestBatch{Denom: "inj"})
	require.NoError(t, err)

	batches := s.App.PeggyKeeper.GetOutgoingTxBatches(s.Ctx)
	require.Len(t, batches, 1)

	assert.EqualValues(t, 100, len(batches[0].Transactions), "there should 100 transactions")
}
