package types

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/make-software/casper-go-sdk/v2/types/key"
	"github.com/make-software/casper-go-sdk/v2/types/serialization"
	"github.com/make-software/casper-go-sdk/v2/types/serialization/encoding"
)

// TransactionRuntime Package transaction types.
const (
	TransactionRuntimeTagVmCasperV1 = iota
	TransactionRuntimeTagVmCasperV2
)

const (
	TransferredValueIndex = 1
	SeedValueIndex        = 2
)

type TransactionRuntime struct {
	VmCasperV1 *struct{}
	VmCasperV2 *struct {
		Seed             *key.Hash `json:"seed,omitempty"`
		TransferredValue uint64    `json:"transferred_value"`
	} `json:"VmCasperV2,omitempty"`
}

func (t TransactionRuntime) IsVmCasperV1() bool {
	return t.VmCasperV1 != nil
}

func (t TransactionRuntime) IsVmCasperV2() bool {
	return t.VmCasperV2 != nil
}

func NewVmCasperV1TransactionRuntime() TransactionRuntime {
	return TransactionRuntime{
		VmCasperV1: &struct{}{},
	}
}

func NewVmCasperV2TransactionRuntime(transferredValue uint64, seed *key.Hash) TransactionRuntime {
	return TransactionRuntime{
		VmCasperV2: &struct {
			Seed             *key.Hash `json:"seed,omitempty"`
			TransferredValue uint64    `json:"transferred_value"`
		}{Seed: seed, TransferredValue: transferredValue},
	}
}

func (t TransactionRuntime) RuntimeTag() byte {
	if t.VmCasperV1 != nil {
		return TransactionRuntimeTagVmCasperV1
	} else if t.VmCasperV2 != nil {
		return TransactionRuntimeTagVmCasperV2
	}
	return 0
}

func (t *TransactionRuntime) Bytes() ([]byte, error) {
	builder, err := serialization.NewCallTableSerializationEnvelopeBuilder(t.serializedFieldLengths())
	if err != nil {
		return nil, err
	}

	if t.IsVmCasperV1() {
		if err = builder.AddField(TagFieldIndex, []byte{t.RuntimeTag()}); err != nil {
			return nil, err
		}
	} else if t.IsVmCasperV2() {
		if err = builder.AddField(TagFieldIndex, []byte{t.RuntimeTag()}); err != nil {
			return nil, err
		}

		transferredValueBytes, _ := encoding.NewU64ToBytesEncoder(t.VmCasperV2.TransferredValue).Bytes()
		if err = builder.AddField(TransferredValueIndex, transferredValueBytes); err != nil {
			return nil, err
		}

		var seedBytes []byte
		if t.VmCasperV2.Seed != nil {
			seedBytes = []byte{1} // Option Some tag
			seedBytes = append(seedBytes, t.VmCasperV2.Seed.Bytes()...)
		} else {
			seedBytes = []byte{0} // Option none tag
		}
		if err = builder.AddField(SeedValueIndex, seedBytes); err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("invalid TransactionRuntime")
	}

	return builder.BinaryPayloadBytes()
}

func (t *TransactionRuntime) SerializedLength() int {
	envelope := serialization.CallTableSerializationEnvelope{}
	return envelope.EstimateSize(t.serializedFieldLengths())
}

func (t TransactionRuntime) serializedFieldLengths() []int {
	if t.VmCasperV1 != nil {
		return []int{encoding.U8SerializedLength}
	} else if t.VmCasperV2 != nil {
		var seedSerializedLength int
		if t.VmCasperV2.Seed != nil {
			seedSerializedLength = key.ByteHashLen
		}

		return []int{
			encoding.U8SerializedLength,
			encoding.U64SerializedLength,
			encoding.U8SerializedLength + seedSerializedLength,
		}
	}
	return []int{}
}

// vmCasperV2JSON mirrors casper-types `TransactionRuntimeParams::VmCasperV2`,
// where seed is `Option<[u8; 32]>` and is encoded as a JSON array of numbers.
type vmCasperV2JSON struct {
	TransferredValue uint64    `json:"transferred_value"`
	Seed             *seedJSON `json:"seed"`
}

// seedJSON is marshaled as an array of numbers by default. On input it also accepts
// the hex string form previously supported by the SDK.
type seedJSON [key.ByteHashLen]byte

func (s *seedJSON) UnmarshalJSON(data []byte) error {
	var values []byte
	if len(data) > 0 && data[0] == '"' {
		var hexString string
		if err := json.Unmarshal(data, &hexString); err != nil {
			return err
		}
		decoded, err := hex.DecodeString(hexString)
		if err != nil {
			return fmt.Errorf("invalid seed: %w", err)
		}
		values = decoded
	} else if err := json.Unmarshal(data, &values); err != nil {
		return fmt.Errorf("invalid seed: %w", err)
	}

	if len(values) != key.ByteHashLen {
		return fmt.Errorf("invalid seed length: expected %d, got %d", key.ByteHashLen, len(values))
	}
	copy(s[:], values)
	return nil
}

func (t TransactionRuntime) MarshalJSON() ([]byte, error) {
	if t.VmCasperV1 != nil {
		return json.Marshal("VmCasperV1")
	}

	if t.VmCasperV2 != nil {
		v2 := vmCasperV2JSON{TransferredValue: t.VmCasperV2.TransferredValue}
		if t.VmCasperV2.Seed != nil {
			seed := seedJSON(*t.VmCasperV2.Seed)
			v2.Seed = &seed
		}
		return json.Marshal(map[string]vmCasperV2JSON{"VmCasperV2": v2})
	}

	return nil, errors.New("unknown target runtime type")
}

func (t *TransactionRuntime) UnmarshalJSON(data []byte) error {
	var vmCasperV1 string
	if err := json.Unmarshal(data, &vmCasperV1); err == nil && vmCasperV1 == "VmCasperV1" {
		t.VmCasperV1 = &struct{}{}
		return nil
	}

	var runtime struct {
		VmCasperV2 *vmCasperV2JSON `json:"VmCasperV2"`
	}
	if err := json.Unmarshal(data, &runtime); err == nil && runtime.VmCasperV2 != nil {
		var seed *key.Hash
		if runtime.VmCasperV2.Seed != nil {
			hash := key.Hash(*runtime.VmCasperV2.Seed)
			seed = &hash
		}
		*t = NewVmCasperV2TransactionRuntime(runtime.VmCasperV2.TransferredValue, seed)
		return nil
	}

	return errors.New("unknown target runtime type")
}
