package types

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/make-software/casper-go-sdk/v2/casper"
	"github.com/make-software/casper-go-sdk/v2/types"
	"github.com/make-software/casper-go-sdk/v2/types/clvalue"
	"github.com/make-software/casper-go-sdk/v2/types/key"
)

func Test_TransactionArgs_Bytes(t *testing.T) {
	named := (&types.Args{}).AddArgument("x", *clvalue.NewCLUint8(7))
	namedBytes, err := named.Bytes()
	require.NoError(t, err)

	tests := []struct {
		name    string
		args    types.NamedArgs
		want    []byte
		wantErr error
	}{
		{"named", types.NewNamedArgs(named), append([]byte{0}, namedBytes...), nil},
		{"bytesrepr", types.NewBytesReprArgs([]byte{0xaa, 0xbb}), []byte{1, 2, 0, 0, 0, 0xaa, 0xbb}, nil},
		{"empty", types.NamedArgs{}, nil, types.ErrEmptyTransactionArgs},
		{"both", types.NamedArgs{Args: named, BytesRepr: types.NewBytesReprArgs([]byte{1}).BytesRepr}, nil, types.ErrAmbiguousTransactionArgs},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.args.Bytes()
			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, got)
		})
	}

	t.Run("bytesrepr copies input", func(t *testing.T) {
		data := []byte{0xaa}
		args := types.NewBytesReprArgs(data)
		data[0] = 0xff
		require.Equal(t, types.HexBytes{0xaa}, *args.BytesRepr)
	})
}

func Test_TransactionV1_BytesReprArgs(t *testing.T) {
	keys, err := casper.NewED25519PrivateKeyFromPEMFile("../data/keys/docker-nctl-rc3-secret.pem")
	require.NoError(t, err)
	pubKey := keys.PublicKey()
	seed := key.Hash{1, 2, 3}

	payload, err := types.NewTransactionV1Payload(
		types.InitiatorAddr{PublicKey: &pubKey},
		types.Timestamp(time.Now().UTC()),
		1800000000000,
		"casper-net-1",
		types.PricingMode{Fixed: &types.FixedMode{GasPriceTolerance: 1}},
		types.NewBytesReprArgs([]byte{0xde, 0xad, 0xbe, 0xef}),
		types.TransactionTarget{Session: &types.SessionTarget{
			ModuleBytes: []byte{0x00, 0x61, 0x73, 0x6d},
			Runtime:     types.NewVmCasperV2TransactionRuntime(1, &seed),
		}},
		types.TransactionEntryPoint{Call: &struct{}{}},
		types.TransactionScheduling{Standard: &struct{}{}},
	)
	require.NoError(t, err)

	tx, err := types.MakeTransactionV1(payload)
	require.NoError(t, err)
	require.NoError(t, tx.Sign(keys))

	encoded, err := json.Marshal(tx)
	require.NoError(t, err)
	require.Contains(t, string(encoded), `"args":{"Bytesrepr":"deadbeef"}`)

	var decoded types.TransactionV1
	require.NoError(t, json.Unmarshal(encoded, &decoded))
	require.NoError(t, decoded.Validate())
	require.Equal(t, tx.Hash, decoded.Hash)
}
