package main

// key is the encryption key used for AES encryption and decryption. It must be 32 bytes long for AES-256.
// Keep this key secret and do not hardcode it in production code.
var key = []byte("passphrasewhichneedstobe32bytes!")
