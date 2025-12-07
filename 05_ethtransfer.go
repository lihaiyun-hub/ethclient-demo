// 该示例演示如何构造并签名一笔原生 ETH 转账交易，
// 包含：获取 nonce、估算 gasPrice、构造裸交易、EIP-155 链ID签名、广播交易。
// 注意：示例中使用的私钥与网络为演示用途，切勿在生产环境使用硬编码私钥。
package main

import (
	"context"      // RPC 调用上下文
	"crypto/ecdsa" // ECDSA 密钥类型
	"fmt"          // 打印输出
	"log"          // 错误输出
	"math/big"     // 金额（Wei）与链ID等大整数
	"os"           // 环境变量读取

	"github.com/ethereum/go-ethereum/common"     // 地址与哈希类型
	"github.com/ethereum/go-ethereum/core/types" // 交易类型与签名器
	"github.com/ethereum/go-ethereum/crypto"     // 密钥与地址工具
	"github.com/ethereum/go-ethereum/ethclient"  // 以太坊 RPC 客户端
)

func EthTransfer() {
	// 连接到测试网络节点
	rpcURL := "https://sepolia.infura.io/v3/e1ce389c68804f408c3addf3e8428d36"
	if rpcURL == "" {
		proj := os.Getenv("INFURA_PROJECT_ID")
		if proj == "" {
			log.Fatal("missing ETH_RPC_URL or INFURA_PROJECT_ID")
		}
		rpcURL = fmt.Sprintf("https://sepolia.infura.io/v3/%s", proj)
	}
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatal(err)
	}

	// 使用十六进制字符串加载 ECDSA 私钥（secp256k1）。
	// 注意：不要在生产环境硬编码私钥，建议从安全存储或钱包加载。
	privateKey, err := crypto.HexToECDSA("eaf1fe84a43da704331bb78fbd0b0fe9782b2ad4414ae431bae9e6134e8e266a")
	if err != nil {
		log.Fatal(err)
	}

	// 从私钥推导发送者地址。
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	// 获取 pending 状态下的账户 nonce（下一笔交易的序号）。
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	// 设定转账金额与 gas 参数：21000 为标准 ETH 转账的 gas 上限。
	// 根据当前余额与手续费动态计算可发送金额，避免 "insufficient funds"。
	gasLimit := uint64(21000)
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	balance, err := client.BalanceAt(context.Background(), fromAddress, nil)
	if err != nil {
		log.Fatal(err)
	}
	fee := new(big.Int).Mul(new(big.Int).SetUint64(gasLimit), gasPrice)
	desired := big.NewInt(50_000_000_000_000_000) // 期望发送 0.05 ETH（Wei）
	maxSendable := new(big.Int).Sub(balance, fee)
	value := new(big.Int)
	if desired.Cmp(maxSendable) == 1 {
		// 若期望金额超过可发送上限，则降为最大可发送额（不为负）。
		if maxSendable.Sign() <= 0 {
			log.Fatal("insufficient funds: balance too low for gas fee")
		}
		value.Set(maxSendable)
	} else {
		value.Set(desired)
	}
	// 可选：预留极小余量，避免 gasPrice 波动导致失败
	// value.Sub(value, big.NewInt(1_000))

	// 目标地址与数据负载（普通转账无数据）。
	toAddress := common.HexToAddress("0xf2cE8Cbd95D680b79CF450CC20b9c669621150de")
	var data []byte

	// 构造 Legacy 交易（gasPrice 模式）。对于 EIP-1559，可使用 NewTx + DynamicFeeTxData。
	tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, data)

	// 获取链 ID（NetworkID）并使用 EIP-155 签名器进行链保护签名。
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		log.Fatal(err)
	}

	// 广播交易到网络。
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		log.Fatal(err)
	}

	// 打印交易哈希以便查询跟踪。
	fmt.Printf("tx sent: %s", signedTx.Hash().Hex())
}
