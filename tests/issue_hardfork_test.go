package tests

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/consensus/clique"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/params"
	"github.com/stretchr/testify/assert"
)

func TestIssueHardFork(t *testing.T) {
	var (
		extraVanity = 32                     // Fixed number of extra-data prefix bytes reserved for signer vanity
		extraSeal   = crypto.SignatureLength // Fixed number of extra-data suffix bytes reserved for signer seal

		diffInTurn = big.NewInt(2)

		db     = rawdb.NewMemoryDatabase()
		key, _ = crypto.HexToECDSA("b71c71a67e1177ad4e901695e1b4b9ee17ae16c6668d313eac2f96dbcda3f291")
		addr   = crypto.PubkeyToAddress(key.PublicKey)
	)

	configIssueFork := &params.ChainConfig{IssueBlock: big.NewInt(9), DeveloperBlock: nil, Clique: &params.CliqueConfig{Period: 1, Epoch: 30000}}
	engine := clique.New(configIssueFork, db)

	gspec := &core.Genesis{Config: configIssueFork,
		ExtraData: make([]byte, extraVanity+common.AddressLength+extraSeal),
		Alloc: map[common.Address]core.GenesisAccount{
			addr: {Balance: big.NewInt(10000000000000000)},
		},
	}
	copy(gspec.ExtraData[extraVanity:], addr[:])
	genesis := gspec.MustCommit(db)
	chain, _ := core.NewBlockChain(db, nil, configIssueFork, engine, vm.Config{}, nil, nil)
	defer chain.Stop()

	statedb, _ := chain.State()
	balanceBefore := statedb.GetBalance(params.IssueFundToAccount)

	blocks, _ := core.GenerateChain(configIssueFork, genesis, engine, db, 9, func(i int, block *core.BlockGen) {
		block.SetDifficulty(diffInTurn)
	})

	for i, block := range blocks {
		header := block.Header()
		if i > 0 {
			header.ParentHash = blocks[i-1].Hash()
		}
		header.Extra = make([]byte, extraVanity+extraSeal)
		header.Difficulty = diffInTurn

		sig, _ := crypto.Sign(clique.SealHash(header).Bytes(), key)
		copy(header.Extra[len(header.Extra)-extraSeal:], sig)
		blocks[i] = block.WithSeal(header)
	}

	if _, err := chain.InsertChain(blocks[:]); err != nil {
		t.Fatalf("failed to insert final block: %v", err)
	}

	statedb, _ = chain.State()
	balanceAfter := statedb.GetBalance(params.IssueFundToAccount)
	assert.Equal(t, params.IssueAmount, new(big.Int).Sub(balanceAfter, balanceBefore).String())

}
