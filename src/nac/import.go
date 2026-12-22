package nac

import (
	"encoding/json"
	"os"
)

func ImportConfig(filename string) (*PolicyEngine, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var e PolicyEngine

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&e); err != nil {
		return nil, err
	}

	return &e, nil
}

func (e *PolicyEngine) Export(filename string) error {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	return encoder.Encode(e)
}
