package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

var Signatures map[string]interface{} // will contain dynamic data

func LoadStackSignatures() error {
	// find file relative to project root
	path := filepath.Join("config", "stack_signatures.json")

	f, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	err = json.Unmarshal(f, &Signatures)
	if err != nil {
		return err
	}

	return nil
}
