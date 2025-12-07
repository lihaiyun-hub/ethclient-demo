// 该示例演示如何使用 go-ethereum 的 crypto 包生成 ECDSA 私钥，
// 推导公钥与以太坊账户地址，并展示 Keccak-256 计算与地址截取规则。
package main

import (
	"crypto/ecdsa" // ECDSA 公钥类型定义
	"fmt"          // 打印输出
	"log"          // 错误输出

	"github.com/ethereum/go-ethereum/common/hexutil" // 十六进制编码辅助
	"github.com/ethereum/go-ethereum/crypto"         // 以太坊加密工具集（密钥、地址）
	"golang.org/x/crypto/sha3"                       // Keccak-256（与标准 SHA3 略有不同）
)

func CreateWallet() {
	// 生成新的 secp256k1 ECDSA 私钥（用于以太坊账户）。
	// privateKey, err := crypto.GenerateKey()
	// if err != nil {
	// 	log.Fatal(err)
	// }
    privateKey, err := crypto.HexToECDSA("eaf1fe84a43da704331bb78fbd0b0fe9782b2ad4414ae431bae9e6134e8e266a")
if err != nil {
    log.Fatal(err)
}

	// 序列化私钥为 32 字节并以十六进制打印（去掉 '0x' 前缀）。
	privateKeyBytes := crypto.FromECDSA(privateKey)
	fmt.Println(hexutil.Encode(privateKeyBytes)[2:]) // 私钥十六进制字符串

	// 从私钥推导公钥。以太坊使用未压缩公钥（前缀 0x04 + X 坐标 + Y 坐标）。
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	// 序列化未压缩公钥为字节切片：首字节 0x04 表示未压缩格式。
	publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)
	fmt.Println("from pubKey:", hexutil.Encode(publicKeyBytes)[4:]) // 去掉未压缩前缀 '0x04'

	// 使用 go-ethereum 提供的工具从公钥直接计算以太坊地址（20 字节，带 '0x' 前缀）。
	address := crypto.PubkeyToAddress(*publicKeyECDSA).Hex()
	fmt.Println(address) // 以太坊地址（EIP-55 校验格式）

	// 手动演示地址计算：对未压缩公钥的坐标（去掉首字节 0x04）做 Keccak-256，
	// 取哈希的后 20 字节作为地址。
	hash := sha3.NewLegacyKeccak256()
	hash.Write(publicKeyBytes[1:]) // 跳过首字节 0x04，只取 X||Y
	fullKeccak := hash.Sum(nil)    // 32 字节哈希
	fmt.Println("full:", hexutil.Encode(fullKeccak[:]))
	fmt.Println(hexutil.Encode(fullKeccak[12:])) // 末 20 字节即地址（去掉前 12 字节）
}
