// 该示例演示如何通过手动 ABI 编码调用 ERC‑20 合约的 transfer 方法，
// 在 Sepolia 网络完成代币转账。包含：方法选择器计算、参数编码、gas 估算、
// 构造交易与 EIP‑155 签名、广播交易等流程。请将私钥与地址替换为你自己的。
package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"

	"os"

	"ethclient-demo/token"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func TokenTransfer() {
	rpcURL := "https://hoodi.infura.io/v3/e1ce389c68804f408c3addf3e8428d36"
	fmt.Printf("连接 RPC: %s\n", rpcURL)
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatal(err)
	}

	privateHex :=  "eaf1fe84a43da704331bb78fbd0b0fe9782b2ad4414ae431bae9e6134e8e266a"
	fmt.Printf("加载私钥并初始化发送地址\n")
	privateKey, err := crypto.HexToECDSA(privateHex)
	if err != nil {
		log.Fatal(err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	fmt.Printf("发送地址: %s\n", fromAddress.Hex())
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("当前 pending nonce=%d\n", nonce)

	fmt.Printf("查询 EIP-1559 费用参数\n")
	tip, err := client.SuggestGasTipCap(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	hdr, err := client.HeaderByNumber(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}
	feeCap := new(big.Int).Add(new(big.Int).Mul(hdr.BaseFee, big.NewInt(2)), tip)
	fmt.Printf("BaseFee=%s TipCap=%s FeeCap=%s\n", hdr.BaseFee.String(), tip.String(), feeCap.String())

	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}
	// 使用自动 nonce：不手动设置 auth.Nonce，让绑定按最新 pending 计算
	auth.GasTipCap = tip
	auth.GasFeeCap = feeCap

	toHex := "0xf2cE8Cbd95D680b79CF450CC20b9c669621150de"
	
	toAddress := common.HexToAddress(toHex)
	tokenHex := os.Getenv("TOKEN_ADDRESS")
	if tokenHex == "" {
		tokenHex = "0x803cc4356b535e17f941C32835B53D32Ce04094C"
	}
	tokenAddress := common.HexToAddress(tokenHex)
	fmt.Printf("目标合约地址: %s\n", tokenAddress.Hex())
	code, err := client.CodeAt(context.Background(), tokenAddress, nil)
	if err != nil {
		log.Fatal(err)
	}
	if len(code) == 0 {
		log.Fatal("no contract code at given address")
	}

	mtc, err := token.NewMyTokenCaller(tokenAddress, client)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("读取代币精度 decimals\n")
	decimals, err := mtc.Decimals(&bind.CallOpts{Context: context.Background()})
	if err != nil {
		log.Fatal(err)
	}
	tokensStr := os.Getenv("TOKENS")
	var tokens *big.Int
	if tokensStr != "" {
		tokens = new(big.Int)
		if _, ok := tokens.SetString(tokensStr, 10); !ok {
			log.Fatal("invalid TOKENS")
		}
	} else {
		tokens = big.NewInt(1)
	}
	base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	amount := new(big.Int).Mul(tokens, base)
	fmt.Printf("计划转账: %s 枚（最小单位=%s）\n", tokens.String(), amount.String())
	bal, err := mtc.BalanceOf(&bind.CallOpts{Context: context.Background()}, fromAddress)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("当前余额: 地址=%s 余额=%s（最小单位）\n", fromAddress.Hex(), bal.String())
	if bal.Cmp(amount) < 0 {
		need := new(big.Int).Sub(amount, bal)
		fmt.Printf("余额不足，需补充=%s（最小单位），准备执行铸造\n", need.String())

		mtt, err := token.NewMyTokenTransactor(tokenAddress, client)
		if err != nil {
			log.Fatal(err)
		}

		mintWeiStr := os.Getenv("MINT_WEI")
		var mintWei *big.Int
		if mintWeiStr != "" {
			mintWei = new(big.Int)
			if _, ok := mintWei.SetString(mintWeiStr, 10); !ok {
				log.Fatal("invalid MINT_WEI")
			}
		} else {
			mintWei = big.NewInt(1_000_000_000_000_000) // 0.001 ETH
		}

		auth.Value = mintWei
		fmt.Printf("铸造：支付ETH=%s Wei\n", mintWei.String())
		txMint, err := mtt.Mint(auth)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("铸造交易哈希: %s\n", txMint.Hash().Hex())
		_, err = bind.WaitMined(context.Background(), client, txMint)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("铸造已上链确认\n")
		auth.Value = nil

		bal, err = mtc.BalanceOf(&bind.CallOpts{Context: context.Background()}, fromAddress)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("铸造后余额: 地址=%s 余额=%s（最小单位）\n", fromAddress.Hex(), bal.String())
		if bal.Cmp(amount) < 0 {
			amount.Set(bal)
		}
		if amount.Sign() <= 0 {
			log.Fatal("insufficient token balance after mint")
		}
	}

	mtt, err := token.NewMyTokenTransactor(tokenAddress, client)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("开始转账：收款人=%s 金额=%s（最小单位）\n", toAddress.Hex(), amount.String())
	tx, err := mtt.Transfer(auth, toAddress, amount)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("转账交易已发送，哈希=%s\n", tx.Hash().Hex())
	receipt, err := bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("交易已打包，区块号=%d 状态=%d\n", receipt.BlockNumber.Uint64(), receipt.Status)

	toBal, err := mtc.BalanceOf(&bind.CallOpts{Context: context.Background()}, toAddress)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("收款人余额更新：地址=%s 余额=%s（最小单位）\n", toAddress.Hex(), toBal.String())
}
