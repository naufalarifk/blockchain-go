package block

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestAddress(t *testing.T) {
	ws := Wallets{
		Wallets: map[string]*Wallet{},
	}
	ws.SaveToFile("3000")
}

func TestGobEncode(t *testing.T) {
	ws := Wallet{}
	walletFile := filepath.Join(os.TempDir(), fmt.Sprintf("wallet_%s.dat", "3000"))
	fileContent, err := os.ReadFile(walletFile)
	fmt.Println(fileContent)
	if err != nil {
		println(err)
	}
	ws.GobEncode()

}
