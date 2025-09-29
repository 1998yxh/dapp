package main

import (
	"dapp/store"
	"log"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	contractAddr = "0xC89a8fC2097bCEa258687820b6e0DDAe530a3E0b"
)

func main() {
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/2a5f9ef11f004050bed2c3258b5b55a8")
	if err != nil {
		log.Fatal(err)
	}
	storeContract, err := store.NewStore(common.HexToAddress(contractAddr), client)
	if err != nil {
		log.Fatal(err)
	}

	_ = storeContract
}
