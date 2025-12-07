package main

import (
	"context"
	"fmt"
	"log"

	"ethclient-demo/token"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	contractAddr = "0x803cc4356b535e17f941C32835B53D32Ce04094C"
)

func LoadStoreContract() {
	client, err := ethclient.Dial("https://hoodi.infura.io/v3/e1ce389c68804f408c3addf3e8428d36")
	if err != nil {
		log.Fatal(err)
	}
	myToken, err := token.NewMyToken(common.HexToAddress(contractAddr), client)
	if err != nil {
		log.Fatal(err)
	}

	holderHex := "0xf2cE8Cbd95D680b79CF450CC20b9c669621150de"
	var holder common.Address
	if holderHex != "" {
		holder = common.HexToAddress(holderHex)
	} else {
		holder = common.HexToAddress(contractAddr)
	}
	bal, err := myToken.BalanceOf(&bind.CallOpts{Context: context.Background()}, holder)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("holder=%s balance=%s\n", holder.Hex(), bal.String())
}
