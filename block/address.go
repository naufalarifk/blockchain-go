package block

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"os"

	// need to fix this deprecation
	"golang.org/x/crypto/ripemd160"
)

const version = byte(0x00)
const walletFile = "wallet_%s.dat"
const addressChecksumLen = 4

func init() {
	gob.Register(&Wallet{})
	gob.Register(&Wallets{})
}

type Wallet struct {
	PrivateKey ecdsa.PrivateKey
	PublicKey  []byte
}

type Wallets struct {
	Wallets map[string]*Wallet
}

func (w *Wallet) GobEncode() ([]byte, error) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)

	if err := enc.Encode(w.PrivateKey.D); err != nil {
		return nil, err
	}

	if err := enc.Encode(w.PrivateKey.PublicKey.X); err != nil {
		return nil, err
	}
	if err := enc.Encode(w.PrivateKey.PublicKey.Y); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func (w *Wallet) GobDecode(b []byte) error {
	buf := bytes.NewReader(b)
	dec := gob.NewDecoder(buf)

	var d, x, y big.Int

	if err := dec.Decode(&d); err != nil {
		return err
	}
	if err := dec.Decode(&x); err != nil {
		return err
	}
	if err := dec.Decode(&y); err != nil {
		return err
	}

	curve := elliptic.P256()
	if !curve.IsOnCurve(&x, &y) {
		return fmt.Errorf("point not on curve")
	}

	w.PrivateKey = ecdsa.PrivateKey{
		PublicKey: ecdsa.PublicKey{
			Curve: curve,
			X:     &x,
			Y:     &y,
		},
		D: &d,
	}

	w.PublicKey = append(w.PrivateKey.PublicKey.X.Bytes(), w.PrivateKey.PublicKey.Y.Bytes()...)

	return nil
}

func NewWallets(nodeID string) (*Wallets, error) {
	wallets := Wallets{}
	wallets.Wallets = make(map[string]*Wallet)

	err := wallets.LoadFromFile(nodeID)
	return &wallets, err
}

func (ws *Wallets) LoadFromFile(nodeID string) error {
	file := fmt.Sprintf("wallet_%s.dat", nodeID)
	if _, err := os.Stat(file); os.IsNotExist(err) {
		return err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}

	buf := bytes.NewReader(data)
	dec := gob.NewDecoder(buf)

	return dec.Decode(ws)
}

func (ws Wallets) SaveToFile(nodeID string) error {

	file := fmt.Sprintf(walletFile, nodeID)

	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)

	err := enc.Encode(ws)
	if err != nil {
		log.Panicln(err)
	}

	err = os.WriteFile(file, buf.Bytes(), 0600)
	if err != nil {
		log.Panicln(err)
	}
	return err
}

func NewWallet() *Wallet {
	private, public := newKeypair()
	wallet := Wallet{private, public}
	return &wallet
}

func newKeypair() (ecdsa.PrivateKey, []byte) {
	curve := elliptic.P256()
	private, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		log.Panic(err)
	}
	pubKey := append(private.PublicKey.X.Bytes(), private.Y.Bytes()...)

	return *private, pubKey
}

func HashPubKey(pubKey []byte) []byte {
	publicSHA256 := sha256.Sum256(pubKey)

	RIPEMD160Hasher := ripemd160.New()
	_, err := RIPEMD160Hasher.Write(publicSHA256[:])
	if err != nil {
		log.Panic(err)
	}
	publicRIPEMD160 := RIPEMD160Hasher.Sum(nil)

	return publicRIPEMD160
}

func checksum(payload []byte) []byte {
	firstSha := sha256.Sum256(payload)
	secondSha := sha256.Sum256(firstSha[:])

	return secondSha[:addressChecksumLen]
}

func ValidateAddress(address string) bool {
	pubKeyHash := Base58Decode([]byte(address))
	actualChecksum := pubKeyHash[len(pubKeyHash)-addressChecksumLen:]
	version := pubKeyHash[0]
	pubKeyHash = pubKeyHash[1 : len(pubKeyHash)-addressChecksumLen]
	targetChecksum := checksum(append([]byte{version}, pubKeyHash...))

	return bytes.Equal(actualChecksum, targetChecksum)
}

func (w Wallet) GetAddress() []byte {
	pubKeyHash := HashPubKey(w.PublicKey)

	versionedPayload := append([]byte{version}, pubKeyHash...)
	checksum := checksum(versionedPayload)

	fullPayload := append(versionedPayload, checksum...)
	address := Base58Encode(fullPayload)
	return address
}

func (ws *Wallets) CreateWallet() string {
	wallet := NewWallet()

	address := fmt.Sprintf("%s", wallet.GetAddress())

	ws.Wallets[address] = wallet

	return address
}

func (ws *Wallets) GetAddresses() []string {
	var addresses []string

	for address := range ws.Wallets {
		addresses = append(addresses, address)
	}
	return addresses
}

func (ws Wallets) GetWallet(address string) *Wallet {
	wallet, ok := ws.Wallets[address]
	if !ok {
		log.Panicf("Wallet not found for this address %s", wallet)
	}
	return wallet
}
