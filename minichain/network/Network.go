package network

import (
	"Go-Minichain/config"
	"Go-Minichain/consensus"
	"Go-Minichain/data"
	"fmt"
)

type NetWork struct {
	blockchain *data.BlockChain
	miner      *consensus.MinerNode
	txPool     *data.TransactionPool
}

func NewNetWork() *NetWork {
	blockchain := data.NewBlockChain()
	txPool := data.NewTransactionPool(config.MiniChainConfig.GetMaxTransactionCount(), blockchain)
	miner := consensus.NewMinerNode(txPool, blockchain)
	return &NetWork{
		blockchain: blockchain,
		miner:      miner,
		txPool:     txPool,
	}
}

func (n *NetWork) Start() {
	fmt.Println("Starting transaction pool...")
	n.txPool.Start()
	fmt.Println("Starting miner...")
	n.miner.Run()
}
