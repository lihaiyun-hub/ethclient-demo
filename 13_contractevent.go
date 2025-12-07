package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"ethclient-demo/token"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// SubscribeTransferEvent 演示订阅 MyToken 的 Transfer 事件
func SubscribeTransferEvent() {
	fmt.Println("connecting RPC for subscription: wss://hoodi.infura.io/ws/v3/...")
	client, err := ethclient.Dial("wss://hoodi.infura.io/ws/v3/e1ce389c68804f408c3addf3e8428d36")
	if err != nil {
		log.Fatal(err)
	}
	filterer, err := token.NewMyTokenFilterer(common.HexToAddress(contractAddr), client)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("filterer initialized, creating subscription for Transfer")

	sink := make(chan *token.MyTokenTransfer, 16)
	sub, err := filterer.WatchTransfer(&bind.WatchOpts{Context: context.Background()}, sink, nil, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer sub.Unsubscribe()
	fmt.Println("subscription started, awaiting events...")

	timeout := time.NewTimer(30 * time.Second)
	defer timeout.Stop()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	recv := 0

	for {
		select {
		case evt := <-sink:
			recv++
			fmt.Printf("Transfer: from=%s to=%s value=%s block=%d tx=%s\n", evt.From.Hex(), evt.To.Hex(), evt.Value.String(), evt.Raw.BlockNumber, evt.Raw.TxHash.Hex())
			fmt.Printf("received events: %d\n", recv)
		case <-ticker.C:
			fmt.Println("listening... no events yet")
		case err := <-sub.Err():
			fmt.Printf("subscription error: %v\n", err)
			log.Fatal(err)
		case <-timeout.C:
			fmt.Println("subscribe timeout")
			return
		}
	}
}

// FilterTransferEvents 演示按区块范围过滤 MyToken 的 Transfer 事件
func FilterTransferEvents(start, end uint64, from, to []common.Address) {
	fmt.Printf("filtering Transfer events: start=%d end=%d\n", start, end)
	client, err := ethclient.Dial("https://hoodi.infura.io/v3/e1ce389c68804f408c3addf3e8428d36")
	if err != nil {
		log.Fatal(err)
	}
	filterer, err := token.NewMyTokenFilterer(common.HexToAddress(contractAddr), client)
	if err != nil {
		log.Fatal(err)
	}

	opts := &bind.FilterOpts{Start: start, End: &end}
	iter, err := filterer.FilterTransfer(opts, from, to)
	if err != nil {
		log.Fatal(err)
	}
	defer iter.Close()
	found := 0
	for iter.Next() {
		evt := iter.Event
		fmt.Printf("Transfer: from=%s to=%s value=%s block=%d tx=%s\n", evt.From.Hex(), evt.To.Hex(), evt.Value.String(), evt.Raw.BlockNumber, evt.Raw.TxHash.Hex())
		found++
	}
	if iter.Error() != nil {
		log.Fatal(iter.Error())
	}
	if found == 0 {
		fmt.Println("no events found in range")
	} else {
		fmt.Printf("total events: %d\n", found)
	}
}

// FilterRecentTransfers 演示过滤最近 N 块区间的 Transfer 事件
func FilterRecentTransfers(recent uint64) {
	client, err := ethclient.Dial("https://hoodi.infura.io/v3/e1ce389c68804f408c3addf3e8428d36")
	if err != nil {
		log.Fatal(err)
	}
	hdr, err := client.HeaderByNumber(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}
	latest := hdr.Number.Uint64()
	var start uint64
	if latest > recent {
		start = latest - recent
	} else {
		start = 0
	}
	FilterTransferEvents(start, latest, nil, nil)
}

// FilterTransfersByAddress 演示只过滤涉及指定地址的 Transfer 事件
// 传入的地址既可作为 from 也可作为 to 进行过滤
func FilterTransfersByAddress(recent uint64, addrHex string) {
	fmt.Printf("filtering recent=%d by address=%s\n", recent, addrHex)
	client, err := ethclient.Dial("https://hoodi.infura.io/v3/e1ce389c68804f408c3addf3e8428d36")
	if err != nil {
		log.Fatal(err)
	}
	hdr, err := client.HeaderByNumber(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}
	latest := hdr.Number.Uint64()
	var start uint64
	if latest > recent {
		start = latest - recent
	} else {
		start = 0
	}
	addr := common.HexToAddress(addrHex)
	from := []common.Address{addr}
	to := []common.Address{addr}
	FilterTransferEvents(start, latest, from, to)
}
