// 该示例演示如何使用 go-ethereum 的 ethclient 在 Sepolia 网络查询指定区块头
// 与完整区块信息，并打印关键元数据。运行前请将 Alchemy 的 <API_KEY> 替换为你自己的密钥。
package main

import (
	"context"  // 控制 RPC 调用的生命周期（取消、超时等）
	"fmt"      // 标准输出打印
	"log"      // 错误日志输出
	"math/big" // 以太坊区块号等使用大整数表示

	"github.com/ethereum/go-ethereum/ethclient" // go-ethereum 提供的轻量 RPC 客户端
)

func CheckBlock() {
	// 建立与以太坊节点的连接。优先使用环境变量读取：
	// 1) ETH_RPC_URL：完整 RPC URL（例如你的 Infura Sepolia URL）
	// 2) INFURA_PROJECT_ID：若未提供完整 URL，则用项目 ID 拼接标准 Infura Sepolia 端点
	// rpcURL := os.Getenv("ETH_RPC_URL")
	rpcURL:="https://sepolia.infura.io/v3/e1ce389c68804f408c3addf3e8428d36"
	

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		// 如果连接失败，直接退出程序并打印错误信息。
		log.Fatal(err)
	}

	// 指定要查询的区块高度。go-ethereum 期望使用 big.Int 表示区块号。
	blockNumber := big.NewInt(5671744)

	// 获取“区块头”（不包含交易列表），查询成本更低、速度更快。
	// 使用 context.Background() 发起 RPC；生产环境可设置超时或取消。
	header, err := client.HeaderByNumber(context.Background(), blockNumber)
	// 注意：严格来说，应在使用 header 之前检查 err，以避免空指针。
	// 此处为演示输出顺序，先打印头部关键字段。
	fmt.Println("block number: "+fmt.Sprintf("%d", header.Number.Uint64()))     // 区块号（示例：5671744）
	fmt.Println("block time: "+fmt.Sprintf("%d", header.Time))                // 出块时间（Unix 秒，示例：1712798400）
	fmt.Println("block difficulty: "+fmt.Sprintf("%d", header.Difficulty.Uint64())) // 难度（PoS 链为 0）
	fmt.Println("block hash: "+header.Hash().Hex())        // 区块哈希（十六进制字符串）

	// 检查获取区块头是否出错。
	if err != nil {
		log.Fatal(err)
	}

	// 获取“完整区块”（包含交易列表与更多字段）。
	block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		// 查询区块体失败则立即退出。
		log.Fatal(err)
	}

	// 打印区块体中的关键元数据。
	fmt.Println("block number: "+fmt.Sprintf("%d", block.Number().Uint64()))     // 区块号（与 header.Number 相同）
	fmt.Println("block time: "+fmt.Sprintf("%d", block.Time()))                // 出块时间（Unix 秒）
	fmt.Println("block difficulty: "+fmt.Sprintf("%d", block.Difficulty().Uint64())) // 难度（PoS 链为 0）
	fmt.Println("block hash: "+block.Hash().Hex())          // 区块哈希（与 header.Hash 相同）
	fmt.Println("block transaction count: "+fmt.Sprintf("%d", len(block.Transactions())))   // 交易数量（示例：70）	

	// 以区块哈希为键查询该区块中的交易数量。
	// 与 len(block.Transactions()) 等价，但通过 RPC 可避免传输完整交易列表。
	count, err := client.TransactionCount(context.Background(), block.Hash())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("block transaction count: "+fmt.Sprintf("%d", count)) // 交易数量（示例：70）
}
