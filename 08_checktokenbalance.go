package main

import (
	"fmt"
	"log"
	"math"
	"math/big"
	"os"

	"ethclient-demo/token"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func CheckTokenBalance() {
	rpcURL := os.Getenv("ETH_RPC_URL")
	if rpcURL == "" {
		rpcURL = "https://hoodi.infura.io/v3/e1ce389c68804f408c3addf3e8428d36"
	}
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatal(err)
	}

	tokenHex := os.Getenv("TOKEN_ADDRESS")
	if tokenHex == "" {
		tokenHex = "0x803cc4356b535e17f941C32835B53D32Ce04094C"
	}
	addrHex := os.Getenv("ADDRESS")
	if addrHex == "" {
		addrHex = "0xf2cE8Cbd95D680b79CF450CC20b9c669621150de"
	}
	tokenAddress := common.HexToAddress(tokenHex)
	address := common.HexToAddress(addrHex)
	mtc, err := token.NewMyTokenCaller(tokenAddress, client)
	if err != nil {
		log.Fatal(err)
	}

	var (
		bal      *big.Int
		name     string
		symbol   string
		decimals uint8
	)

	bal, err = mtc.BalanceOf(&bind.CallOpts{}, address)
	if err != nil {
		log.Fatal(err)
	}
	name, err = mtc.Name(&bind.CallOpts{})
	if err != nil {
		log.Fatal(err)
	}
	symbol, err = mtc.Symbol(&bind.CallOpts{})
	if err != nil {
		log.Fatal(err)
	}
	decimals, err = mtc.Decimals(&bind.CallOpts{})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("查询网络: %s\n", rpcURL)
	fmt.Printf("代币地址: %s\n", tokenAddress.Hex())
	fmt.Printf("账户地址: %s\n", address.Hex())
	fmt.Printf("name: %s\n", name)
	fmt.Printf("symbol: %s\n", symbol)
	fmt.Printf("decimals: %v\n", decimals)
	fmt.Printf("wei: %s\n", bal)

	fbal := new(big.Float)
	fbal.SetString(bal.String())
	value := new(big.Float).Quo(fbal, big.NewFloat(math.Pow10(int(decimals))))
	fmt.Printf("balance: %f", value)
}
