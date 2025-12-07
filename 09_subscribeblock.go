// 该示例演示如何使用 go-ethereum 通过 WebSocket 订阅新区块头，并在收到头后拉取完整区块信息打印关键字段。
// 注意：Ropsten 网络已下线，示例中的 wss 端点仅用于说明用法，请替换为可用网络（如 Sepolia/Mainnet）的 WebSocket URL。
package main

import (
	"context" // 控制 RPC 调用生命周期（取消、超时等）
	"fmt"     // 标准输出打印
	"log"     // 错误日志输出
	"time"    // 简单重试等待

	"github.com/ethereum/go-ethereum/core/types" // 区块头与交易等核心类型定义
	"github.com/ethereum/go-ethereum/ethclient"  // 以太坊 RPC/WebSocket 客户端
)

// SubscribeBlock 订阅新出块头并打印完整区块信息的简单示例。
// 提示：订阅接口仅在 WebSocket 端点可用；Ropsten 已下线，请替换为可用网络的 wss URL。
func SubscribeBlock() {
	// 建立与节点的 WebSocket 连接；仅 wss 端点支持订阅（pub/sub）接口。
	wsURL := "wss://sepolia.infura.io/ws/v3/e1ce389c68804f408c3addf3e8428d36"
	
	fmt.Printf("连接 RPC: %s\n", wsURL)
	wsClient, err := ethclient.Dial(wsURL)
	if err != nil {
		log.Fatal(err)
	}

	rpcURL := "https://sepolia.infura.io/v3/e1ce389c68804f408c3addf3e8428d36"
	
	httpClient, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatal(err)
	}

	// 创建一个用于接收“新区块头”的通道。SubscribeNewHead 会向该通道推送 *types.Header。
	// 这里使用无缓冲通道：只有当消费方就绪时才会接收下一条消息。
	headers := make(chan *types.Header)

	// 发起对“NewHead”事件的订阅。返回的 sub 提供一个错误通道（sub.Err），用于报告订阅层面的异常。
	// 注意：建议在生产环境为 context 设置超时或取消，避免长时间阻塞。
	sub, err := wsClient.SubscribeNewHead(context.Background(), headers)
	if err != nil {
		log.Fatal(err)
	}

	// 事件循环：阻塞等待订阅错误或新区块头。
	// 在实际项目中应当提供退出条件（例如收到退出信号时 break）并优雅地取消订阅。
	for {
		select {
		case err := <-sub.Err():
			// 订阅链路出现错误（网络中断、端点关闭等），此处直接退出。
			log.Fatal(err)
		case header := <-headers:
			// 收到新区块头。Header 仅包含元数据，不含交易列表。
			fmt.Println(header.Hash().Hex()) // 示例：打印头部哈希

			// 根据区块头哈希拉取完整区块，以便访问交易、时间戳等详细字段。
			// 注意：链上可能发生临时分叉（reorg），刚收到的头部不一定最终归属主链。
			var block *types.Block
			for i := 0; i < 8; i++ {
				b, err := httpClient.BlockByHash(context.Background(), header.Hash())
				if err == nil {
					block = b
					break
				}
				if err.Error() == "not found" || err.Error() == "JSON-RPC response has no result" {
					// 订阅刚收到的新头，部分提供商可能存在短暂延迟，重试几次即可。
					time.Sleep(1 * time.Second)
					continue
				}
				// 若哈希查询持续失败，尝试按高度查询作为回退。
				b2, err2 := httpClient.BlockByNumber(context.Background(), header.Number)
				if err2 == nil && b2 != nil {
					block = b2
					break
				}
				log.Fatal(err)
			}
			if block == nil {
				fmt.Printf("区块暂未可用（可能是轻微延迟或重组）：%s\n", header.Hash().Hex())
				continue
			}

			// 打印完整区块的一些常见字段
			fmt.Println(block.Hash().Hex())        // 区块哈希（与 header.Hash() 一致）
			fmt.Println(block.Number().Uint64())   // 区块高度（uint64）
			fmt.Println(block.Time())              // 区块时间戳（Unix 秒，UTC）
			fmt.Println(block.Nonce())             // 工作量证明 nonce；在 PoS 网络中该值不具意义
			fmt.Println(len(block.Transactions())) // 交易数量
		}
	}
}
