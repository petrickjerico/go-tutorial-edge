package main

import "os"

func ReadFile(filename string) ([]byte, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func WriteFile(filename string, data []byte) error {
	err := os.WriteFile(filename, data, 0600)
	if err != nil {
		return err
	}
	return nil
}
