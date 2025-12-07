package main

import (
	"context"
	"fmt"
	"log"
	"math/big"

	// "os"

	"ethclient-demo/token"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func CarryContract() {
	rpcURL := "https://hoodi.infura.io/v3/e1ce389c68804f408c3addf3e8428d36"
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatal(err)
	}

	myToken, err := token.NewMyToken(common.HexToAddress(contractAddr), client)
	if err != nil {
		log.Fatal(err)
	}

	privateHex := "eaf1fe84a43da704331bb78fbd0b0fe9782b2ad4414ae431bae9e6134e8e266a"
	if privateHex == "" {
		log.Fatal("PRIVATE_KEY_HEX not set")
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

	tip, err := client.SuggestGasTipCap(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	hdr, err := client.HeaderByNumber(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}
	feeCap := new(big.Int).Add(new(big.Int).Mul(hdr.BaseFee, big.NewInt(2)), tip)
	nonce, err := client.PendingNonceAt(context.Background(), from)
	if err != nil {
		log.Fatal(err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}
	auth.From = from
	auth.Nonce = big.NewInt(int64(nonce))
	auth.GasTipCap = tip
	auth.GasFeeCap = feeCap
	auth.GasLimit = 200000

	toHex := "0xf2cE8Cbd95D680b79CF450CC20b9c669621150de"

	to := common.HexToAddress(toHex)
	amountWei := new(big.Int)
	amountStr := "1"
	decimals, err := myToken.Decimals(&bind.CallOpts{Context: context.Background()})
	if err != nil {
		log.Fatal(err)
	}
	base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	if amountStr == "" {
		// 默认 0.1 枚
		tokensRat := new(big.Rat)
		tokensRat.SetString("0.1")
		tokensRat.Mul(tokensRat, new(big.Rat).SetInt(base))
		amountWei.Set(new(big.Int).Div(tokensRat.Num(), tokensRat.Denom()))
	} else {
		tokensRat := new(big.Rat)
		if _, ok := tokensRat.SetString(amountStr); !ok {
			log.Fatal("invalid TOKEN_AMOUNT")
		}
		tokensRat.Mul(tokensRat, new(big.Rat).SetInt(base))
		amountWei.Set(new(big.Int).Div(tokensRat.Num(), tokensRat.Denom()))
	}

	tx, err := myToken.Transfer(auth, to, amountWei)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("transfer tx:", tx.Hash().Hex())

	receipt, err := bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		log.Fatal(err)
	}
	if receipt.Status != 1 {
		log.Fatal("transaction failed")
	}
	fmt.Println("mined in block:", receipt.BlockNumber)

	balFrom, err := myToken.BalanceOf(&bind.CallOpts{Context: context.Background()}, from)
	if err != nil {
		log.Fatal(err)
	}
	balTo, err := myToken.BalanceOf(&bind.CallOpts{Context: context.Background()}, to)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("from balance:", balFrom.String())
	fmt.Println("to balance:", balTo.String())
}
