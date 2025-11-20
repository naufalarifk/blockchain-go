


start by doing go run . createwallet

  createblockchain -address ADDRESS - Create a blockchain and send genesis block reward to ADDRESS
  createwallet - Generates a new key-pair and saves it into the wallet file
  getbalance -address ADDRESS - Get balance of ADDRESS
  listaddresses - Lists all addresses from the wallet file
  printchain - Print all the blocks of the blockchain
  reindexutxo - Rebuilds the UTXO set
  send -from FROM -to TO -amount AMOUNT - Send AMOUNT of coins from FROM address to TO

  i need to fix this readme.md later, this needs to be right

  done added and fixed testing on address.go, done setting env.

  btw u can set NODE_ID on .env, anything you like for example 42069