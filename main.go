package main

import (
	"blockchain-go/block"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// bc := block.NewBlockchain()
	// defer bc.Db.Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env")
	}

	nodeId := os.Getenv("NODE_ID")

	if nodeId == "" {
		fmt.Printf("NODE_ID env. var is not set!\n")
		os.Exit(1)
	}

	cli := block.CLI{NodeID: nodeId}
	cli.Run()
}

//TODO ENV
