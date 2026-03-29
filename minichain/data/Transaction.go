package data

import (
	"strings"
)

type Transaction struct {
	InUtxos  []*UTXO
	OutUtxos []*UTXO
}

// 新的Transaction构造
func NewTransaction(inUtxos, outUtxos []*UTXO) *Transaction {
	return &Transaction{
		InUtxos:  inUtxos,
		OutUtxos: outUtxos,
	}
}

// ToString方法
func (t *Transaction) ToString() string {
	var inStrs []string
	for _, in := range t.InUtxos {
		inStrs = append(inStrs, in.ToString())
	}
	var outStrs []string
	for _, out := range t.OutUtxos {
		outStrs = append(outStrs, out.ToString())
	}
	return "Transaction{" +
		"InUtxos: [" + strings.Join(inStrs, ", ") + "], " +
		"OutUtxos: [" + strings.Join(outStrs, ", ") + "]" +
		"}"
}

// Getter方法
func (t *Transaction) GetInUtxos() []*UTXO {
	return t.InUtxos
}

func (t *Transaction) GetOutUtxos() []*UTXO {
	return t.OutUtxos
}
