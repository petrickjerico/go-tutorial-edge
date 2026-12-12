package main

import (
	"crypto/aes"
	"crypto/cipher"
	"fmt"
)

func decrypt(ciphertext []byte) []byte {
	fmt.Println("Decryption Program v0.01")

	// generate a new aes cipher using our 32 byte long key.
	// recall that the key is shared.
	c, err := aes.NewCipher(key)
	if err != nil {
		fmt.Println(err)
		return nil
	}

	gcm, err := cipher.NewGCM(c)
	if err != nil {
		fmt.Println(err)
		return nil
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		fmt.Println("ciphertext too short")
		return nil
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		fmt.Println(err)
		return nil
	}

	fmt.Println(string(plaintext))

	return plaintext

}
