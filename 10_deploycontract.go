package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	// "os"

	"ethclient-demo/token"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func DeployContract() {
	rpcURL := "https://hoodi.infura.io/v3/e1ce389c68804f408c3addf3e8428d36"
	privateHex:="eaf1fe84a43da704331bb78fbd0b0fe9782b2ad4414ae431bae9e6134e8e266a"

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatal(err)
	}
	privateKey, err := crypto.HexToECDSA(privateHex)
	if err != nil {
		log.Fatal(err)
	}
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	from := crypto.PubkeyToAddress(privateKey.PublicKey)
	initialOwner := from
	withdrawAddress := from
	nonce, err := client.PendingNonceAt(context.Background(), from)
	if err != nil {
		log.Fatal(err)
	}
	tip, err := client.SuggestGasTipCap(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	hdr, err := client.HeaderByNumber(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}
	feeCap := new(big.Int).Add(new(big.Int).Mul(hdr.BaseFee, big.NewInt(2)), tip)

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.GasTipCap = tip
	auth.GasFeeCap = feeCap
	auth.GasLimit = 1200000

	bal, err := client.BalanceAt(context.Background(), from, nil)
	if err != nil {
		log.Fatal(err)
	}
	estFee := new(big.Int).Mul(new(big.Int).SetUint64(auth.GasLimit), auth.GasFeeCap)
	if bal.Cmp(estFee) < 0 {
		fmt.Printf("insufficient funds: balance=%s, estFee=%s\n", bal.String(), estFee.String())
		return
	}

	addr, tx, _, err := token.DeployMyToken(auth, client, initialOwner, withdrawAddress)
	if err != nil {
		log.Fatal(err)
	}
	//交易哈希  0xed036923678130b9b8aa904ce570ee14ef9f419a0da0b6bad7c26c62b65ad5f6
	log.Printf("tx=%s", tx.Hash().Hex())
	log.Printf("addr=%s", addr.Hex())  
	// 合约地址 0x803cc4356b535e17f941C32835B53D32Ce04094C
}
