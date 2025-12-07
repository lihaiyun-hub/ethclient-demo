// 该示例演示如何查询账户的 ETH 余额，包括：
// - 最新区块的余额（BalanceAt 最新高度）
// - 指定历史区块高度的余额（BalanceAt 指定高度）
// - pending 状态余额（包含 mempool 未确认交易的影响）
package main

import (
	"context"  // RPC 调用上下文
	"fmt"      // 打印输出
	"log"      // 错误输出
	"math"     // 10^18 计算辅助
	"math/big" // 大整数与大浮点运算

	"github.com/ethereum/go-ethereum/common"    // 地址类型
	"github.com/ethereum/go-ethereum/ethclient" // 以太坊 RPC 客户端
)

func CheckEthBalance() {
	// 构造 RPC URL：示例使用 Infura Sepolia，亦可改为环境变量驱动。
	rpcURL := "https://hoodi.infura.io/v3/e1ce389c68804f408c3addf3e8428d36"


	// 建立客户端连接。
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatal(err)
	}

	// 指定要查询的账户地址。
	account := common.HexToAddress("0xf2cE8Cbd95D680b79CF450CC20b9c669621150de")

	// 查询最新区块的余额（nil 表示 latest）。返回单位为 Wei。
	balance, err := client.BalanceAt(context.Background(), account, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(balance) // 最新余额（Wei）

	// 查询指定区块高度的余额（历史余额快照）。
	blockNumber := big.NewInt(5532993)
	balanceAt, err := client.BalanceAt(context.Background(), account, blockNumber)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(balanceAt) // 历史余额（Wei）

	// 将 Wei 转换为 ETH（浮点表示，仅用于显示）。
	fbalance := new(big.Float)
	fbalance.SetString(balanceAt.String())
	ethValue := new(big.Float).Quo(fbalance, big.NewFloat(math.Pow10(18)))
	fmt.Println(ethValue) // 历史余额（ETH）

	// 查询 pending 状态下的余额（考虑未确认交易的影响）。
	pendingBalance, err := client.PendingBalanceAt(context.Background(), account)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(pendingBalance) // pending 余额（Wei）
}
