package config

import (
	"encoding/json"
	"fmt"
	"os"

	"libp2p-demo/pkg/identity"
)

const DefaultConfigPath = "node_config.json"

type Config struct {
	PrivateKeyHex string `json:"private_key"`       // Identity
	ListenPort    int    `json:"listen_port"`       // Port to listen (Coordinator)
	TargetAddr    string `json:"target_addr"`       // Address to dial (Worker uses this)
}

// Manager handles configuration lifecycle
type Manager struct {
	filePath string
	keyMgr   *identity.KeyManager
}

func NewManager(path string) *Manager {
	if path == "" {
		path = DefaultConfigPath
	}
	return &Manager{
		filePath: path,
		keyMgr:   identity.NewKeyManager(),
	}
}

func (m *Manager) LoadOrInit() (*Config, error) {
	// Check if file exists
	if _, err := os.Stat(m.filePath); os.IsNotExist(err) {
		fmt.Printf("Config file not found at %s. Creating new one...\n", m.filePath)
		return m.createDefault()
	}

	// Read file
	data, err := os.ReadFile(m.filePath)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (m *Manager) createDefault() (*Config, error) {
	// Generate a new Secp256k1 key
	privKeyHex, err := m.keyMgr.GeneratePrivateKey()
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		PrivateKeyHex: privKeyHex,
		ListenPort:    4001, // Default port
		TargetAddr:    "",   // Empty by default
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, err
	}

	if err := os.WriteFile(m.filePath, data, 0644); err != nil {
		return nil, err
	}

	return cfg, nil
}
