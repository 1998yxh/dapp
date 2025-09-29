package main

import (
	"context"
	"crypto/ecdsa"
	"dapp/counter"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func deploy(client *ethclient.Client) {
	privateKey, err := crypto.HexToECDSA("86b80ee6bfd6f6c7976dc6d2a3266adb58ce25755c845b5db54d90bd8a652b78")
	if err != nil {
		log.Fatal(err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	chainId, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainId)
	if err != nil {
		log.Fatal(err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)     // in wei
	auth.GasLimit = uint64(300000) // in units
	auth.GasPrice = gasPrice

	address, tx, instance, err := counter.DeployCounter(auth, client)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(address.Hex())   //0xAbCdd706c23b043e38e271A7065502d2CF309F3b
	fmt.Println(tx.Hash().Hex()) //0x0b5c2cc576708ba718423b317fd2f68748b82940b8516c140f46cb9100b08ee5

	_ = instance
}

func invokeFunctions(client *ethclient.Client) {
	// 合约地址
	contractAddress := "0xAbCdd706c23b043e38e271A7065502d2CF309F3b"

	// 创建合约实例
	instance, err := counter.NewCounter(common.HexToAddress(contractAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	// 设置私钥和交易选项
	privateKey, err := crypto.HexToECDSA("86b80ee6bfd6f6c7976dc6d2a3266adb58ce25755c845b5db54d90bd8a652b78")
	if err != nil {
		log.Fatal(err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	chainId, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainId)
	if err != nil {
		log.Fatal(err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)
	auth.GasLimit = uint64(300000)
	auth.GasPrice = gasPrice

	// 1. 读取当前计数值
	fmt.Println("读取当前计数值...")
	count, err := instance.GetCount(&bind.CallOpts{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("当前计数值: %s\n", count.String())

	// 2. 调用increment方法增加计数
	fmt.Println("调用increment方法...")
	tx, err := instance.Increment(auth)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Increment交易哈希: %s\n", tx.Hash().Hex()) //0x84b4cc18c1f35056d98eebc7f7705a2e5121ac60268a12498fcc0ab67effd912

	// 等待交易确认
	fmt.Println("等待交易确认...")
	receipt, err := bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("交易状态: %d\n", receipt.Status)

	// 3. 再次读取计数值确认变化
	fmt.Println("再次读取计数值...")
	newCount, err := instance.GetCount(&bind.CallOpts{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("新的计数值: %s\n", newCount.String())

	// 4. 调用decrement方法减少计数
	fmt.Println("调用decrement方法...")

	// 更新nonce
	nonce, err = client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}
	auth.Nonce = big.NewInt(int64(nonce))

	tx2, err := instance.Decrement(auth)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Decrement交易哈希: %s\n", tx2.Hash().Hex()) //0xd235d2f33164fbd8e791eeff181cb9fba80cb8660283e62b18dcb52d6b1265f7

	// 等待交易确认
	fmt.Println("等待交易确认...")
	receipt2, err := bind.WaitMined(context.Background(), client, tx2)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("交易状态: %d\n", receipt2.Status)

	// 5. 最后读取计数值
	fmt.Println("最后读取计数值...")
	finalCount, err := instance.GetCount(&bind.CallOpts{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("最终计数值: %s\n", finalCount.String())
}

func main() {
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/2a5f9ef11f004050bed2c3258b5b55a8")
	if err != nil {

		log.Fatal(err)
	}
	//deploy(client)
	invokeFunctions(client)

}
