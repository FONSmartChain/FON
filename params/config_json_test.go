// Copyright 2026 The FON Smart Chain Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package params

import (
	"encoding/json"
	"fmt"
	"math/big"
	"testing"
)

// Tests that a chain configuration with ChainID 201022 is read with the fork
// schedule and engine parameters of FSC Mainnet, whether or not it spells them out.
func TestUnmarshalFSCMainnetChainConfig(t *testing.T) {
	const common = `"chainId": 201022, "homesteadBlock": 0, "eip150Block": 0, "eip155Block": 0, "eip158Block": 0, ` +
		`"byzantiumBlock": 0, "constantinopleBlock": 0, "petersburgBlock": 0, "istanbulBlock": 0, "muirGlacierBlock": 0`
	engine := `{"period": 3, "epoch": 200}`
	inputs := map[string]string{
		"complete":  fmt.Sprintf(`{%s, "altairBlock": 0, "vegaBlock": 0, "apos": %s}`, common, engine),
		"no-forks":  fmt.Sprintf(`{%s, "apos": %s}`, common, engine),
		"no-engine": fmt.Sprintf(`{%s}`, common),
	}
	want, err := json.Marshal(FSCChainConfig)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	for name, input := range inputs {
		var cfg ChainConfig
		if err := json.Unmarshal([]byte(input), &cfg); err != nil {
			t.Fatalf("%s: unmarshal failed: %v", name, err)
		}
		have, err := json.Marshal(&cfg)
		if err != nil {
			t.Fatalf("%s: marshal failed: %v", name, err)
		}
		if string(have) != string(want) {
			t.Errorf("%s: config mismatch\nhave %s\nwant %s", name, have, want)
		}
		if !cfg.IsAltair(big.NewInt(1)) || !cfg.IsVega(big.NewInt(1)) {
			t.Errorf("%s: forks not active", name)
		}
	}
}

// Tests that the fork blocks and engine parameters of another chain are taken
// from its configuration as they are.
func TestUnmarshalOtherChainConfig(t *testing.T) {
	input := `{"chainId": 99, "homesteadBlock": 0, "altairBlock": 1, "vegaBlock": 2, "polarisBlock": 7, "capellaBlock": 8, "apos": {"period": 5, "epoch": 100}}`
	var cfg ChainConfig
	if err := json.Unmarshal([]byte(input), &cfg); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	for name, block := range map[string]struct {
		have *big.Int
		want int64
	}{
		"altair":  {cfg.AltairBlock, 1},
		"vega":    {cfg.VegaBlock, 2},
		"polaris": {cfg.PolarisBlock, 7},
		"capella": {cfg.CapellaBlock, 8},
	} {
		if block.have == nil || block.have.Int64() != block.want {
			t.Errorf("%s: have %v, want %d", name, block.have, block.want)
		}
	}
	if cfg.RigelBlock != nil {
		t.Errorf("rigel: have %v, want nil", cfg.RigelBlock)
	}
	if cfg.APoS == nil || cfg.APoS.Period != 5 || cfg.APoS.Epoch != 100 {
		t.Errorf("engine config: have %+v, want period 5 epoch 100", cfg.APoS)
	}
}
