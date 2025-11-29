package block

import (
	"blockchain-go/config"
	"fmt"

	"github.com/boltdb/bolt"
)

type BlockchainIterator struct {
	currentHash []byte
	db          *bolt.DB
}

func (bc *Blockchain) Iterator() *BlockchainIterator {
	bci := &BlockchainIterator{bc.tip, bc.Db}

	// fmt.Println(bci)
	// fmt.Println(bci.db)
	// fmt.Printf("Saved key (from ForEach): %x\n", )
	// fmt.Printf("Current key: %x\n", bci.currentHash)
	// fmt.Println("Equal?", bytes.Equal(keyFromDB, bci.currentHash))

	return bci
}

func (i *BlockchainIterator) Next() *Block {
	var block *Block
	node := config.GetNodeID()
	fmt.Println(node)
	err := i.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		b.ForEach(func(k, v []byte) error {
			fmt.Printf("Found key: %x\n", k)
			return nil
		})
		encodedBlock := b.Get(i.currentHash)
		if encodedBlock == nil {
			fmt.Println("ERROR: Block not found")
		}

		// encoded block is now appearing, this issue seems to stem from env loading and stuff. first assumption
		// existing blockchain cannot be read
		// fmt.Println("encoded", encodedBlock)
		block = DeserializeBlock(encodedBlock)
		return nil
	})
	if err != nil {
		fmt.Println(err)
	}
	i.currentHash = block.PrevBlockHash
	return block
}
