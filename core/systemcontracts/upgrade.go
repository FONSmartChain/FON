package systemcontracts

import (
	"encoding/hex"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/log"
	"github.com/ethereum/go-ethereum/params"
)

type UpgradeConfig struct {
	BeforeUpgrade upgradeHook
	AfterUpgrade  upgradeHook
	ContractAddr  common.Address
	CommitUrl     string
	Code          string
}

type Upgrade struct {
	UpgradeName string
	Configs     []*UpgradeConfig
}

type upgradeHook func(blockNumber *big.Int, contractAddr common.Address, statedb *state.StateDB) error

const (
	mainNet    = "Mainnet"
	defaultNet = "Default"
)

var (
	GenesisHash common.Hash

	altairUpgrade  = make(map[string]*Upgrade)
	vegaUpgrade    = make(map[string]*Upgrade)
	rigelUpgrade   = make(map[string]*Upgrade)
	denebUpgrade   = make(map[string]*Upgrade)
	siriusUpgrade  = make(map[string]*Upgrade)
	antaresUpgrade = make(map[string]*Upgrade)
	capellaUpgrade = make(map[string]*Upgrade)
)

func UpgradeBuildInSystemContract(config *params.ChainConfig, blockNumber *big.Int, statedb *state.StateDB) {
	if config == nil || blockNumber == nil || statedb == nil {
		return
	}
	var network string
	switch GenesisHash {
	case params.FSCGenesisHash:
		network = mainNet
	default:
		network = defaultNet
	}

	logger := log.New("system-contract-upgrade", network)
	if config.IsOnAltair(blockNumber) {
		applySystemContractUpgrade(altairUpgrade[network], blockNumber, statedb, logger)
	}
	if config.IsOnVega(blockNumber) {
		applySystemContractUpgrade(vegaUpgrade[network], blockNumber, statedb, logger)
	}
	if config.IsOnRigel(blockNumber) {
		applySystemContractUpgrade(rigelUpgrade[network], blockNumber, statedb, logger)
	}
	if config.IsOnDeneb(blockNumber) {
		applySystemContractUpgrade(denebUpgrade[network], blockNumber, statedb, logger)
	}
	if config.IsOnSirius(blockNumber) {
		applySystemContractUpgrade(siriusUpgrade[network], blockNumber, statedb, logger)
	}
	if config.IsOnAntares(blockNumber) {
		applySystemContractUpgrade(antaresUpgrade[network], blockNumber, statedb, logger)
	}
	if config.IsOnCapella(blockNumber) {
		applySystemContractUpgrade(capellaUpgrade[network], blockNumber, statedb, logger)
	}
}

func applySystemContractUpgrade(upgrade *Upgrade, blockNumber *big.Int, statedb *state.StateDB, logger log.Logger) {
	if upgrade == nil {
		logger.Info("Empty upgrade config", "height", blockNumber.String())
		return
	}

	logger.Info(fmt.Sprintf("Apply upgrade %s at height %d", upgrade.UpgradeName, blockNumber.Int64()))
	for _, cfg := range upgrade.Configs {
		logger.Info(fmt.Sprintf("Upgrade contract %s to commit %s", cfg.ContractAddr.String(), cfg.CommitUrl))

		if cfg.BeforeUpgrade != nil {
			err := cfg.BeforeUpgrade(blockNumber, cfg.ContractAddr, statedb)
			if err != nil {
				panic(fmt.Errorf("contract address: %s, execute beforeUpgrade error: %s", cfg.ContractAddr.String(), err.Error()))
			}
		}

		newContractCode, err := hex.DecodeString(cfg.Code)
		if err != nil {
			panic(fmt.Errorf("failed to decode new contract code: %s", err.Error()))
		}
		statedb.SetCode(cfg.ContractAddr, newContractCode)

		if cfg.AfterUpgrade != nil {
			err := cfg.AfterUpgrade(blockNumber, cfg.ContractAddr, statedb)
			if err != nil {
				panic(fmt.Errorf("contract address: %s, execute afterUpgrade error: %s", cfg.ContractAddr.String(), err.Error()))
			}
		}
	}
}
