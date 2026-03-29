package main

import (
	"Go-Minichain/consensus"
	"Go-Minichain/data"
	"Go-Minichain/utils"
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestUTXOtest(t *testing.T) {
	fmt.Println("Start UTXO transfer test...")
	blockchain := data.NewBlockChain()
	transactionPool := data.NewTransactionPool(2, blockchain)

	// 调用转账函数
	transaction := GetOneTransaction(blockchain)
	transactionPool.Put(*transaction)

	// 启动矿工，验证交易能正常打包
	miner := consensus.NewMinerNode(transactionPool, blockchain)
	miner.Run()
}

// 实现：accounts[1] 转账 1000BTC 给 accounts[2]
func GetOneTransaction(blockchain *data.BlockChain) *data.Transaction {
	// 1. 确定收发账户
	fromIdx := 1 // 发送方：accounts[1]
	toIdx := 2   // 接收方：accounts[2]
	from := blockchain.GetAccounts()[fromIdx]
	to := blockchain.GetAccounts()[toIdx]

	fmt.Println("From account: ", from.GetAddress())
	fmt.Println("To account: ", to.GetAddress())

	// 2. 获取发送方的所有UTXO
	utxos := blockchain.GetTrueUtxos(from)
	transferAmount := int64(1000) // 转账1000BTC

	// 3. 构造输入：选足够的UTXO
	var inUtxos []*data.UTXO
	var sum int64 = 0
	for _, utxo := range utxos {
		inUtxos = append(inUtxos, utxo)
		sum += utxo.GetAmount()
		if sum >= transferAmount {
			break
		}
	}

	// 4. 构造输出
	var outUtxos []*data.UTXO
	// 给接收方的1000
	sha256To := sha256.Sum256(to.GetPublicKey())
	pubHashTo := utils.Ripemd160Digest(sha256To[:])
	outUtxos = append(outUtxos, data.NewUTXO(to.GetAddress(), transferAmount, pubHashTo, nil))
	// 找零：剩下的钱还给自己
	if sum > transferAmount {
		sha256From := sha256.Sum256(from.GetPublicKey())
		pubHashFrom := utils.Ripemd160Digest(sha256From[:])
		outUtxos = append(outUtxos, data.NewUTXO(from.GetAddress(), sum-transferAmount, pubHashFrom, nil))
	}

	// 5. 构造交易，签名
	tx := data.NewTransaction(inUtxos, outUtxos)
	sign := utils.Signature([]byte(tx.ToString()), from.GetPrivateKey())
	for _, in := range inUtxos {
		// 用公开的SetSignature方法，不能直接改私有字段
		in.SetSignature(sign)
	}

	fmt.Println("Transaction generated, transfer 1000 from accounts[1] to accounts[2]")
	return tx
}
