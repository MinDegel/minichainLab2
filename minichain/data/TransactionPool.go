package data

import (
	//"Go-Minichain/config"
	"Go-Minichain/utils"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"time"
)

/**
* 交易池
 */
type TransactionPool struct {
	transactions []Transaction
	capacity     int
	blockchain   *BlockChain
}

func NewTransactionPool(c int, blockchain *BlockChain) *TransactionPool {
	p := new(TransactionPool)
	p.capacity = c
	p.transactions = make([]Transaction, 0)
	p.blockchain = blockchain
	//fmt.Println("New transaction pool, capacity: ", c)
	return p
}

func (p *TransactionPool) Put(transaction Transaction) {
	p.transactions = append(p.transactions, transaction)
	//fmt.Println("Put new transaction! Pool size now: ", len(p.transactions))
}

func (p *TransactionPool) GetAll() []Transaction {
	transactions := p.transactions
	//fmt.Println("Get all transactions, clear pool")
	p.clear()
	return transactions
}

func (p *TransactionPool) clear() {
	p.transactions = make([]Transaction, 0)
}

func (p *TransactionPool) IsFull() bool {
	full := len(p.transactions) >= p.capacity
	//fmt.Println("Check pool is full? ", full, " current size: ", len(p.transactions))
	return full
}

func (p *TransactionPool) IsEmpty() bool {
	return len(p.transactions) == 0
}

func (p *TransactionPool) GetCapacity() int {
	return p.capacity
}

// 生成真实UTXO交易
func (p *TransactionPool) GetNewTransaction() *Transaction {
	//fmt.Println("Generating new transaction...")
	// 随机选收发账户
	fromIdx := rand.Intn(len(p.blockchain.GetAccounts()))
	toIdx := rand.Intn(len(p.blockchain.GetAccounts()))
	//fmt.Println("From idx: ", fromIdx, " To idx: ", toIdx)
	for fromIdx == toIdx {
		toIdx = rand.Intn(len(p.blockchain.GetAccounts()))
	}
	from := p.blockchain.GetAccounts()[fromIdx]
	to := p.blockchain.GetAccounts()[toIdx]
	//fmt.Println("From address: ", from.GetAddress(), " To address: ", to.GetAddress())

	// 获取发送方的UTXO
	utxos := p.blockchain.GetTrueUtxos(from)
	//fmt.Println("From's UTXO count: ", len(utxos))
	amount := int64(rand.Intn(int(from.GetAmount(utxos)) / 2))
	//fmt.Println("Transfer amount: ", amount)

	// 构造输入
	var inUtxos []*UTXO
	var sum int64 = 0
	for _, utxo := range utxos {
		inUtxos = append(inUtxos, utxo)
		sum += utxo.GetAmount()
		if sum >= amount {
			break
		}
	}
	//fmt.Println("Input sum: ", sum)

	// 构造输出
	var outUtxos []*UTXO
	// 给接收方
	sha256To := sha256.Sum256(to.GetPublicKey())
	pubHashTo := utils.Ripemd160Digest(sha256To[:])
	outUtxos = append(outUtxos, NewUTXO(to.GetAddress(), amount, pubHashTo, nil))
	// 找零
	if sum > amount {
		sha256From := sha256.Sum256(from.GetPublicKey())
		pubHashFrom := utils.Ripemd160Digest(sha256From[:])
		outUtxos = append(outUtxos, NewUTXO(from.GetAddress(), sum-amount, pubHashFrom, nil))
	}

	// 构造交易
	tx := NewTransaction(inUtxos, outUtxos)
	// 签名
	sign := utils.Signature([]byte(tx.ToString()), from.GetPrivateKey())
	for _, in := range inUtxos {
		in.signature = sign
	}
	//fmt.Println("Transaction generated!")
	return tx
}

func (p *TransactionPool) Start() {
	//fmt.Println("Starting transaction pool goroutine...")
	go func() {
		fmt.Println("Transaction pool goroutine started!")
		for {
			if !p.IsFull() {
				//fmt.Println("Pool not full, generate new tx")
				tx := p.GetNewTransaction()
				p.Put(*tx)
			}
			time.Sleep(100 * time.Millisecond)
		}
	}()
}
