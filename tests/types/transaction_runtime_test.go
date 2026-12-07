package types

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/make-software/casper-go-sdk/v2/types"
	"github.com/make-software/casper-go-sdk/v2/types/key"
)

func Test_TransactionRuntime_JSON(t *testing.T) {
	seed := key.Hash{1, 2, 3}
	seedArray := `[1,2,3,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]`
	want := types.NewVmCasperV2TransactionRuntime(5, &seed)

	tests := []struct {
		name    string
		runtime types.TransactionRuntime
		json    string
	}{
		{"v1", types.NewVmCasperV1TransactionRuntime(), `"VmCasperV1"`},
		{"v2 without seed", types.NewVmCasperV2TransactionRuntime(5, nil), `{"VmCasperV2":{"transferred_value":5,"seed":null}}`},
		{"v2 with seed", want, `{"VmCasperV2":{"transferred_value":5,"seed":` + seedArray + `}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(tt.runtime)
			require.NoError(t, err)
			require.JSONEq(t, tt.json, string(encoded))

			var decoded types.TransactionRuntime
			require.NoError(t, json.Unmarshal(encoded, &decoded))
			require.Equal(t, tt.runtime, decoded)
		})
	}

	seedTests := []struct {
		name    string
		seed    string
		wantErr bool
	}{
		{"hex seed", `"` + seed.ToHex() + `"`, false},
		{"short seed", `[1]`, true},
		{"long seed", `[` + strings.Repeat("0,", 32) + `0]`, true},
	}

	for _, tt := range seedTests {
		t.Run("decode "+tt.name, func(t *testing.T) {
			var decoded types.TransactionRuntime
			err := json.Unmarshal([]byte(`{"VmCasperV2":{"transferred_value":5,"seed":`+tt.seed+`}}`), &decoded)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, want, decoded)
		})
	}
}
