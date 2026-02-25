package keeper_test

import (
	"encoding/hex"
	"testing"
	"time"

	"cosmossdk.io/math"
	"github.com/stretchr/testify/assert"

	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"

	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/testpeggy"
	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/types"
)

// Test_SubmitBadSignatureEvidence_OutgoingTxBatch_InterfaceRegistry tests that
// OutgoingTxBatch can be properly unpacked from an Any field after protobuf
// serialization/deserialization. This simulates what happens when a real
// transaction is broadcast to the network and decoded by a node.
//
// This test validates the fix for the missing EthereumSigned interface registration
// as described in ADR-019. Without proper registration, the node cannot decode
// transactions containing OutgoingTxBatch in the Subject field, effectively
// disabling the slashing mechanism for malicious validators (PEGGYSLASH-01).
func Test_SubmitBadSignatureEvidence_OutgoingTxBatch_InterfaceRegistry(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	cdc := s.App.AppCodec()

	batch := types.OutgoingTxBatch{
		BatchNonce:    123,
		BatchTimeout:  456,
		TokenContract: "0x3c9289da00b02dC623d0D8D907619890301D26d4",
		Block:         789,
	}

	anyValue, err := codectypes.NewAnyWithValue(&batch)
	require.NoError(t, err)

	originalMsg := &types.MsgSubmitBadSignatureEvidence{
		Subject:   anyValue,
		Signature: "test_signature",
		Sender:    "inj1f2kdg34689x93cvw2y59z7y46dvz2fk8g3cggx",
	}

	// Marshal the message to bytes (simulates transaction serialization)
	msgBytes, err := cdc.Marshal(originalMsg)
	require.NoError(t, err, "marshaling MsgSubmitBadSignatureEvidence should succeed")

	// Unmarshal from bytes (simulates transaction deserialization at the node)
	// This loses the cached value in the Any field
	deserializedMsg := &types.MsgSubmitBadSignatureEvidence{}
	err = cdc.Unmarshal(msgBytes, deserializedMsg)
	require.NoError(t, err, "unmarshaling MsgSubmitBadSignatureEvidence should succeed")

	// Now try to unpack the Subject field - this requires the interface registry
	// to have OutgoingTxBatch registered as an implementation of EthereumSigned
	var subject types.EthereumSigned
	err = cdc.UnpackAny(deserializedMsg.Subject, &subject)
	require.NoError(t, err, "UnpackAny for OutgoingTxBatch should succeed - "+
		"if this fails, OutgoingTxBatch is not registered in the interface registry "+
		"as an implementation of EthereumSigned (see ADR-019)")

	// Verify the unpacked value matches the original
	unpackedBatch, ok := subject.(*types.OutgoingTxBatch)
	require.True(t, ok, "unpacked subject should be *OutgoingTxBatch")
	require.Equal(t, batch.BatchNonce, unpackedBatch.BatchNonce)
	require.Equal(t, batch.BatchTimeout, unpackedBatch.BatchTimeout)
	require.Equal(t, batch.TokenContract, unpackedBatch.TokenContract)
	require.Equal(t, batch.Block, unpackedBatch.Block)
}

// Test_SubmitBadSignatureEvidence_Valset_InterfaceRegistry tests that
// Valset can be properly unpacked from an Any field after protobuf
// serialization/deserialization. This simulates what happens when a real
// transaction is broadcast to the network and decoded by a node.
//
// This test validates the fix for the missing EthereumSigned interface registration
// as described in ADR-019. Without proper registration, the node cannot decode
// transactions containing Valset in the Subject field, effectively
// disabling the slashing mechanism for malicious validators (PEGGYSLASH-01).
func Test_SubmitBadSignatureEvidence_Valset_InterfaceRegistry(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	cdc := s.App.AppCodec()

	valset := types.Valset{
		Nonce: 999,
		Members: []*types.BridgeValidator{
			{
				Power:           100,
				EthereumAddress: "0x1234567890123456789012345678901234567890",
			},
		},
		Height:       12345,
		RewardToken:  "0xABCDEF0123456789ABCDEF0123456789ABCDEF01",
		RewardAmount: math.ZeroInt(),
	}

	anyValue, err := codectypes.NewAnyWithValue(&valset)
	require.NoError(t, err)

	originalMsg := &types.MsgSubmitBadSignatureEvidence{
		Subject:   anyValue,
		Signature: "test_signature",
		Sender:    "inj1f2kdg34689x93cvw2y59z7y46dvz2fk8g3cggx",
	}

	// Marshal the message to bytes (simulates transaction serialization)
	msgBytes, err := cdc.Marshal(originalMsg)
	require.NoError(t, err, "marshaling MsgSubmitBadSignatureEvidence should succeed")

	// Unmarshal from bytes (simulates transaction deserialization at the node)
	// This loses the cached value in the Any field
	deserializedMsg := &types.MsgSubmitBadSignatureEvidence{}
	err = cdc.Unmarshal(msgBytes, deserializedMsg)
	require.NoError(t, err, "unmarshaling MsgSubmitBadSignatureEvidence should succeed")

	// Now try to unpack the Subject field - this requires the interface registry
	// to have Valset registered as an implementation of EthereumSigned
	var subject types.EthereumSigned
	err = cdc.UnpackAny(deserializedMsg.Subject, &subject)
	require.NoError(t, err, "UnpackAny for Valset should succeed - "+
		"if this fails, Valset is not registered in the interface registry "+
		"as an implementation of EthereumSigned (see ADR-019)")

	// Verify the unpacked value matches the original
	unpackedValset, ok := subject.(*types.Valset)
	require.True(t, ok, "unpacked subject should be *Valset")
	require.Equal(t, valset.Nonce, unpackedValset.Nonce)
	require.Equal(t, valset.Height, unpackedValset.Height)
	require.Equal(t, valset.RewardToken, unpackedValset.RewardToken)
	require.Len(t, unpackedValset.Members, 1)
	require.Equal(t, valset.Members[0].Power, unpackedValset.Members[0].Power)
}

// Test_SubmitBadSignatureEvidence_FullFlow_OutgoingTxBatch tests the complete flow
// of submitting bad signature evidence with an OutgoingTxBatch after the message
// has been serialized and deserialized (simulating real network transmission).
// This ensures that CheckBadSignatureEvidence works correctly with deserialized messages.
func Test_SubmitBadSignatureEvidence_FullFlow_OutgoingTxBatch(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	s.SetupValidators(t, testpeggy.GetDefaultValidatorSet()...)
	cdc := s.App.AppCodec()
	peggyID := s.App.PeggyKeeper.GetPeggyID(s.Ctx)

	batch := types.OutgoingTxBatch{
		BatchNonce:    999,
		BatchTimeout:  888,
		TokenContract: "0x3c9289da00b02dC623d0D8D907619890301D26d4",
		Block:         777,
	}

	checkpoint := batch.GetCheckpoint(peggyID)

	anyValue, err := codectypes.NewAnyWithValue(&batch)
	require.NoError(t, err)

	privKey, err := crypto.GenerateKey()
	require.NoError(t, err)
	ethAddress := crypto.PubkeyToAddress(privKey.PublicKey)
	s.App.PeggyKeeper.SetEthAddressForValidator(s.Ctx, testpeggy.ValAddrs[0], ethAddress)

	ethSignature, err := types.NewEthereumSignature(checkpoint, privKey)
	require.NoError(t, err)

	originalMsg := &types.MsgSubmitBadSignatureEvidence{
		Subject:   anyValue,
		Signature: hex.EncodeToString(ethSignature),
		Sender:    "inj1f2kdg34689x93cvw2y59z7y46dvz2fk8g3cggx",
	}

	// Simulate network serialization/deserialization
	msgBytes, err := cdc.Marshal(originalMsg)
	require.NoError(t, err)

	deserializedMsg := &types.MsgSubmitBadSignatureEvidence{}
	err = cdc.Unmarshal(msgBytes, deserializedMsg)
	require.NoError(t, err)

	// This should work - the keeper should be able to unpack and process the message
	err = s.App.PeggyKeeper.CheckBadSignatureEvidence(s.Ctx, deserializedMsg)
	require.NoError(t, err, "CheckBadSignatureEvidence should succeed with deserialized message - "+
		"if this fails, the interface registry is missing EthereumSigned implementations")

	// Verify the validator was jailed
	val, err := s.App.StakingKeeper.Validator(s.Ctx, testpeggy.ValAddrs[0])
	require.NoError(t, err)
	require.True(t, val.IsJailed(), "validator should be jailed after bad signature evidence")
}

// Test_SubmitBadSignatureEvidence_FullFlow_Valset tests the complete flow
// of submitting bad signature evidence with a Valset after the message
// has been serialized and deserialized (simulating real network transmission).
// This ensures that CheckBadSignatureEvidence works correctly with deserialized messages.
func Test_SubmitBadSignatureEvidence_FullFlow_Valset(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	s.SetupValidators(t, testpeggy.GetDefaultValidatorSet()...)
	cdc := s.App.AppCodec()
	peggyID := s.App.PeggyKeeper.GetPeggyID(s.Ctx)

	valset := types.Valset{
		Nonce: 999,
		Members: []*types.BridgeValidator{
			{
				Power:           100,
				EthereumAddress: "0x1234567890123456789012345678901234567890",
			},
		},
		Height:       12345,
		RewardToken:  "0xABCDEF0123456789ABCDEF0123456789ABCDEF01",
		RewardAmount: math.ZeroInt(),
	}

	checkpoint := valset.GetCheckpoint(peggyID)

	anyValue, err := codectypes.NewAnyWithValue(&valset)
	require.NoError(t, err)

	privKey, err := crypto.GenerateKey()
	require.NoError(t, err)
	ethAddress := crypto.PubkeyToAddress(privKey.PublicKey)
	s.App.PeggyKeeper.SetEthAddressForValidator(s.Ctx, testpeggy.ValAddrs[0], ethAddress)

	ethSignature, err := types.NewEthereumSignature(checkpoint, privKey)
	require.NoError(t, err)

	originalMsg := &types.MsgSubmitBadSignatureEvidence{
		Subject:   anyValue,
		Signature: hex.EncodeToString(ethSignature),
		Sender:    "inj1f2kdg34689x93cvw2y59z7y46dvz2fk8g3cggx",
	}

	// Simulate network serialization/deserialization
	msgBytes, err := cdc.Marshal(originalMsg)
	require.NoError(t, err)

	deserializedMsg := &types.MsgSubmitBadSignatureEvidence{}
	err = cdc.Unmarshal(msgBytes, deserializedMsg)
	require.NoError(t, err)

	// This should work - the keeper should be able to unpack and process the message
	err = s.App.PeggyKeeper.CheckBadSignatureEvidence(s.Ctx, deserializedMsg)
	require.NoError(t, err, "CheckBadSignatureEvidence should succeed with deserialized message - "+
		"if this fails, the interface registry is missing EthereumSigned implementations")

	// Verify the validator was jailed
	val, err := s.App.StakingKeeper.Validator(s.Ctx, testpeggy.ValAddrs[0])
	require.NoError(t, err)
	require.True(t, val.IsJailed(), "validator should be jailed after bad signature evidence")
}

func Test_SubmitBadSignatureEvidenceBatchExists(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	s.SetupValidators(t, testpeggy.GetDefaultValidatorSet()...)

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

	// CREATE BATCH

	// add some TX to the pool
	for i, v := range []uint64{2, 3, 2, 1} {
		amount := types.NewERC20Token(uint64(i+100), myTokenContractAddr).PeggyCoin()
		fee := types.NewERC20Token(v, myTokenContractAddr).PeggyCoin()
		_, err := s.App.PeggyKeeper.AddToOutgoingPool(s.Ctx, mySender, myReceiver, amount, fee)
		require.NoError(t, err)
	}

	// when
	s.Ctx = s.Ctx.WithBlockTime(now)

	goodBatch, err := s.App.PeggyKeeper.BuildOutgoingTXBatch(s.Ctx, myTokenContractAddr, 2)
	require.NoError(t, err)

	any, _ := codectypes.NewAnyWithValue(goodBatch)

	msg := types.MsgSubmitBadSignatureEvidence{
		Subject:   any,
		Signature: "foo",
	}

	err = s.App.PeggyKeeper.CheckBadSignatureEvidence(s.Ctx, &msg)
	require.EqualError(t, err, "Checkpoint exists, cannot slash: invalid")
}

func Test_SubmitBadSignatureEvidenceSlash(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	s.SetupValidators(t, testpeggy.GetDefaultValidatorSet()...)

	batch := types.OutgoingTxBatch{
		BatchTimeout: 420,
	}

	checkpoint := batch.GetCheckpoint(s.App.PeggyKeeper.GetPeggyID(s.Ctx))

	any, err := codectypes.NewAnyWithValue(&batch)
	require.NoError(t, err)

	privKey, err := crypto.GenerateKey()
	require.NoError(t, err)

	ethAddress := crypto.PubkeyToAddress(privKey.PublicKey)

	s.App.PeggyKeeper.SetEthAddressForValidator(s.Ctx, testpeggy.ValAddrs[0], ethAddress)

	ethSignature, err := types.NewEthereumSignature(checkpoint, privKey)
	require.NoError(t, err)

	msg := types.MsgSubmitBadSignatureEvidence{
		Subject:   any,
		Signature: hex.EncodeToString(ethSignature),
	}

	err = s.App.PeggyKeeper.CheckBadSignatureEvidence(s.Ctx, &msg)
	require.NoError(t, err)

	val, err := s.App.StakingKeeper.Validator(s.Ctx, testpeggy.ValAddrs[0])
	require.NoError(t, err)
	require.True(t, val.IsJailed())
}

func Test_SubmitBadSignatureEvidence_ValidatorSlashedOnlyOnce(t *testing.T) {
	t.Parallel()

	s := testpeggy.NewTestSuite(t)
	s.SetupValidators(t, testpeggy.GetDefaultValidatorSet()...)
	peggyID := s.App.PeggyKeeper.GetPeggyID(s.Ctx)

	pk, err := crypto.GenerateKey()
	require.NoError(t, err)

	// associate val0 with generated eth spk
	s.App.PeggyKeeper.SetEthAddressForValidator(s.Ctx, testpeggy.ValAddrs[0], crypto.PubkeyToAddress(pk.PublicKey))

	badBatch := types.OutgoingTxBatch{
		BatchNonce:    123,
		BatchTimeout:  321,
		TokenContract: "0x3c9289da00b02dC623d0D8D907619890301D26d4",
		Block:         101,
	}

	any, err := codectypes.NewAnyWithValue(&badBatch)
	require.NoError(t, err)

	checkpoint := badBatch.GetCheckpoint(peggyID)
	sig, err := types.NewEthereumSignature(checkpoint, pk)
	require.NoError(t, err)

	msg := types.MsgSubmitBadSignatureEvidence{
		Subject:   any,
		Signature: hex.EncodeToString(sig),
	}

	require.NoError(t, s.App.PeggyKeeper.CheckBadSignatureEvidence(s.Ctx, &msg))

	// sending again with the same evidence won't work
	assert.Error(t, s.App.PeggyKeeper.CheckBadSignatureEvidence(s.Ctx, &msg))
}
