package block

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
)

type CLI struct {
	Bc *Blockchain
}

func (cli *CLI) printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  createblockchain -address ADDRESS - Create a blockchain and send genesis block reward to ADDRESS")
	fmt.Println("  createwallet - Generates a new key-pair and saves it into the wallet file")
	fmt.Println("  getbalance -address ADDRESS - Get balance of ADDRESS")
	fmt.Println("  inspect - Inspect blockchain database")
	fmt.Println("  listaddresses - Lists all addresses from the wallet file")
	fmt.Println("  printchain - Print all the blocks of the blockchain")
	fmt.Println("  reindexutxo - Rebuilds the UTXO set")
	fmt.Println("  send -from FROM -to TO -amount AMOUNT - Send AMOUNT of coins from FROM address to TO")
}

func (cli *CLI) validateArgs() {
	if len(os.Args) < 2 {
		cli.printUsage()
		os.Exit(1)
	}
}

func (cli *CLI) createBlockchain(address, nodeID string) {
	if !ValidateAddress(address) {
		log.Panic("ERROR: Invalid address")
	}
	bc := CreateBlockchain(address, nodeID)
	defer bc.Db.Close()

	UTXOSet := UTXOSet{bc}
	UTXOSet.Reindex()

	fmt.Println("Done!")
}

func (cli *CLI) createWallet(nodeID string) {
	wallets, _ := NewWallets(nodeID)
	address := wallets.CreateWallet()

	//this func call causes error, still finding out why
	wallets.SaveToFile(nodeID)

	fmt.Printf("Your new address: %s\n", address)
}

func (cli *CLI) getBalance(address, nodeID string) {
	if !ValidateAddress(address) {
		log.Panic("ERROR: Invalid address")
	}

	bc := NewBlockchain(nodeID)
	UTXOSet := UTXOSet{bc}
	defer bc.Db.Close()

	balance := 0
	pubKeyHash := Base58Decode([]byte(address))
	pubKeyHash = pubKeyHash[1 : len(pubKeyHash)-4]
	UTXOs := UTXOSet.FindUTXO(pubKeyHash)

	for _, out := range UTXOs {
		balance += out.Value
	}

	fmt.Printf("Balance of '%s': %d\n", address, balance)
}

func (cli *CLI) listAddresses(nodeID string) {
	wallets, err := NewWallets(nodeID)
	if err != nil {
		log.Panic(err)
	}
	addresses := wallets.GetAddresses()

	for _, address := range addresses {
		fmt.Println(address)
	}
}

func (cli *CLI) printChain(nodeID string) {
	bc := NewBlockchain(nodeID)
	defer bc.Db.Close()

	bci := bc.Iterator()

	for {
		block := bci.Next()

		fmt.Printf("============ Block %x ============\n", block.Hash)
		fmt.Printf("Prev. hash: %x\n", block.PrevBlockHash)
		pow := NewProofOfWork(block)
		fmt.Printf("PoW: %s\n\n", strconv.FormatBool(pow.Validate()))
		for _, tx := range block.Transactions {
			fmt.Println(tx)
		}
		fmt.Printf("\n\n")

		if len(block.PrevBlockHash) == 0 {
			break
		}
	}
}

func (cli *CLI) reindexUTXO(nodeID string) {
	bc := NewBlockchain(nodeID)
	UTXOSet := UTXOSet{bc}
	UTXOSet.Reindex()

	count := UTXOSet.CountTransactions()
	fmt.Printf("Done! There are %d transactions in the UTXO set.\n", count)
}

func (cli *CLI) inspectDB(nodeID string) {
	fmt.Printf("╔══════════════════════════════════════════════════════════╗\n")
	fmt.Printf("║  Blockchain Inspector - Node %s                        ║\n", nodeID)
	fmt.Printf("╚══════════════════════════════════════════════════════════╝\n\n")

	// Open blockchain (reuses existing code)
	bc := NewBlockchain(nodeID)
	defer bc.Db.Close()

	// 1. Show blockchain summary
	fmt.Println("📊 BLOCKCHAIN SUMMARY")
	fmt.Println("─────────────────────────────────────────────────────────")

	bci := bc.Iterator()
	blockCount := 0
	txCount := 0

	// Count blocks and transactions
	for {
		block := bci.Next()
		blockCount++
		txCount += len(block.Transactions)

		if len(block.PrevBlockHash) == 0 {
			break
		}
	}

	fmt.Printf("   Total Blocks: %d\n", blockCount)
	fmt.Printf("   Total Transactions: %d\n", txCount)
	fmt.Printf("   Latest Block Hash: %x\n\n", bc.tip)

	// 2. Show each block
	fmt.Println("📦 BLOCKS")
	fmt.Println("─────────────────────────────────────────────────────────")

	bci = bc.Iterator()
	blockNum := blockCount

	for {
		block := bci.Next()

		fmt.Printf("\n   Block #%d\n", blockNum)
		fmt.Printf("   ├─ Hash: %x\n", block.Hash)
		fmt.Printf("   ├─ Prev: %x\n", block.PrevBlockHash)
		fmt.Printf("   ├─ Timestamp: %d\n", block.Timestamp)
		fmt.Printf("   ├─ Nonce: %d\n", block.Nonce)
		fmt.Printf("   └─ Transactions: %d\n", len(block.Transactions))

		// Show transaction details
		for i, tx := range block.Transactions {
			if tx.IsCoinBase() {
				fmt.Printf("      [%d] Coinbase TX: %x\n", i, tx.ID[:8])
			} else {
				fmt.Printf("      [%d] TX: %x\n", i, tx.ID[:8])
				fmt.Printf("          Inputs: %d, Outputs: %d\n", len(tx.Vin), len(tx.Vout))
			}
		}

		blockNum--
		if len(block.PrevBlockHash) == 0 {
			break
		}
	}

	// 3. Show UTXO set
	fmt.Println("\n💰 UTXO SET")
	fmt.Println("─────────────────────────────────────────────────────────")

	UTXOSet := UTXOSet{bc}
	utxoCount := UTXOSet.CountTransactions()

	fmt.Printf("   Unspent Transaction Outputs: %d\n\n", utxoCount)

	// 4. Show wallet info if exists
	wallets, err := NewWallets(nodeID)
	if err == nil && len(wallets.Wallets) > 0 {
		fmt.Println("👛 WALLETS")
		fmt.Println("─────────────────────────────────────────────────────────")

		for address := range wallets.Wallets {
			pubKeyHash := Base58Decode([]byte(address))
			pubKeyHash = pubKeyHash[1 : len(pubKeyHash)-4]
			utxos := UTXOSet.FindUTXO(pubKeyHash)

			balance := 0
			for _, out := range utxos {
				balance += out.Value
			}

			fmt.Printf("   Address: %s\n", address)
			fmt.Printf("   Balance: %d coins\n", balance)
			fmt.Printf("   UTXOs: %d\n\n", len(utxos))
		}
	}

	fmt.Println("✅ Inspection complete!")
}

func (cli *CLI) send(from, to string, amount int, nodeID string) {
	if !ValidateAddress(from) {
		log.Panic("ERROR: Sender address is not valid")
	}
	if !ValidateAddress(to) {
		log.Panic("ERROR: Recipient address is not valid")
	}

	bc := NewBlockchain(nodeID)
	UTXOSet := UTXOSet{bc}
	defer bc.Db.Close()

	wallets, err := NewWallets(nodeID)
	if err != nil {
		log.Panic(err)
	}
	wallet := wallets.GetWallet(from)

	tx := NewUTXOTransaction(&wallet, from, to, amount, &UTXOSet)

	cbTx := NewCoinBaseTX(from, "")
	txs := []*Transaction{cbTx, tx}

	bc.MineBlock(txs)
	bci := bc.Iterator()
	newBlock := bci.Next()

	UTXOSet.Update(newBlock)
	fmt.Println("Success!")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (cli *CLI) Run() {
	cli.validateArgs()

	nodeID := os.Getenv("NODE_ID")
	if nodeID == "" {
		fmt.Printf("NODE_ID env. var is not set!\n")
		os.Exit(1)
	}

	getBalanceCmd := flag.NewFlagSet("getbalance", flag.ExitOnError)
	createBlockchainCmd := flag.NewFlagSet("createblockchain", flag.ExitOnError)
	createWalletCmd := flag.NewFlagSet("createwallet", flag.ExitOnError)
	inspectCmd := flag.NewFlagSet("inspect", flag.ExitOnError)
	listAddressesCmd := flag.NewFlagSet("listaddresses", flag.ExitOnError)
	printChainCmd := flag.NewFlagSet("printchain", flag.ExitOnError)
	reindexUTXOCmd := flag.NewFlagSet("reindexutxo", flag.ExitOnError)
	sendCmd := flag.NewFlagSet("send", flag.ExitOnError)

	getBalanceAddress := getBalanceCmd.String("address", "", "The address to get balance for")
	createBlockchainAddress := createBlockchainCmd.String("address", "", "The address to send genesis block reward to")
	sendFrom := sendCmd.String("from", "", "Source wallet address")
	sendTo := sendCmd.String("to", "", "Destination wallet address")
	sendAmount := sendCmd.Int("amount", 0, "Amount to send")

	switch os.Args[1] {
	case "getbalance":
		err := getBalanceCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	case "createblockchain":
		err := createBlockchainCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	case "createwallet":
		err := createWalletCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	case "inspect":
		err := inspectCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	case "listaddresses":
		err := listAddressesCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	case "printchain":
		err := printChainCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	case "reindexutxo":
		err := reindexUTXOCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	case "send":
		err := sendCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	default:
		cli.printUsage()
		os.Exit(1)
	}

	if getBalanceCmd.Parsed() {
		if *getBalanceAddress == "" {
			getBalanceCmd.Usage()
			os.Exit(1)
		}
		cli.getBalance(*getBalanceAddress, nodeID)
	}

	if createBlockchainCmd.Parsed() {
		if *createBlockchainAddress == "" {
			createBlockchainCmd.Usage()
			os.Exit(1)
		}
		cli.createBlockchain(*createBlockchainAddress, nodeID)
	}

	if createWalletCmd.Parsed() {
		cli.createWallet(nodeID)
	}

	if inspectCmd.Parsed() {
		cli.inspectDB(nodeID)
	}

	if listAddressesCmd.Parsed() {
		cli.listAddresses(nodeID)
	}

	if printChainCmd.Parsed() {
		cli.printChain(nodeID)
	}

	if reindexUTXOCmd.Parsed() {
		cli.reindexUTXO(nodeID)
	}

	if sendCmd.Parsed() {
		if *sendFrom == "" || *sendTo == "" || *sendAmount <= 0 {
			sendCmd.Usage()
			os.Exit(1)
		}

		cli.send(*sendFrom, *sendTo, *sendAmount, nodeID)
	}
}
