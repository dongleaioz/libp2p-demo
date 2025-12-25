package identity

import (
	"encoding/hex"
	"fmt"

	"github.com/ethereum/go-ethereum/crypto"
	libp2pcrypto "github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/peer"
)

// KeyManager handles key generation and conversion specific to Secp256k1
type KeyManager struct{}

// NewKeyManager creates a new instance
func NewKeyManager() *KeyManager {
	return &KeyManager{}
}

// GeneratePrivateKey creates a new Secp256k1 private key (Ethereum compatible)
func (km *KeyManager) GeneratePrivateKey() (string, error) {
	privKey, err := crypto.GenerateKey()
	if err != nil {
		return "", err
	}
	// Convert ECDSA private key to Hex string for storage
	privKeyBytes := crypto.FromECDSA(privKey)
	return hex.EncodeToString(privKeyBytes), nil
}

// LoadLibp2pKey converts a hex string to a Libp2p PrivateKey
func (km *KeyManager) LoadLibp2pKey(hexKey string) (libp2pcrypto.PrivKey, error) {
	privKeyBytes, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, fmt.Errorf("invalid hex string: %v", err)
	}

	// Load into ECDSA format first
	// ecdsaPrivKey, err := crypto.ToECDSA(privKeyBytes)
	// if err != nil {
	// 	return nil, err
	// }

	// Convert ECDSA to Libp2p Crypto Private Key
	// Note: We must marshal it to bytes and unmarshal using libp2p to ensure correct wrapper
	// However, libp2p has a helper to wrap standard ecdsa keys if needed,
    // but here we use the specific Secp256k1 unmarshal from libp2p.
    // The clean way using libp2p crypto:
    privKey, err := libp2pcrypto.UnmarshalSecp256k1PrivateKey(privKeyBytes)
    return privKey, err
}

// GetEthAddress derives the Ethereum address from a Libp2p Public Key
func (km *KeyManager) GetEthAddress(pubKey libp2pcrypto.PubKey) (string, error) {
	// Get raw bytes. For Secp256k1 in libp2p, Raw() returns the compressed format (33 bytes)
	rawPub, err := pubKey.Raw()
	if err != nil {
		return "", err
	}

	// Parse compressed public key back to ECDSA
	ecdsaPubKey, err := crypto.DecompressPubkey(rawPub)
	if err != nil {
		return "", fmt.Errorf("failed to decompress public key: %v", err)
	}

	// Use go-ethereum to get the address
	address := crypto.PubkeyToAddress(*ecdsaPubKey)
	return address.Hex(), nil
}

// GetPeerID generates PeerID from Public Key
func (km *KeyManager) GetPeerID(pubKey libp2pcrypto.PubKey) (peer.ID, error) {
	return peer.IDFromPublicKey(pubKey)
}
