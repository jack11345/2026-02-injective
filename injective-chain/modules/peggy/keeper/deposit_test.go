package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"cosmossdk.io/math"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/gogoproto/jsonpb"
	"github.com/ethereum/go-ethereum/common"

	exchangetypes "github.com/InjectiveLabs/injective-core/injective-chain/modules/exchange/types"
	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/testpeggy"
	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/types"
)

func Test_DepositClaimData(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		senderEthAddr     = "0x727AEE334987c52fA7b567b2662BDbb68614e48C"
		senderInjAccAddr  = sdk.AccAddress(common.FromHex(senderEthAddr))
		tokenContractAddr = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5")
		amountToDeposit   = types.NewERC20Token(414, tokenContractAddr).PeggyCoin() // Pickle
		subaccountID      = "727aee334987c52fa7b567b2662bdbb68614e48c000000000000000000000001"
	)

	allVouchers := sdk.Coins{amountToDeposit}

	// mint some voucher first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))

	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, senderInjAccAddr)
	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, senderInjAccAddr, allVouchers))

	// create msg deposit
	msgDeposit := exchangetypes.MsgDeposit{
		Sender:       senderInjAccAddr.String(),
		SubaccountId: subaccountID,
		Amount:       amountToDeposit,
	}

	any, err := codectypes.NewAnyWithValue(&msgDeposit)
	assert.Nil(t, err)

	jm := &jsonpb.Marshaler{}
	msgDepositStr, err := jm.MarshalToString(any)
	assert.Nil(t, err)

	// create a deposit claim
	msgDepositClaim := types.MsgDepositClaim{
		EthereumSender: senderEthAddr,
		Amount:         math.NewInt(500),
		TokenContract:  tokenContractAddr.Hex(),
		Data:           msgDepositStr,
	}

	s.App.PeggyKeeper.ProcessClaimData(s.Ctx, &msgDepositClaim)

	subAccountDepositBalance := s.App.ExchangeKeeper.GetDeposit(s.Ctx, common.HexToHash(subaccountID), amountToDeposit.GetDenom())
	assert.Equal(t, subAccountDepositBalance.AvailableBalance, amountToDeposit.Amount.ToLegacyDec())
}

func Test_DepositClaimData_RandomSubaccountID(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		senderEthAddr     = "90f8bf6a479f320ead074411a4b0e7944ea8c9c1"
		senderInjAccAddr  = sdk.AccAddress(common.FromHex(senderEthAddr))
		tokenContractAddr = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5")
		amountToDeposit   = types.NewERC20Token(414, tokenContractAddr).PeggyCoin() // Pickle
		subaccountID      = "727aee334987c52fa7b567b2662bdbb68614e48c000000000000000000000001"
	)

	allVouchers := sdk.Coins{amountToDeposit}

	// mint some voucher first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))

	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, senderInjAccAddr)
	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, senderInjAccAddr, allVouchers))

	// create msg deposit
	msgDeposit := exchangetypes.MsgDeposit{
		Sender:       senderInjAccAddr.String(),
		SubaccountId: subaccountID,
		Amount:       amountToDeposit,
	}

	any, err := codectypes.NewAnyWithValue(&msgDeposit)
	assert.Nil(t, err)

	jm := &jsonpb.Marshaler{}
	msgDepositStr, err := jm.MarshalToString(any)
	assert.Nil(t, err)

	// create a deposit claim
	msgDepositClaim := types.MsgDepositClaim{
		EthereumSender: senderEthAddr,
		Amount:         math.NewInt(500),
		TokenContract:  tokenContractAddr.Hex(),
		Data:           msgDepositStr,
	}

	s.App.PeggyKeeper.ProcessClaimData(s.Ctx, &msgDepositClaim)

	subAccountDepositBalance := s.App.ExchangeKeeper.GetDeposit(s.Ctx, common.HexToHash(subaccountID), amountToDeposit.GetDenom())
	assert.Equal(t, subAccountDepositBalance.AvailableBalance, amountToDeposit.Amount.ToLegacyDec())

}

func Test_InvalidDepositClaimData_InvalidFormat(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		senderEthAddr     = "90f8bf6a479f320ead074411a4b0e7944ea8c9c1"
		senderInjAccAddr  = sdk.AccAddress(common.FromHex(senderEthAddr))
		tokenContractAddr = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5")
		amountToDeposit   = types.NewERC20Token(414, tokenContractAddr).PeggyCoin() // Pickle
		subaccountID      = "abcdefg"
	)

	allVouchers := sdk.Coins{amountToDeposit}

	// mint some voucher first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))

	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, senderInjAccAddr)
	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, senderInjAccAddr, allVouchers))

	// create msg deposit
	msgDeposit := exchangetypes.MsgDeposit{
		Sender:       senderInjAccAddr.String(),
		SubaccountId: subaccountID,
		Amount:       amountToDeposit,
	}

	any, err := codectypes.NewAnyWithValue(&msgDeposit)
	assert.Nil(t, err)

	jm := &jsonpb.Marshaler{}
	msgDepositStr, err := jm.MarshalToString(any)
	assert.Nil(t, err)

	// create a deposit claim
	msgDepositClaim := types.MsgDepositClaim{
		EthereumSender: senderEthAddr,
		Amount:         math.NewInt(500),
		TokenContract:  tokenContractAddr.Hex(),
		Data:           msgDepositStr,
	}

	s.App.PeggyKeeper.ProcessClaimData(s.Ctx, &msgDepositClaim)

	subAccountDepositBalance := s.App.ExchangeKeeper.GetDeposit(s.Ctx, common.HexToHash(subaccountID), amountToDeposit.GetDenom())
	// Deposit is not successful. So the balance should be zero
	assert.Equal(t, subAccountDepositBalance.AvailableBalance, math.LegacyZeroDec())

}

func Test_InvalidDepositClaimData_NonJsonData(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		senderEthAddr     = "90f8bf6a479f320ead074411a4b0e7944ea8c9c1"
		senderInjAccAddr  = sdk.AccAddress(common.FromHex(senderEthAddr))
		tokenContractAddr = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5")
		amountToDeposit   = types.NewERC20Token(414, tokenContractAddr).PeggyCoin() // Pickle
		subaccountID      = "727aee334987c52fa7b567b2662bdbb68614e48c000000000000000000000001"
	)

	allVouchers := sdk.Coins{amountToDeposit}

	// mint some voucher first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))

	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, senderInjAccAddr)
	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, senderInjAccAddr, allVouchers))

	// create a deposit claim
	msgDepositClaim := types.MsgDepositClaim{
		EthereumSender: senderEthAddr,
		Amount:         math.NewInt(500),
		TokenContract:  tokenContractAddr.Hex(),
		Data:           "random data",
	}

	s.App.PeggyKeeper.ProcessClaimData(s.Ctx, &msgDepositClaim)

	subAccountDepositBalance := s.App.ExchangeKeeper.GetDeposit(s.Ctx, common.HexToHash(subaccountID), amountToDeposit.GetDenom())
	// Deposit is not successful. So the balance should be zero
	assert.Equal(t, subAccountDepositBalance.AvailableBalance, math.LegacyZeroDec())

}

func Test_InvalidDepositClaimData_NegativeAmount(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		senderEthAddr     = "90f8bf6a479f320ead074411a4b0e7944ea8c9c1"
		senderInjAccAddr  = sdk.AccAddress(common.FromHex(senderEthAddr))
		tokenContractAddr = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5")
		amountToDeposit   = types.NewERC20Token(414, tokenContractAddr).PeggyCoin() // Pickle
		subaccountID      = "727aee334987c52fa7b567b2662bdbb68614e48c000000000000000000000001"
	)

	allVouchers := sdk.Coins{amountToDeposit}

	// mint some voucher first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))

	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, senderInjAccAddr)
	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, senderInjAccAddr, allVouchers))

	negativeAmount := sdk.Coin{
		Denom:  types.PeggyDenomString(common.HexToAddress(tokenContractAddr.Hex())),
		Amount: math.NewInt(-100),
	}

	// create msg deposit
	msgDeposit := exchangetypes.MsgDeposit{
		Sender:       senderInjAccAddr.String(),
		SubaccountId: subaccountID,
		Amount:       negativeAmount,
	}

	any, err := codectypes.NewAnyWithValue(&msgDeposit)
	assert.Nil(t, err)

	jm := &jsonpb.Marshaler{}
	msgDepositStr, err := jm.MarshalToString(any)
	assert.Nil(t, err)

	// create a deposit claim
	msgDepositClaim := types.MsgDepositClaim{
		EthereumSender: senderEthAddr,
		Amount:         math.NewInt(500),
		TokenContract:  tokenContractAddr.Hex(),
		Data:           msgDepositStr,
	}

	s.App.PeggyKeeper.ProcessClaimData(s.Ctx, &msgDepositClaim)

	subAccountDepositBalance := s.App.ExchangeKeeper.GetDeposit(s.Ctx, common.HexToHash(subaccountID), amountToDeposit.GetDenom())
	// Deposit is not successful. So the balance should be zero
	assert.Equal(t, subAccountDepositBalance.AvailableBalance, math.LegacyZeroDec())

}

func Test_InvalidDepositClaimData_MissingAmount(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		senderEthAddr     = "90f8bf6a479f320ead074411a4b0e7944ea8c9c1"
		senderInjAccAddr  = sdk.AccAddress(common.FromHex(senderEthAddr))
		tokenContractAddr = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5")
		amountToDeposit   = types.NewERC20Token(414, tokenContractAddr).PeggyCoin() // Pickle
		subaccountID      = "727aee334987c52fa7b567b2662bdbb68614e48c000000000000000000000001"
	)

	allVouchers := sdk.Coins{amountToDeposit}

	// mint some voucher first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))

	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, senderInjAccAddr)
	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, senderInjAccAddr, allVouchers))

	// create msg deposit
	msgDeposit := exchangetypes.MsgDeposit{
		Sender:       senderInjAccAddr.String(),
		SubaccountId: subaccountID,
		// Amount:       amountToDeposit,
	}

	any, err := codectypes.NewAnyWithValue(&msgDeposit)
	assert.Nil(t, err)

	jm := &jsonpb.Marshaler{}
	msgDepositStr, err := jm.MarshalToString(any)
	assert.Nil(t, err)

	// create a deposit claim
	msgDepositClaim := types.MsgDepositClaim{
		EthereumSender: senderEthAddr,
		Amount:         math.NewInt(500),
		TokenContract:  tokenContractAddr.Hex(),
		Data:           msgDepositStr,
	}

	s.App.PeggyKeeper.ProcessClaimData(s.Ctx, &msgDepositClaim)

	subAccountDepositBalance := s.App.ExchangeKeeper.GetDeposit(s.Ctx, common.HexToHash(subaccountID), amountToDeposit.GetDenom())
	// Deposit is not successful. So the balance should be zero
	assert.Equal(t, subAccountDepositBalance.AvailableBalance, math.LegacyZeroDec())
}

func Test_InvalidDepositClaimData_MissingSubaccountID(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		senderEthAddr       = "0x727AEE334987c52fA7b567b2662BDbb68614e48C"
		senderInjAccAddr    = sdk.AccAddress(common.FromHex(senderEthAddr))
		tokenContractAddr   = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5")
		amountToDeposit     = types.NewERC20Token(414, tokenContractAddr).PeggyCoin() // Pickle
		depositSubaccountID = "0x727aee334987c52fa7b567b2662bdbb68614e48c000000000000000000000001"
	)

	allVouchers := sdk.Coins{amountToDeposit}

	// mint some voucher first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))

	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, senderInjAccAddr)
	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, senderInjAccAddr, allVouchers))

	// create msg deposit
	msgDeposit := exchangetypes.MsgDeposit{
		Sender:       senderInjAccAddr.String(),
		SubaccountId: depositSubaccountID,
		Amount:       amountToDeposit,
	}

	any, err := codectypes.NewAnyWithValue(&msgDeposit)
	assert.Nil(t, err)

	jm := &jsonpb.Marshaler{}
	msgDepositStr, err := jm.MarshalToString(any)
	assert.Nil(t, err)

	// create a deposit claim
	msgDepositClaim := types.MsgDepositClaim{
		EthereumSender: senderEthAddr,
		Amount:         math.NewInt(500),
		TokenContract:  tokenContractAddr.Hex(),
		Data:           msgDepositStr,
	}

	s.App.PeggyKeeper.ProcessClaimData(s.Ctx, &msgDepositClaim)

	// If sub account id is missing in MsgDeposit, the deposit is added to the default sub account
	subAccountDepositBalance := s.App.ExchangeKeeper.GetDeposit(s.Ctx, common.HexToHash(depositSubaccountID), amountToDeposit.GetDenom())
	assert.Equal(t, subAccountDepositBalance.AvailableBalance, amountToDeposit.Amount.ToLegacyDec())
}

func Test_InvalidDepositClaimData_WithdrawClaim(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		senderEthAddr               = "0x727AEE334987c52fA7b567b2662BDbb68614e48C"
		senderInjAccAddr            = sdk.AccAddress(common.FromHex(senderEthAddr))
		tokenContractAddr           = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5")
		amountToDeposit             = types.NewERC20Token(414, tokenContractAddr).PeggyCoin() // Pickle
		amountToDepositInSubaccount = types.NewERC20Token(30, tokenContractAddr).PeggyCoin()
		subaccountID                = "0x727aee334987c52fa7b567b2662bdbb68614e48c000000000000000000000001"
	)

	allVouchers := sdk.Coins{amountToDeposit}

	// mint some voucher first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))

	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, senderInjAccAddr)
	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, senderInjAccAddr, allVouchers))

	// Add deposit to sub account to check withdraw
	s.App.ExchangeKeeper.IncrementDepositWithCoinOrSendToBank(s.Ctx, common.HexToHash(subaccountID), amountToDepositInSubaccount)

	// create msg deposit
	msgWithdraw := exchangetypes.MsgWithdraw{
		Sender:       senderInjAccAddr.String(),
		SubaccountId: subaccountID,
		Amount:       amountToDeposit,
	}

	any, err := codectypes.NewAnyWithValue(&msgWithdraw)
	assert.Nil(t, err)

	jm := &jsonpb.Marshaler{}
	msgWithdrawStr, err := jm.MarshalToString(any)
	assert.Nil(t, err)

	// create a deposit claim
	msgDepositClaim := types.MsgDepositClaim{
		EthereumSender: senderEthAddr,
		Amount:         math.NewInt(500),
		TokenContract:  tokenContractAddr.Hex(),
		Data:           msgWithdrawStr,
	}

	s.App.PeggyKeeper.ProcessClaimData(s.Ctx, &msgDepositClaim)

	subAccountDepositBalance := s.App.ExchangeKeeper.GetDeposit(s.Ctx, common.HexToHash(subaccountID), amountToDeposit.GetDenom())

	// Withdrawal is not successful. So the balance of subaccount should remain same.
	assert.Equal(t, subAccountDepositBalance.AvailableBalance, amountToDepositInSubaccount.Amount.ToLegacyDec())
}

func Test_DepositClaimAmountExceedsMsgAmount(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		senderEthAddr     = "90f8bf6a479f320ead074411a4b0e7944ea8c9c1"
		senderInjAccAddr  = sdk.AccAddress(common.FromHex(senderEthAddr))
		tokenContractAddr = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5") // Pickle
		amountToDeposit   = types.NewERC20Token(414, tokenContractAddr).PeggyCoin()
		subaccountID      = "727aee334987c52fa7b567b2662bdbb68614e48c000000000000000000000001"
	)

	allVouchers := sdk.Coins{amountToDeposit}

	// mint some voucher first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))

	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, senderInjAccAddr)
	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, senderInjAccAddr, allVouchers))

	// create msg deposit
	msgDeposit := exchangetypes.MsgDeposit{
		Sender:       senderInjAccAddr.String(),
		SubaccountId: subaccountID,
		Amount:       amountToDeposit,
	}

	any, err := codectypes.NewAnyWithValue(&msgDeposit)
	assert.Nil(t, err)

	jm := &jsonpb.Marshaler{}
	msgDepositStr, err := jm.MarshalToString(any)
	assert.Nil(t, err)

	// create a deposit claim
	msgDepositClaim := types.MsgDepositClaim{
		EthereumSender: senderEthAddr,
		Amount:         math.NewInt(400),
		TokenContract:  tokenContractAddr.Hex(),
		Data:           msgDepositStr,
	}

	s.App.PeggyKeeper.ProcessClaimData(s.Ctx, &msgDepositClaim)

	subAccountDepositBalance := s.App.ExchangeKeeper.GetDeposit(s.Ctx, common.HexToHash(subaccountID), amountToDeposit.GetDenom())
	// Deposit is not successful. So the balance should be zero
	assert.Equal(t, subAccountDepositBalance.AvailableBalance, math.LegacyZeroDec())
}

func Test_DepositInvalidSigner(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		senderEthAddr     = "90f8bf6a479f320ead074411a4b0e7944ea8c9c1"
		senderInjAccAddr  = sdk.AccAddress(common.FromHex(senderEthAddr))
		depositSender, _  = sdk.AccAddressFromBech32("inj1ee7xnhczhvu064utmdn48sh0wx7zq3pgnuuxfl")
		tokenContractAddr = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5") // Pickle
		amountToDeposit   = types.NewERC20Token(44, tokenContractAddr).PeggyCoin()
		subaccountID      = "727aee334987c52fa7b567b2662bdbb68614e48c000000000000000000000001"
	)

	allVouchers := sdk.Coins{amountToDeposit}

	// mint some voucher first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))

	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, senderInjAccAddr)
	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, senderInjAccAddr, allVouchers))

	// create msg deposit
	msgDeposit := exchangetypes.MsgDeposit{
		Sender:       depositSender.String(),
		SubaccountId: subaccountID,
		Amount:       amountToDeposit,
	}

	any, err := codectypes.NewAnyWithValue(&msgDeposit)
	assert.Nil(t, err)

	jm := &jsonpb.Marshaler{}
	msgDepositStr, err := jm.MarshalToString(any)
	assert.Nil(t, err)

	// create a deposit claim
	msgDepositClaim := types.MsgDepositClaim{
		EthereumSender: senderEthAddr,
		Amount:         math.NewInt(400),
		TokenContract:  tokenContractAddr.Hex(),
		Data:           msgDepositStr,
	}

	s.App.PeggyKeeper.ProcessClaimData(s.Ctx, &msgDepositClaim)

	subAccountDepositBalance := s.App.ExchangeKeeper.GetDeposit(s.Ctx, common.HexToHash(subaccountID), amountToDeposit.GetDenom())
	// Deposit is not successful. So the balance should be zero
	assert.Equal(t, subAccountDepositBalance.AvailableBalance, math.LegacyZeroDec())
}

func Test_DepositInvalidDenom(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	var (
		senderEthAddr          = "90f8bf6a479f320ead074411a4b0e7944ea8c9c1"
		senderInjAccAddr       = sdk.AccAddress(common.FromHex(senderEthAddr))
		tokenContractAddr      = common.HexToAddress("0x429881672B9AE42b8EbA0E26cD9C73711b891Ca5") // Pickle
		wrongTokenContractAddr = common.HexToAddress("0x2339490999C7574E3bd46DEbC603fADa5EeE2CE8") // Pickle
		amountToDeposit        = types.NewERC20Token(44, wrongTokenContractAddr).PeggyCoin()
		subaccountID           = "727aee334987c52fa7b567b2662bdbb68614e48c000000000000000000000001"
	)

	allVouchers := sdk.Coins{amountToDeposit}

	// mint some voucher first
	require.NoError(t, s.App.BankKeeper.MintCoins(s.Ctx, types.ModuleName, allVouchers))

	// set senders balance
	s.App.AccountKeeper.NewAccountWithAddress(s.Ctx, senderInjAccAddr)
	require.NoError(t, s.App.BankKeeper.SendCoinsFromModuleToAccount(s.Ctx, types.ModuleName, senderInjAccAddr, allVouchers))

	// create msg deposit
	msgDeposit := exchangetypes.MsgDeposit{
		Sender:       senderInjAccAddr.String(),
		SubaccountId: subaccountID,
		Amount:       amountToDeposit,
	}

	any, err := codectypes.NewAnyWithValue(&msgDeposit)
	assert.Nil(t, err)

	jm := &jsonpb.Marshaler{}
	msgDepositStr, err := jm.MarshalToString(any)
	assert.Nil(t, err)

	// create a deposit claim
	msgDepositClaim := types.MsgDepositClaim{
		EthereumSender: senderEthAddr,
		Amount:         math.NewInt(400),
		TokenContract:  tokenContractAddr.Hex(),
		Data:           msgDepositStr,
	}

	s.App.PeggyKeeper.ProcessClaimData(s.Ctx, &msgDepositClaim)

	subAccountDepositBalance := s.App.ExchangeKeeper.GetDeposit(s.Ctx, common.HexToHash(subaccountID), amountToDeposit.GetDenom())
	// Deposit is not successful. So the balance should be zero
	assert.Equal(t, subAccountDepositBalance.AvailableBalance, math.LegacyZeroDec())
}
