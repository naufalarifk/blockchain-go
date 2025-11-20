package block

import (
	"testing"
)

func TestSaveToFile(t *testing.T) {
	ws := Wallets{
		Wallets: map[string]*Wallet{},
	}
	ws.SaveToFile("3000")
}

func TestLoadFile(t *testing.T) {
	ws := Wallets{
		Wallets: map[string]*Wallet{},
	}
	ws.LoadFromFile("3000")
}
