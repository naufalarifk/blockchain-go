package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

// OKAY THIS IMPLEMENTATION MIGHT BE WEIRD FOR SOME PPL WHO WORKED WITH GOLANG PROFESSIONALLY,
// I HAVE TO FIX IT ASAP

type Config struct {
	NodeID string
}

var C Config

func init() {
	err := godotenv.Load()
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("Warning: error loading .env file %s", err)
		}
	}

	nodeID := os.Getenv("NODE_ID")

	if nodeID == "" {
		nodeID = "3000"
		fmt.Println("NODE_ID is not set in the .env, using default:3000")
		fmt.Println("Set NODE_ID in .env file or environment to use a custom node ID")
	}

	C = Config{
		NodeID: nodeID,
	}
}

func GetNodeID() string {
	return C.NodeID
}
