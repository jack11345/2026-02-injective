package types_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"reflect"
	"strings"
	"testing"

	"cosmossdk.io/math"
	cosmos_proto "github.com/cosmos/cosmos-proto"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	gogoproto "github.com/cosmos/gogoproto/proto"
	gogodescriptor "github.com/cosmos/gogoproto/protoc-gen-gogo/descriptor"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/InjectiveLabs/injective-core/injective-chain/modules/peggy/types"
)

const (
	protoPackage    = "injective.peggy.v1"
	protoFilePrefix = "injective/peggy/v1/"
	aminoMsgPrefix  = "peggy/"
)

// discoverProtoFiles returns all proto files registered for the peggy module.
// This automatically discovers files by scanning AllFileDescriptors for files
// matching the module's path prefix.
func discoverProtoFiles() []string {
	var files []string
	for fileName := range gogoproto.AllFileDescriptors() {
		if strings.HasPrefix(fileName, protoFilePrefix) {
			files = append(files, fileName)
		}
	}
	return files
}

// getMsgTypesFromProtoFile discovers Msg types (types starting with "Msg" but not ending
// with "Response") from a proto file descriptor.
func getMsgTypesFromProtoFile(protoFileName string) ([]gogoproto.Message, error) {
	allFiles := gogoproto.AllFileDescriptors()

	gzippedFd, ok := allFiles[protoFileName]
	if !ok {
		return nil, nil
	}

	reader, err := gzip.NewReader(bytes.NewReader(gzippedFd))
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	fdBytes, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	fd := &gogodescriptor.FileDescriptorProto{}
	if err := gogoproto.Unmarshal(fdBytes, fd); err != nil {
		return nil, err
	}

	var msgTypes []gogoproto.Message

	for _, msgDesc := range fd.GetMessageType() {
		msgName := msgDesc.GetName()

		// Filter for Msg types (not Response types)
		if !strings.HasPrefix(msgName, "Msg") || strings.HasSuffix(msgName, "Response") {
			continue
		}

		fullProtoName := protoPackage + "." + msgName
		msgType := gogoproto.MessageType(fullProtoName)
		if msgType == nil {
			continue
		}

		msg := reflect.New(msgType.Elem()).Interface().(gogoproto.Message)
		msgTypes = append(msgTypes, msg)
	}

	return msgTypes, nil
}

// getAllMsgTypes discovers all Msg types from the peggy module's proto files.
func getAllMsgTypes() ([]gogoproto.Message, error) {
	var allMsgTypes []gogoproto.Message
	for _, protoFile := range discoverProtoFiles() {
		msgTypes, err := getMsgTypesFromProtoFile(protoFile)
		if err != nil {
			return nil, err
		}
		allMsgTypes = append(allMsgTypes, msgTypes...)
	}
	return allMsgTypes, nil
}

// getRegisteredAminoTypeNames returns all type names registered in the amino codec.
func getRegisteredAminoTypeNames() (map[string]bool, error) {
	var buf bytes.Buffer
	if err := types.ModuleCdc.PrintTypes(&buf); err != nil {
		return nil, err
	}

	registered := make(map[string]bool)
	for _, line := range strings.Split(buf.String(), "\n") {
		parts := strings.Split(line, "|")
		if len(parts) >= 3 {
			typeName := strings.TrimSpace(parts[2])
			if typeName != "" && typeName != "Name" {
				registered[typeName] = true
			}
		}
	}
	return registered, nil
}

// TestAllMsgTypesRegisteredInAminoCodec verifies that all Msg types defined in
// the peggy proto files are registered in the legacy amino codec.
func TestAllMsgTypesRegisteredInAminoCodec(t *testing.T) {
	t.Parallel()

	msgTypes, err := getAllMsgTypes()
	require.NoError(t, err)
	require.NotEmpty(t, msgTypes, "Should discover Msg types from proto files")
	t.Logf("Discovered %d Msg types from proto files", len(msgTypes))

	registeredTypes, err := getRegisteredAminoTypeNames()
	require.NoError(t, err)

	var missingInAmino []string

	for _, msg := range msgTypes {
		goTypeName := reflect.TypeOf(msg).Elem().Name()
		expectedAminoName := aminoMsgPrefix + goTypeName

		if !registeredTypes[expectedAminoName] {
			missingInAmino = append(missingInAmino, goTypeName)
		}
	}

	if len(missingInAmino) > 0 {
		t.Errorf("The following Msg types are NOT registered in RegisterLegacyAminoCodec:\n  - %s\n\n"+
			"Please add them to RegisterLegacyAminoCodec in codec.go",
			strings.Join(missingInAmino, "\n  - "))
	}
}

// TestAllMsgTypesImplementSdkMsg verifies that all Msg types defined in the peggy
// proto files implement the sdk.Msg interface.
func TestAllMsgTypesImplementSdkMsg(t *testing.T) {
	t.Parallel()

	msgTypes, err := getAllMsgTypes()
	require.NoError(t, err)
	require.NotEmpty(t, msgTypes, "Should discover Msg types from proto files")

	sdkMsgInterface := reflect.TypeOf((*sdk.Msg)(nil)).Elem()

	var notImplementingSdkMsg []string

	for _, msg := range msgTypes {
		typeName := gogoproto.MessageName(msg)
		msgType := reflect.TypeOf(msg)

		if !msgType.Implements(sdkMsgInterface) {
			notImplementingSdkMsg = append(notImplementingSdkMsg, typeName)
		}
	}

	if len(notImplementingSdkMsg) > 0 {
		t.Errorf("The following Msg types do NOT implement sdk.Msg:\n  - %s\n\n"+
			"Please ensure they implement sdk.Msg and are added to RegisterInterfaces in codec.go",
			strings.Join(notImplementingSdkMsg, "\n  - "))
	}
}

// TestAllMsgTypesRegisteredInInterfaceRegistry verifies that all Msg types defined in
// the peggy proto files are registered in the interface registry (RegisterInterfaces function).
func TestAllMsgTypesRegisteredInInterfaceRegistry(t *testing.T) {
	t.Parallel()

	msgTypes, err := getAllMsgTypes()
	require.NoError(t, err)
	require.NotEmpty(t, msgTypes, "Should discover Msg types from proto files")
	t.Logf("Discovered %d Msg types from proto files", len(msgTypes))

	registry := codectypes.NewInterfaceRegistry()
	types.RegisterInterfaces(registry)

	var missingInRegistry []string

	for _, msg := range msgTypes {
		goTypeName := reflect.TypeOf(msg).Elem().Name()
		typeURL := "/" + gogoproto.MessageName(msg)

		if _, err := registry.Resolve(typeURL); err != nil {
			missingInRegistry = append(missingInRegistry, goTypeName)
		}
	}

	if len(missingInRegistry) > 0 {
		t.Errorf("The following Msg types are NOT registered in RegisterInterfaces:\n  - %s\n\n"+
			"Please add them to RegisterInterfaces in codec.go",
			strings.Join(missingInRegistry, "\n  - "))
	}
}

// anyFieldInfo contains information about an Any field discovered from proto descriptors.
type anyFieldInfo struct {
	messageName      string // Full proto message name containing the Any field
	fieldName        string // Name of the Any field
	acceptsInterface string // Interface name from cosmos_proto.accepts_interface
}

// implementsInfo contains information about a message that implements an interface.
type implementsInfo struct {
	messageName string   // Full proto message name
	interfaces  []string // List of interfaces it implements
}

// getFileDescriptor parses a proto file from the embedded descriptors.
// Returns the protobuf v2 FileDescriptorProto which supports extension reading.
func getFileDescriptor(protoFileName string) (*descriptorpb.FileDescriptorProto, error) {
	allFiles := gogoproto.AllFileDescriptors()

	gzippedFd, ok := allFiles[protoFileName]
	if !ok {
		return nil, nil
	}

	reader, err := gzip.NewReader(bytes.NewReader(gzippedFd))
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	fdBytes, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	// Use protobuf v2 types for extension support
	fd := &descriptorpb.FileDescriptorProto{}
	if err := proto.Unmarshal(fdBytes, fd); err != nil {
		return nil, err
	}

	return fd, nil
}

// discoverAnyFieldsWithInterfaces scans proto files to find Any fields with
// cosmos_proto.accepts_interface annotations.
func discoverAnyFieldsWithInterfaces(protoFiles []string) ([]anyFieldInfo, error) {
	var anyFields []anyFieldInfo

	for _, protoFile := range protoFiles {
		fd, err := getFileDescriptor(protoFile)
		if err != nil {
			return nil, err
		}
		if fd == nil {
			continue
		}

		pkgName := fd.GetPackage()

		for _, msgDesc := range fd.GetMessageType() {
			msgFullName := pkgName + "." + msgDesc.GetName()

			for _, fieldDesc := range msgDesc.GetField() {
				// Check if field is of type google.protobuf.Any
				if fieldDesc.GetTypeName() != ".google.protobuf.Any" {
					continue
				}

				// Check for cosmos_proto.accepts_interface extension
				opts := fieldDesc.GetOptions()
				if opts == nil {
					continue
				}

				if proto.HasExtension(opts, cosmos_proto.E_AcceptsInterface) {
					iface := proto.GetExtension(opts, cosmos_proto.E_AcceptsInterface).(string)
					if iface != "" {
						anyFields = append(anyFields, anyFieldInfo{
							messageName:      msgFullName,
							fieldName:        fieldDesc.GetName(),
							acceptsInterface: iface,
						})
					}
				}
			}
		}
	}

	return anyFields, nil
}

// discoverInterfaceImplementations scans proto files to find messages with
// cosmos_proto.implements_interface annotations.
func discoverInterfaceImplementations(protoFiles []string) ([]implementsInfo, error) {
	var implementations []implementsInfo

	for _, protoFile := range protoFiles {
		fd, err := getFileDescriptor(protoFile)
		if err != nil {
			return nil, err
		}
		if fd == nil {
			continue
		}

		pkgName := fd.GetPackage()

		for _, msgDesc := range fd.GetMessageType() {
			opts := msgDesc.GetOptions()
			if opts == nil {
				continue
			}

			if proto.HasExtension(opts, cosmos_proto.E_ImplementsInterface) {
				ifaces := proto.GetExtension(opts, cosmos_proto.E_ImplementsInterface).([]string)
				if len(ifaces) > 0 {
					implementations = append(implementations, implementsInfo{
						messageName: pkgName + "." + msgDesc.GetName(),
						interfaces:  ifaces,
					})
				}
			}
		}
	}

	return implementations, nil
}

// buildInterfaceToImplementationsMap creates a map from interface name to list of
// implementing message names.
func buildInterfaceToImplementationsMap(implementations []implementsInfo) map[string][]string {
	result := make(map[string][]string)
	for _, impl := range implementations {
		for _, iface := range impl.interfaces {
			result[iface] = append(result[iface], impl.messageName)
		}
	}
	return result
}

// createTestInstance creates a test instance of a message type with minimal required fields.
// Returns nil if the type is not found or cannot be instantiated.
func createTestInstance(protoTypeName string) gogoproto.Message {
	msgType := gogoproto.MessageType(protoTypeName)
	if msgType == nil {
		return nil
	}

	msg := reflect.New(msgType.Elem()).Interface().(gogoproto.Message)

	// Handle types that require specific initialization to avoid panics
	switch m := msg.(type) {
	case *types.Valset:
		m.RewardAmount = math.ZeroInt()
	}

	return msg
}

// TestAllAnyFieldsHaveRegisteredImplementations verifies that all Any fields with
// cosmos_proto.accepts_interface annotations have their implementations properly
// registered in the interface registry, allowing the codec to unpack them.
//
// This test automatically discovers:
// 1. Any fields annotated with (cosmos_proto.accepts_interface) in proto files
// 2. Messages annotated with (cosmos_proto.implements_interface) in proto files
// 3. Verifies each implementation can be unpacked into its declared interface
//
// This ensures that future additions of Any fields or interface implementations
// will be caught if not properly registered, preventing issues like the
// MsgSubmitBadSignatureEvidence bug where validators couldn't be slashed.
func TestAllAnyFieldsHaveRegisteredImplementations(t *testing.T) {
	t.Parallel()

	// Discover Any fields with interface annotations
	protoFiles := discoverProtoFiles()
	anyFields, err := discoverAnyFieldsWithInterfaces(protoFiles)
	require.NoError(t, err)

	if len(anyFields) == 0 {
		t.Skip("No Any fields with cosmos_proto.accepts_interface found")
	}

	t.Logf("Discovered %d Any field(s) with interface annotations:", len(anyFields))
	for _, af := range anyFields {
		t.Logf("  - %s.%s accepts %s", af.messageName, af.fieldName, af.acceptsInterface)
	}

	// Discover interface implementations
	implementations, err := discoverInterfaceImplementations(protoFiles)
	require.NoError(t, err)

	t.Logf("Discovered %d message(s) with implements_interface annotations:", len(implementations))
	for _, impl := range implementations {
		t.Logf("  - %s implements %v", impl.messageName, impl.interfaces)
	}

	// Build interface -> implementations map
	ifaceToImpls := buildInterfaceToImplementationsMap(implementations)

	// Set up codec with registered interfaces
	interfaceRegistry := codectypes.NewInterfaceRegistry()
	types.RegisterInterfaces(interfaceRegistry)
	cdc := codec.NewProtoCodec(interfaceRegistry)

	// Test each Any field
	for _, af := range anyFields {
		impls, ok := ifaceToImpls[af.acceptsInterface]
		if !ok || len(impls) == 0 {
			t.Errorf("Any field %s.%s accepts interface %s but no implementations found with "+
				"(cosmos_proto.implements_interface) annotation",
				af.messageName, af.fieldName, af.acceptsInterface)
			continue
		}

		// Get the list of implementations registered for this interface
		registeredImpls := interfaceRegistry.ListImplementations(af.acceptsInterface)
		registeredImplSet := make(map[string]bool)
		for _, impl := range registeredImpls {
			registeredImplSet[impl] = true
		}

		// Test each implementation
		for _, implName := range impls {
			t.Run(af.messageName+"."+af.fieldName+"/"+implName, func(t *testing.T) {
				// Create test instance
				impl := createTestInstance(implName)
				require.NotNil(t, impl, "Failed to create instance of %s", implName)

				// Pack into Any
				anyValue, err := codectypes.NewAnyWithValue(impl)
				require.NoError(t, err, "Failed to pack %s into Any", implName)

				// Marshal and unmarshal to simulate network transmission
				// This clears the cached value, forcing reliance on interface registry
				anyBytes, err := cdc.Marshal(anyValue)
				require.NoError(t, err, "Failed to marshal Any containing %s", implName)

				deserializedAny := &codectypes.Any{}
				require.NoError(t, cdc.Unmarshal(anyBytes, deserializedAny),
					"Failed to unmarshal Any containing %s", implName)

				// Verify the type URL is correct
				expectedTypeURL := "/" + implName
				require.Equal(t, expectedTypeURL, deserializedAny.TypeUrl,
					"TypeUrl mismatch for %s", implName)

				// Check if this implementation is registered for the specific interface
				// This is the critical check - ListImplementations returns only types
				// that are registered via RegisterInterface for this specific interface
				require.True(t, registeredImplSet[expectedTypeURL],
					"Type %s is NOT registered as implementation of interface %q. "+
						"Add it to RegisterInterfaces in codec.go:\n\n"+
						"    registry.RegisterInterface(\n"+
						"        %q,\n"+
						"        (*YourInterfaceType)(nil),\n"+
						"        &%s{},\n"+
						"    )\n",
					implName, af.acceptsInterface, af.acceptsInterface,
					implName[strings.LastIndex(implName, ".")+1:])
			})
		}
	}
}
