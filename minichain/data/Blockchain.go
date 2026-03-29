package data

import (
	"Go-Minichain/config"
	"Go-Minichain/utils"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"time"
)

/**
* 区块链的类抽象
 */
type BlockChain struct {
	chain    []Block
	accounts []*Account
	utxos    []*UTXO
}

func NewBlockChain() *BlockChain {
	rand.Seed(time.Now().UnixNano())
	chain := new(BlockChain)
	chain.chain = make([]Block, 0)
	chain.utxos = make([]*UTXO, 0)

	// 初始化账户
	chain.accounts = make([]*Account, config.MiniChainConfig.GetAccountCount())
	for i := 0; i < config.MiniChainConfig.GetAccountCount(); i++ {
		chain.accounts[i] = NewAccount()
	}

	// 创世交易
	genesisTx := chain.GenesisTransactions()
	// 创世区块
	header := NewBlockHeader("", utils.GetSha256Digest(genesisTx.ToString()), rand.Int63())
	body := NewBlockBody(utils.GetSha256Digest(genesisTx.ToString()), []Transaction{*genesisTx})
	genesisBlock := NewBlock(*header, *body)

	fmt.Println("Create the genesis Block! ")
	fmt.Println("And the hash of genesis Block is : " + utils.GetSha256Digest(genesisBlock.ToString()) +
		", you will see the hash value in next Block's preBlockHash field.")
	fmt.Println()
	chain.AddNewBlock(*genesisBlock)
	return chain
}

// 创世交易：为每个账户初始化UTXO
func (bc *BlockChain) GenesisTransactions() *Transaction {
	var outUtxos []*UTXO
	for _, account := range bc.accounts {
		sha256Hash := sha256.Sum256(account.GetPublicKey())
		pubKeyHash := utils.Ripemd160Digest(sha256Hash[:])
		utxo := NewUTXO(account.GetAddress(), config.MiniChainConfig.GetInitAccountAmount(), pubKeyHash, nil)
		outUtxos = append(outUtxos, utxo)
		bc.AddUTXO(utxo)
	}
	return NewTransaction(nil, outUtxos)
}

// 处理交易：标记输入UTXO为已使用，添加新输出
func (bc *BlockChain) ProcessTransaction(tx *Transaction) {
	// 移除已使用的输入
	for _, in := range tx.InUtxos {
		for i, utxo := range bc.utxos {
			if utxo == in {
				bc.utxos = append(bc.utxos[:i], bc.utxos[i+1:]...)
				break
			}
		}
	}
	// 添加新的输出
	for _, out := range tx.OutUtxos {
		bc.AddUTXO(out)
	}
}

// 添加UTXO
func (bc *BlockChain) AddUTXO(utxo *UTXO) {
	bc.utxos = append(bc.utxos, utxo)
}

// 获取账户的未花费UTXO
func (bc *BlockChain) GetTrueUtxos(account *Account) []*UTXO {
	var res []*UTXO
	address := account.GetAddress()
	for _, utxo := range bc.utxos {
		if utxo.GetAddress() == address {
			res = append(res, utxo)
		}
	}
	return res
}

// 统计所有账户总余额
func (bc *BlockChain) GetAllAmount() int64 {
	var total int64 = 0
	for _, account := range bc.accounts {
		utxos := bc.GetTrueUtxos(account)
		total += account.GetAmount(utxos)
	}
	return total
}

func (c *BlockChain) AddNewBlock(block Block) {
	// 处理区块内所有交易的UTXO
	for _, tx := range block.GetBlockBody().transactions {
		c.ProcessTransaction(&tx)
	}
	c.chain = append(c.chain, block)
}

func (c *BlockChain) GetNewestBlock() *Block {
	return &c.chain[len(c.chain)-1]
}

// Getter
func (bc *BlockChain) GetAccounts() []*Account {
	return bc.accounts
}

func (bc *BlockChain) GetUTXOs() []*UTXO {
	return bc.utxos
}
