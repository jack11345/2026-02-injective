package keeper_test

import (
	"fmt"
	"testing"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/InjectiveLabs/injective-core/injective-chain/app"

	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/testpeggy"
	peggytypes "github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/types"
)

func Test_ConfirmBatch_EthAddressMismatch(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)

	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	batch := &peggytypes.OutgoingTxBatch{TokenContract: "0x3b98C72760f7BBA69D62ED6F48278451251948e7"}
	s.App.PeggyKeeper.StoreBatch(s.Ctx, batch)

	msg := &peggytypes.MsgConfirmBatch{
		TokenContract: batch.TokenContract,
		Orchestrator:  vs[0].OrchAddr.String(),
		EthSigner:     "0x8F25c4e9207aFb02B8A9D2CdfD4B7Fdfc7b0BfE1",
	}

	_, err := s.PeggyMsgServer().ConfirmBatch(s.Ctx, msg)
	assert.ErrorContains(t, err, "eth address does not match provided")
}

func Test_ValsetConfirm_EthAddressMismatch(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)

	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	s.App.PeggyKeeper.StoreValset(s.Ctx, &peggytypes.Valset{
		Nonce: 0,
		Members: []*peggytypes.BridgeValidator{
			{
				Power:           0,
				EthereumAddress: vs[0].EthAddr.String(),
			},
		},
		Height:       0,
		RewardAmount: math.ZeroInt(),
		RewardToken:  "0x3b98C72760f7BBA69D62ED6F48278451251948e7",
	})

	msg := &peggytypes.MsgValsetConfirm{
		Nonce:        0,
		Orchestrator: vs[0].OrchAddr.String(),
		EthAddress:   "0x8F25c4e9207aFb02B8A9D2CdfD4B7Fdfc7b0BfE1",
	}

	_, err := s.PeggyMsgServer().ValsetConfirm(s.Ctx, msg)
	assert.ErrorContains(t, err, "eth address does not match provided")
}

func Test_ValsetConfirm_RejectIfUnbonded(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	s.App.PeggyKeeper.StoreValset(s.Ctx, &peggytypes.Valset{
		Nonce: 0,
		Members: []*peggytypes.BridgeValidator{
			{
				Power:           0,
				EthereumAddress: vs[0].EthAddr.String(),
			},
		},
		Height:       0,
		RewardAmount: math.ZeroInt(),
		RewardToken:  "0x3b98C72760f7BBA69D62ED6F48278451251948e7",
	})

	val, err := s.App.StakingKeeper.Validator(s.Ctx, vs[0].ValAddr)
	require.NoError(t, err)

	consAddr, err := val.GetConsAddr()
	require.NoError(t, err)

	validator, err := s.App.StakingKeeper.GetValidatorByConsAddr(s.Ctx, consAddr)
	require.NoError(t, err)

	// validator is unbonding
	validator.Status = stakingtypes.Unbonded
	require.NoError(t, s.App.StakingKeeper.SetValidator(s.Ctx, validator))

	msg := &peggytypes.MsgValsetConfirm{
		Nonce:        0,
		Orchestrator: vs[0].OrchAddr.String(),
		EthAddress:   "0x8F25c4e9207aFb02B8A9D2CdfD4B7Fdfc7b0BfE1",
	}

	_, err = s.PeggyMsgServer().ValsetConfirm(s.Ctx, msg)
	assert.ErrorIs(t, err, peggytypes.ErrUnbondedValidator)
}

type MsgServerSuite struct {
	ctx              sdk.Context
	app              *app.InjectiveApp
	msgServer        peggytypes.MsgServer
	validAdmin       sdk.AccAddress
	authorityAddress string
}

func SetupTest(t *testing.T) *MsgServerSuite {
	t.Helper()

	s := testpeggy.NewTestSuite(t)
	suite := &MsgServerSuite{}
	suite.app = s.App
	suite.ctx = s.Ctx
	suite.msgServer = s.PeggyMsgServer()

	suite.validAdmin = common.FromHex("90f8bf6a479f320ead074411a4b0e7944ea8c9c1")
	suite.authorityAddress = authtypes.NewModuleAddress(govtypes.ModuleName).String()

	peggyParams := suite.app.PeggyKeeper.GetParams(suite.ctx)
	peggyParams.Admins = []string{suite.validAdmin.String()}
	suite.app.PeggyKeeper.SetParams(suite.ctx, peggyParams)

	s.EndBlocker(t)

	return suite

}

func Test_BlacklistEthereumAddressesSucceedsWithGovAuthority(t *testing.T) {
	t.Parallel()

	suite := SetupTest(t)

	peggyBlacklistAddresses := []string{
		"0xaa05f7c7eb9af63d6cc03c36c4f4ef6c37431ee0",
	}

	request := peggytypes.MsgBlacklistEthereumAddresses{
		Signer:             suite.authorityAddress,
		BlacklistAddresses: peggyBlacklistAddresses,
	}

	response, err := suite.msgServer.BlacklistEthereumAddresses(suite.ctx, &request)

	require.NoError(t, err)
	require.Equal(t, response, &peggytypes.MsgBlacklistEthereumAddressesResponse{})

	blacklistedAddresses := suite.app.PeggyKeeper.GetAllEthereumBlacklistAddresses(suite.ctx)
	expectedAddress, _ := peggytypes.NewEthAddress(peggyBlacklistAddresses[0])
	expectedAddresses := []string{expectedAddress.String()}
	require.Equal(t, expectedAddresses, blacklistedAddresses)
}

func Test_BlacklistEthereumAddressesSucceedsWithAdminAccount(t *testing.T) {
	t.Parallel()

	suite := SetupTest(t)

	peggyBlacklistAddresses := []string{
		"0xaa05f7c7eb9af63d6cc03c36c4f4ef6c37431ee0",
	}

	request := peggytypes.MsgBlacklistEthereumAddresses{
		Signer:             suite.validAdmin.String(),
		BlacklistAddresses: peggyBlacklistAddresses,
	}

	response, err := suite.msgServer.BlacklistEthereumAddresses(suite.ctx, &request)

	require.NoError(t, err)
	require.Equal(t, response, &peggytypes.MsgBlacklistEthereumAddressesResponse{})

	blacklistedAddresses := suite.app.PeggyKeeper.GetAllEthereumBlacklistAddresses(suite.ctx)
	expectedAddress, err := peggytypes.NewEthAddress(peggyBlacklistAddresses[0])
	require.NoError(t, err)
	expectedAddresses := []string{expectedAddress.String()}
	require.Equal(t, expectedAddresses, blacklistedAddresses)
}

func Test_BlacklistEthereumAddressesFailsIfSentByUnauthorizedAccount(t *testing.T) {
	t.Parallel()

	suite := SetupTest(t)

	var unauthorizedAccount sdk.AccAddress = common.FromHex("00f8bf6a479f320ead074411a4b0e7944ea8c9c1")
	expectedAddresses := suite.app.PeggyKeeper.GetAllEthereumBlacklistAddresses(suite.ctx)

	peggyBlacklistAddresses := []string{
		"0xaa05f7c7eb9af63d6cc03c36c4f4ef6c37431ee0",
	}

	request := peggytypes.MsgBlacklistEthereumAddresses{
		Signer:             unauthorizedAccount.String(),
		BlacklistAddresses: peggyBlacklistAddresses,
	}

	response, err := suite.msgServer.BlacklistEthereumAddresses(suite.ctx, &request)

	require.ErrorContains(t, err, fmt.Sprintf("the signer %s is not the valid authority or one of the Peggy module admins", unauthorizedAccount.String()))
	require.Nil(t, response)

	blacklistedAddresses := suite.app.PeggyKeeper.GetAllEthereumBlacklistAddresses(suite.ctx)
	require.Equal(t, expectedAddresses, blacklistedAddresses)
}

func Test_BlacklistEthereumAddressesFailsIfOneEthereumAddressIsInvalid(t *testing.T) {
	t.Parallel()

	suite := SetupTest(t)

	peggyBlacklistAddresses := []string{
		"0xaa05f7c7eb9af63d6cc03c36c4f4ef6c37431ee0",
		"0xinvalid",
	}

	request := peggytypes.MsgBlacklistEthereumAddresses{
		Signer:             suite.validAdmin.String(),
		BlacklistAddresses: peggyBlacklistAddresses,
	}

	response, err := suite.msgServer.BlacklistEthereumAddresses(suite.ctx, &request)

	require.ErrorContains(t, err, fmt.Sprintf("invalid blacklist address %s", peggyBlacklistAddresses[1]))
	require.Nil(t, response)

	blacklistedAddresses := suite.app.PeggyKeeper.GetAllEthereumBlacklistAddresses(suite.ctx)
	expectedAddress, err := peggytypes.NewEthAddress(peggyBlacklistAddresses[0])
	require.NoError(t, err)
	expectedAddresses := []string{expectedAddress.String()}
	require.Equal(t, expectedAddresses, blacklistedAddresses)
}

func Test_RevokeEthereumBlacklistSucceedsWithGovAuthority(t *testing.T) {
	t.Parallel()

	suite := SetupTest(t)

	peggyBlacklistAddresses := []string{
		"0xaa05f7c7eb9af63d6cc03c36c4f4ef6c37431ee0",
	}

	request := peggytypes.MsgBlacklistEthereumAddresses{
		Signer:             suite.authorityAddress,
		BlacklistAddresses: peggyBlacklistAddresses,
	}

	response, err := suite.msgServer.BlacklistEthereumAddresses(suite.ctx, &request)

	require.NoError(t, err)
	require.Equal(t, response, &peggytypes.MsgBlacklistEthereumAddressesResponse{})

	blacklistedAddresses := suite.app.PeggyKeeper.GetAllEthereumBlacklistAddresses(suite.ctx)
	expectedAddress, err := peggytypes.NewEthAddress(peggyBlacklistAddresses[0])
	require.NoError(t, err)
	expectedAddresses := []string{expectedAddress.String()}
	require.Equal(t, expectedAddresses, blacklistedAddresses)

	requestRevoke := peggytypes.MsgRevokeEthereumBlacklist{
		Signer:             suite.authorityAddress,
		BlacklistAddresses: peggyBlacklistAddresses,
	}

	revokeResponse, err := suite.msgServer.RevokeEthereumBlacklist(suite.ctx, &requestRevoke)

	require.NoError(t, err)
	require.Equal(t, revokeResponse, &peggytypes.MsgRevokeEthereumBlacklistResponse{})

	blacklistedAddresses = suite.app.PeggyKeeper.GetAllEthereumBlacklistAddresses(suite.ctx)
	require.Equal(t, 0, len(blacklistedAddresses))
}

func Test_RevokeEthereumBlacklistSucceedsWithAdminAccount(t *testing.T) {
	t.Parallel()

	suite := SetupTest(t)

	peggyBlacklistAddresses := []string{
		"0xaa05f7c7eb9af63d6cc03c36c4f4ef6c37431ee0",
	}

	request := peggytypes.MsgBlacklistEthereumAddresses{
		Signer:             suite.validAdmin.String(),
		BlacklistAddresses: peggyBlacklistAddresses,
	}

	response, err := suite.msgServer.BlacklistEthereumAddresses(suite.ctx, &request)

	require.NoError(t, err)
	require.Equal(t, response, &peggytypes.MsgBlacklistEthereumAddressesResponse{})

	blacklistedAddresses := suite.app.PeggyKeeper.GetAllEthereumBlacklistAddresses(suite.ctx)
	expectedAddress, err := peggytypes.NewEthAddress(peggyBlacklistAddresses[0])
	require.NoError(t, err)
	expectedAddresses := []string{expectedAddress.String()}
	require.Equal(t, expectedAddresses, blacklistedAddresses)

	requestRevoke := peggytypes.MsgRevokeEthereumBlacklist{
		Signer:             suite.validAdmin.String(),
		BlacklistAddresses: peggyBlacklistAddresses,
	}

	revokeResponse, err := suite.msgServer.RevokeEthereumBlacklist(suite.ctx, &requestRevoke)

	require.NoError(t, err)
	require.Equal(t, revokeResponse, &peggytypes.MsgRevokeEthereumBlacklistResponse{})

	blacklistedAddresses = suite.app.PeggyKeeper.GetAllEthereumBlacklistAddresses(suite.ctx)
	require.Equal(t, 0, len(blacklistedAddresses))
}

func Test_RevokeEthereumBlacklistFailsIfSentByUnauthorizedAccount(t *testing.T) {
	t.Parallel()

	suite := SetupTest(t)

	peggyBlacklistAddresses := []string{
		"0xaa05f7c7eb9af63d6cc03c36c4f4ef6c37431ee0",
	}

	request := peggytypes.MsgBlacklistEthereumAddresses{
		Signer:             suite.authorityAddress,
		BlacklistAddresses: peggyBlacklistAddresses,
	}

	response, err := suite.msgServer.BlacklistEthereumAddresses(suite.ctx, &request)

	require.NoError(t, err)
	require.Equal(t, response, &peggytypes.MsgBlacklistEthereumAddressesResponse{})

	blacklistedAddresses := suite.app.PeggyKeeper.GetAllEthereumBlacklistAddresses(suite.ctx)
	expectedAddress, err := peggytypes.NewEthAddress(peggyBlacklistAddresses[0])
	require.NoError(t, err)
	expectedAddresses := []string{expectedAddress.String()}
	require.Equal(t, expectedAddresses, blacklistedAddresses)

	var unauthorizedAccount sdk.AccAddress = common.FromHex("00f8bf6a479f320ead074411a4b0e7944ea8c9c1")

	requestRevoke := peggytypes.MsgRevokeEthereumBlacklist{
		Signer:             unauthorizedAccount.String(),
		BlacklistAddresses: peggyBlacklistAddresses,
	}

	revokeResponse, err := suite.msgServer.RevokeEthereumBlacklist(suite.ctx, &requestRevoke)

	require.ErrorContains(t, err, fmt.Sprintf("the signer %s is not the valid authority or one of the Peggy module admins", unauthorizedAccount.String()))
	require.Nil(t, revokeResponse)

	expectedAddresses = blacklistedAddresses
	blacklistedAddresses = suite.app.PeggyKeeper.GetAllEthereumBlacklistAddresses(suite.ctx)
	require.Equal(t, expectedAddresses, blacklistedAddresses)
}

func Test_RevokeEthereumBlacklistFailsIfOneEthereumAddressIsInvalid(t *testing.T) {
	t.Parallel()

	suite := SetupTest(t)

	peggyBlacklistAddresses := []string{
		"0xaa05f7c7eb9af63d6cc03c36c4f4ef6c37431ee0",
	}

	request := peggytypes.MsgBlacklistEthereumAddresses{
		Signer:             suite.authorityAddress,
		BlacklistAddresses: peggyBlacklistAddresses,
	}

	response, err := suite.msgServer.BlacklistEthereumAddresses(suite.ctx, &request)

	require.NoError(t, err)
	require.Equal(t, response, &peggytypes.MsgBlacklistEthereumAddressesResponse{})

	blacklistedAddresses := suite.app.PeggyKeeper.GetAllEthereumBlacklistAddresses(suite.ctx)
	expectedAddress, err := peggytypes.NewEthAddress(peggyBlacklistAddresses[0])
	require.NoError(t, err)
	expectedAddresses := []string{expectedAddress.String()}
	require.Equal(t, expectedAddresses, blacklistedAddresses)

	requestRevoke := peggytypes.MsgRevokeEthereumBlacklist{
		Signer:             suite.authorityAddress,
		BlacklistAddresses: append(peggyBlacklistAddresses, "0xinvalid"),
	}

	revokeResponse, err := suite.msgServer.RevokeEthereumBlacklist(suite.ctx, &requestRevoke)

	require.ErrorContains(t, err, fmt.Sprintf("invalid blacklist address %s", "0xinvalid"))
	require.Nil(t, revokeResponse)

	blacklistedAddresses = suite.app.PeggyKeeper.GetAllEthereumBlacklistAddresses(suite.ctx)
	require.Equal(t, 0, len(blacklistedAddresses))
}

func Test_RevokeEthereumBlacklistFailsWhenTryingToRemoveAnAddressNotIncluded(t *testing.T) {
	t.Parallel()

	suite := SetupTest(t)

	peggyBlacklistAddresses := []string{
		"0xaa05f7c7eb9af63d6cc03c36c4f4ef6c37431ee0",
	}

	request := peggytypes.MsgBlacklistEthereumAddresses{
		Signer:             suite.authorityAddress,
		BlacklistAddresses: peggyBlacklistAddresses,
	}

	response, err := suite.msgServer.BlacklistEthereumAddresses(suite.ctx, &request)

	require.NoError(t, err)
	require.Equal(t, response, &peggytypes.MsgBlacklistEthereumAddressesResponse{})

	blacklistedAddresses := suite.app.PeggyKeeper.GetAllEthereumBlacklistAddresses(suite.ctx)
	expectedAddress, err := peggytypes.NewEthAddress(peggyBlacklistAddresses[0])
	require.NoError(t, err)
	expectedAddresses := []string{expectedAddress.String()}
	require.Equal(t, expectedAddresses, blacklistedAddresses)

	requestRevoke := peggytypes.MsgRevokeEthereumBlacklist{
		Signer:             suite.authorityAddress,
		BlacklistAddresses: []string{"0x0005f7c7eb9af63d6cc03c36c4f4ef6c37431ee0"},
	}

	revokeResponse, err := suite.msgServer.RevokeEthereumBlacklist(suite.ctx, &requestRevoke)

	require.ErrorContains(t, err, "invalid blacklist address")
	require.Nil(t, revokeResponse)

	expectedAddresses = blacklistedAddresses
	blacklistedAddresses = suite.app.PeggyKeeper.GetAllEthereumBlacklistAddresses(suite.ctx)
	require.Equal(t, expectedAddresses, blacklistedAddresses)
}

func Test_SetOrchestratorAddresses_RejectsDuplicateEthAddress(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)

	validator1 := testpeggy.GenerateNewValidatorInfo()
	validator1.OrchAddr = validator1.AccAddr
	validator1.EthAddr = common.HexToAddress("0x1111111111111111111111111111111111111111")

	validator2 := testpeggy.GenerateNewValidatorInfo()
	validator2.OrchAddr = validator2.AccAddr
	validator2.EthAddr = validator1.EthAddr // Same ETH address as validator1

	s.AddAnotherValidator(t, validator1)
	s.AddAnotherValidator(t, validator2)

	_, err := s.PeggyMsgServer().SetOrchestratorAddresses(s.Ctx, &peggytypes.MsgSetOrchestratorAddresses{
		Sender:       validator1.AccAddr.String(),
		Orchestrator: validator1.OrchAddr.String(),
		EthAddress:   validator1.EthAddr.String(),
	})
	require.NoError(t, err)

	_, err = s.PeggyMsgServer().SetOrchestratorAddresses(s.Ctx, &peggytypes.MsgSetOrchestratorAddresses{
		Sender:       validator2.AccAddr.String(),
		Orchestrator: validator2.OrchAddr.String(),
		EthAddress:   validator2.EthAddr.String(), // Same ETH address - should be rejected
	})
	require.Error(t, err, "expected error when setting duplicate ETH address")
	require.ErrorContains(t, err, "eth address already in use")
}

func Test_SetOrchestratorAddresses_PreservesOriginalValidatorMapping(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)

	validator1 := testpeggy.GenerateNewValidatorInfo()
	validator1.OrchAddr = validator1.AccAddr
	validator1.EthAddr = common.HexToAddress("0x2222222222222222222222222222222222222222")

	validator2 := testpeggy.GenerateNewValidatorInfo()
	validator2.OrchAddr = validator2.AccAddr
	validator2.EthAddr = validator1.EthAddr // Same ETH address as validator1

	s.AddAnotherValidator(t, validator1)
	s.AddAnotherValidator(t, validator2)

	_, err := s.PeggyMsgServer().SetOrchestratorAddresses(s.Ctx, &peggytypes.MsgSetOrchestratorAddresses{
		Sender:       validator1.AccAddr.String(),
		Orchestrator: validator1.OrchAddr.String(),
		EthAddress:   validator1.EthAddr.String(),
	})
	require.NoError(t, err)

	originalValidator, found := s.App.PeggyKeeper.GetValidatorByEthAddress(s.Ctx, validator1.EthAddr)
	require.True(t, found)
	originalValAddr, err := sdk.ValAddressFromBech32(originalValidator.GetOperator())
	require.NoError(t, err)
	require.Equal(t, validator1.ValAddr, originalValAddr)

	_, err = s.PeggyMsgServer().SetOrchestratorAddresses(s.Ctx, &peggytypes.MsgSetOrchestratorAddresses{
		Sender:       validator2.AccAddr.String(),
		Orchestrator: validator2.OrchAddr.String(),
		EthAddress:   validator2.EthAddr.String(), // Same ETH address - should be rejected
	})
	require.Error(t, err, "expected error when setting duplicate ETH address")
	require.ErrorContains(t, err, "eth address already in use")

	validatorAfterAttempt, found := s.App.PeggyKeeper.GetValidatorByEthAddress(s.Ctx, validator1.EthAddr)
	require.True(t, found)
	valAddrAfterAttempt, err := sdk.ValAddressFromBech32(validatorAfterAttempt.GetOperator())
	require.NoError(t, err)
	require.Equal(t, validator1.ValAddr, valAddrAfterAttempt, "ValidatorByEthAddress mapping should still point to the original validator")
}

func Test_SetOrchestratorAddresses_PreventsFrontRunning(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)

	legitimateValidator := testpeggy.GenerateNewValidatorInfo()
	legitimateValidator.OrchAddr = legitimateValidator.AccAddr
	legitimateValidator.EthAddr = common.HexToAddress("0x3333333333333333333333333333333333333333")

	attacker := testpeggy.GenerateNewValidatorInfo()
	attacker.OrchAddr = attacker.AccAddr
	attacker.EthAddr = legitimateValidator.EthAddr // Attacker targets the same ETH address

	s.AddAnotherValidator(t, attacker)
	s.AddAnotherValidator(t, legitimateValidator)

	_, err := s.PeggyMsgServer().SetOrchestratorAddresses(s.Ctx, &peggytypes.MsgSetOrchestratorAddresses{
		Sender:       attacker.AccAddr.String(),
		Orchestrator: attacker.OrchAddr.String(),
		EthAddress:   attacker.EthAddr.String(),
	})
	require.NoError(t, err)

	_, err = s.PeggyMsgServer().SetOrchestratorAddresses(s.Ctx, &peggytypes.MsgSetOrchestratorAddresses{
		Sender:       legitimateValidator.AccAddr.String(),
		Orchestrator: legitimateValidator.OrchAddr.String(),
		EthAddress:   legitimateValidator.EthAddr.String(),
	})
	require.Error(t, err, "legitimate validator should be able to detect their ETH address was front-run")
	require.ErrorContains(t, err, "eth address already in use")
}

func Test_SetOrchestratorAddresses_SlashingEvidenceTargetsCorrectValidator(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)

	originalValidator := testpeggy.GenerateNewValidatorInfo()
	originalValidator.OrchAddr = originalValidator.AccAddr
	originalValidator.EthAddr = common.HexToAddress("0x4444444444444444444444444444444444444444")

	hijacker := testpeggy.GenerateNewValidatorInfo()
	hijacker.OrchAddr = hijacker.AccAddr
	hijacker.EthAddr = originalValidator.EthAddr // Hijacker uses the same ETH address

	s.AddAnotherValidator(t, originalValidator)
	s.AddAnotherValidator(t, hijacker)

	_, err := s.PeggyMsgServer().SetOrchestratorAddresses(s.Ctx, &peggytypes.MsgSetOrchestratorAddresses{
		Sender:       originalValidator.AccAddr.String(),
		Orchestrator: originalValidator.OrchAddr.String(),
		EthAddress:   originalValidator.EthAddr.String(),
	})
	require.NoError(t, err)

	validatorBeforeHijack, found := s.App.PeggyKeeper.GetValidatorByEthAddress(s.Ctx, originalValidator.EthAddr)
	require.True(t, found)
	valAddrBeforeHijack, err := sdk.ValAddressFromBech32(validatorBeforeHijack.GetOperator())
	require.NoError(t, err)
	require.Equal(t, originalValidator.ValAddr, valAddrBeforeHijack)

	_, err = s.PeggyMsgServer().SetOrchestratorAddresses(s.Ctx, &peggytypes.MsgSetOrchestratorAddresses{
		Sender:       hijacker.AccAddr.String(),
		Orchestrator: hijacker.OrchAddr.String(),
		EthAddress:   hijacker.EthAddr.String(), // Hijacker claims the same ETH address - should be rejected
	})
	require.Error(t, err, "expected error when hijacker tries to claim an already registered ETH address")
	require.ErrorContains(t, err, "eth address already in use")

	validatorAfterHijack, found := s.App.PeggyKeeper.GetValidatorByEthAddress(s.Ctx, originalValidator.EthAddr)
	require.True(t, found)
	valAddrAfterHijack, err := sdk.ValAddressFromBech32(validatorAfterHijack.GetOperator())
	require.NoError(t, err)

	require.Equal(t, originalValidator.ValAddr, valAddrAfterHijack,
		"GetValidatorByEthAddress should return the ORIGINAL validator, not the hijacker. "+
			"If the hijacker's validator is returned, slashing evidence would target the wrong validator.")
}

func Test_ConfirmBatch_RejectUnbonded(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	vs := testpeggy.GetDefaultValidatorSet()
	s.SetupValidators(t, vs...)

	val := testpeggy.GenerateNewValidatorInfo()
	s.AddAnotherValidator(t, val)

	_, err := s.PeggyMsgServer().SetOrchestratorAddresses(s.Ctx, &peggytypes.MsgSetOrchestratorAddresses{
		Sender:       val.AccAddr.String(),
		Orchestrator: val.AccAddr.String(), // no dedicated orch addr
		EthAddress:   val.EthAddr.String(),
	})
	require.NoError(t, err)

	s.EndBlocker(t)

	batch := &peggytypes.OutgoingTxBatch{
		BatchNonce:    123,
		BatchTimeout:  10000,
		TokenContract: "0x3b98C72760f7BBA69D62ED6F48278451251948e7",
		Block:         99999,
	}

	s.App.PeggyKeeper.StoreBatch(s.Ctx, batch)

	msg := &peggytypes.MsgConfirmBatch{
		Nonce:         batch.BatchNonce,
		TokenContract: batch.TokenContract,
		Orchestrator:  val.AccAddr.String(),
		EthSigner:     val.EthAddr.String(),
	}

	// drop the validator
	v, err := s.App.StakingKeeper.GetValidator(s.Ctx, val.ValAddr)
	require.NoError(t, err)

	v.Status = stakingtypes.Unbonded
	require.NoError(t, s.App.StakingKeeper.SetValidator(s.Ctx, v)) // not the way it works in practice but will suffice

	_, err = s.PeggyMsgServer().ConfirmBatch(s.Ctx, msg)
	assert.ErrorIs(t, err, peggytypes.ErrUnbondedValidator)
}
