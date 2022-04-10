package syscontract

import (
	"math"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/consensus/clique/vmcaller"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/log"
	"github.com/ethereum/go-ethereum/params"
)

var (
	devAdmin        = common.HexToAddress("0x8c23B96f2fb77AaE1ac2832debEE30f09da7af3C")
	devAdminTestnet = common.HexToAddress("0x8c23B96f2fb77AaE1ac2832debEE30f09da7af3C")
)

const (
	developerListCode = "0x"
)

type hardForkDeveloperList struct {
}

func (s *hardForkDeveloperList) GetName() string {
	return DeveloperListContractName
}

func (s *hardForkDeveloperList) Update(config *params.ChainConfig, height *big.Int, state *state.StateDB) (err error) {
	contractCode := common.FromHex(developerListCode)

	//write addressListCode to sys contract
	state.SetCode(DeveloperListContractAddr, contractCode)
	log.Debug("Write code to system contract account", "addr", DeveloperListContractAddr.String(), "code", developerListCode)

	return
}

func (s *hardForkDeveloperList) getAdminByChainId(chainId *big.Int) common.Address {
	if chainId.Cmp(params.MainnetChainConfig.ChainID) == 0 {
		return devAdmin
	}

	return devAdminTestnet
}

func (s *hardForkDeveloperList) Execute(state *state.StateDB, header *types.Header, chainContext core.ChainContext, config *params.ChainConfig) (err error) {

	method := "initialize"
	data, err := GetInteractiveABI()[DeveloperListContractName].Pack(method, s.getAdminByChainId(config.ChainID))
	if err != nil {
		log.Error("Can't pack data for initialize", "error", err)
		return err
	}

	msg := vmcaller.NewLegacyMessage(header.Coinbase, &DeveloperListContractAddr, 0, new(big.Int), math.MaxUint64, new(big.Int), data, false)
	_, err = vmcaller.ExecuteMsg(msg, state, header, chainContext, config)

	return
}
