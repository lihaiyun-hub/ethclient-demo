// 该示例演示如何使用 ethclient 读取指定区块中的交易，
// 包括遍历交易、解析发送者地址、获取收据，以及通过区块哈希按索引读取交易。
// 运行前请确保 RPC URL 可用（这里示例使用 Infura Sepolia）。
package main

import (
	"context"  // 控制 RPC 调用生命周期
	"fmt"      // 标准输出打印
	"log"      // 错误日志输出
	"math/big" // 区块号使用大整数表示

	"github.com/ethereum/go-ethereum/common"     // 常用类型：地址、哈希
	"github.com/ethereum/go-ethereum/core/types" // 交易、区块类型以及签名工具
	"github.com/ethereum/go-ethereum/ethclient"  // 以太坊 RPC 客户端
)

func CheckTransactions() {
	// 构建 RPC URL：示例使用 Infura Sepolia；生产环境建议从环境变量读取。
	rpcURL := "https://sepolia.infura.io/v3/e1ce389c68804f408c3addf3e8428d36"


	// 创建 RPC 客户端连接。
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatal(err)
	}

	// 获取链 ID（EIP-155），用于后续解析交易发送者时选择正确签名规则。
	chainID, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// 读取指定高度的完整区块（包含交易列表）。
	blockNumber := big.NewInt(5671744)
	block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		log.Fatal(err)
	}

	// 遍历区块中的交易并打印关键字段：哈希、金额、gas、gasPrice、nonce、data、收款地址。
	for _, tx := range block.Transactions() {
		fmt.Println(tx.Hash().Hex())        // 交易哈希
		fmt.Println(tx.Value().String())    // 转账金额（Wei，字符串形式）
		fmt.Println(tx.Gas())               // gas 上限
		fmt.Println(tx.GasPrice().Uint64()) // gas 单价（Legacy 交易）；1559 交易应使用 Tip + BaseFee
		fmt.Println(tx.Nonce())             // 发送者账户的交易序号
		fmt.Println(tx.Data())              // 合约调用数据（普通转账为空）
		// 收款地址：若为合约创建交易，To() 为 nil；此处直接打印 Hex 需确保非 nil。
		if tx.To() != nil {
			fmt.Println(tx.To().Hex())
		} else {
			fmt.Println("contract creation (to=nil)")
		}

		// 解析交易发送者地址：使用 EIP-155 签名规则和链 ID，从签名恢复出 from 地址。
		if sender, err := types.Sender(types.NewEIP155Signer(chainID), tx); err == nil {
			fmt.Println("sender", sender.Hex())
		} else {
			log.Fatal(err)
		}

		// 查询交易收据，包含执行状态与事件日志。
		receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(receipt.Status) // 执行状态：1=成功，0=失败
		fmt.Println(receipt.Logs)   // 事件日志数组（若无事件则为空）
		break                       // 仅演示第一笔交易；实际可移除以遍历全部
	}

	// 通过区块哈希查询该区块的交易数量（无需传输完整交易列表）。
	blockHash := common.HexToHash("0xae713dea1419ac72b928ebe6ba9915cd4fc1ef125a606f90f5e783c47cb1a4b5")
	count, err := client.TransactionCount(context.Background(), blockHash)
	if err != nil {
		log.Fatal(err)
	}

	// 逐索引读取区块中的交易（适合随机访问或分页）。
	for idx := uint(0); idx < count; idx++ {
		tx, err := client.TransactionInBlock(context.Background(), blockHash, idx)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(tx.Hash().Hex()) // 打印每笔交易哈希
		break                        // 仅演示第一笔；实际可移除遍历全部
	}

	// 通过交易哈希直接获取交易详情，并判断是否仍在待处理（pending）池。
	txHash := common.HexToHash("0x20294a03e8766e9aeab58327fc4112756017c6c28f6f99c7722f4a29075601c5")
	tx, isPending, err := client.TransactionByHash(context.Background(), txHash)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(isPending)       // 是否处于 pending（未上链）状态
	fmt.Println(tx.Hash().Hex()) // 再次打印交易哈希确认
}
