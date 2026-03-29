package consensus

import (
	"Go-Minichain/config"
	"Go-Minichain/data"
	"Go-Minichain/utils"
	"fmt"
	"strings"
	"time"
)

/**
 * 矿工线程
 *
 * 该线程的主要工作就是不断的进行交易打包、Merkle树根哈希值计算、构造区块，
 * 然后尝试使用不同的随机字段（nonce）进行区块的哈希值计算以生成新的区块添加到区块中
 *
 * 这里需要你实现的功能函数为：getBlockBody、mine和getBlock，具体的需求见上述方法前的注释，
 * 除此之外，该类中的其他方法、变量，以及其他类中的方法和变量，均无需修改，否则可能影响系统的正确运行
 *
 * 如有疑问，及时交流
 *
 */

type MinerNode struct {
	transactionPool *data.TransactionPool
	blockchain      *data.BlockChain
}

func NewMinerNode(pool *data.TransactionPool, chain *data.BlockChain) *MinerNode {
	return &MinerNode{transactionPool: pool, blockchain: chain}
}
func (m *MinerNode) Run() {
	fmt.Println("Miner started!")
	for {
		if m.transactionPool.IsFull() {
			fmt.Println("Pool is full, start mining!")
			transactions := m.transactionPool.GetAll()
			blockBody := m.GetBlockBody(transactions)
			m.Mine(blockBody)
		} else {
			time.Sleep(100 * time.Millisecond)
		}
	}
}
func (m *MinerNode) GetBlockBody(transactions []data.Transaction) data.BlockBody {
	if transactions == nil || len(transactions) > config.MiniChainConfig.GetMaxTransactionCount() {
		panic("transactions can not be nil or be more than config.MaxTransactionCount")
	}
	// todo 这里计算merkle Root 并填入BlockBody

	var leaves []string
	for _, tx := range transactions {
		leaves = append(leaves, utils.GetSha256Digest(tx.ToString()))
	}

	for len(leaves) > 1 {
		var newLeaves []string
		for i := 0; i < len(leaves); i += 2 {
			left := leaves[i]
			right := left
			if i+1 < len(leaves) {
				right = leaves[i+1]
			}
			combined := left + right
			parentHash := utils.GetSha256Digest(combined)
			newLeaves = append(newLeaves, parentHash)
		}
		leaves = newLeaves
	}

	merkleRoot := ""
	if len(leaves) > 0 {
		merkleRoot = leaves[0]
	}

	return *data.NewBlockBody(merkleRoot, transactions)
}

/**
 * 该方法供mine方法调用，其功能为根据传入的区块体参数，构造一个区块对象返回，
 * 也就是说，你需要构造一个区块头对象，然后用一个区块对象组合区块头和区块体
 *
 * 建议查看BlockHeader类中的字段和注释，有助于你实现该方法
 *
 * @param blockBody 区块体
 *
 * @return 相应的区块对象
 */

func (m *MinerNode) Mine(blockBody data.BlockBody) {
	preBlock := m.blockchain.GetNewestBlock()
	preBlockHash := utils.GetSha256Digest(preBlock.ToString())

	// merkle root
	var leaves []string
	transactions := blockBody.GetTransctions()
	for _, tx := range transactions {
		leaves = append(leaves, utils.GetSha256Digest(tx.ToString()))
	}
	for len(leaves) > 1 {
		var newLeaves []string
		for i := 0; i < len(leaves); i += 2 {
			left := leaves[i]
			right := left
			if i+1 < len(leaves) {
				right = leaves[i+1]
			}
			combined := left + right
			parentHash := utils.GetSha256Digest(combined)
			newLeaves = append(newLeaves, parentHash)
		}
		leaves = newLeaves
	}
	merkleRoot := ""
	if len(leaves) > 0 {
		merkleRoot = leaves[0]
	}

	// 挖矿循环，nonce从0开始加
	nonce := 0
	for {
		// 每次循环用新的nonce重新构造block，不用改原来的block
		blockHeader := data.NewBlockHeader(preBlockHash, merkleRoot, int64(nonce))
		block := data.NewBlock(*blockHeader, blockBody)

		blockHash := utils.GetSha256Digest(block.ToString())
		if strings.HasPrefix(blockHash, utils.HashPrefixTarget()) {
			// 找到符合难度的区块
			header := block.GetBlockHeader()
			fmt.Println("Mined a new Block! Previous Block Hash is: " + header.GetPreBlockHash())
			fmt.Println(block.ToString())
			fmt.Println("Total balance of all accounts: ", m.blockchain.GetAllAmount())
			fmt.Println()
			m.blockchain.AddNewBlock(*block)
			break
		} else {
			nonce += 1
		}
	}
}
func (m *MinerNode) GetBlock(blockBody data.BlockBody) *data.Block {
	preBlock := m.blockchain.GetNewestBlock()
	if preBlock == nil {
		return nil
	} else {
		preBlockHash := utils.GetSha256Digest(preBlock.ToString())
		nonce := 0

		var leaves []string
		transactions := blockBody.GetTransctions()
		for _, tx := range transactions {
			leaves = append(leaves, utils.GetSha256Digest(tx.ToString()))
		}

		for len(leaves) > 1 {
			var newLeaves []string
			for i := 0; i < len(leaves); i += 2 {
				left := leaves[i]
				right := left
				if i+1 < len(leaves) {
					right = leaves[i+1]
				}
				combined := left + right
				parentHash := utils.GetSha256Digest(combined)
				newLeaves = append(newLeaves, parentHash)
			}
			leaves = newLeaves
		}
		merkleRoot := ""
		if len(leaves) > 0 {
			merkleRoot = leaves[0]
		}

		blockHeader := data.NewBlockHeader(preBlockHash, merkleRoot, int64(nonce))
		return data.NewBlock(*blockHeader, blockBody)
	}
}
