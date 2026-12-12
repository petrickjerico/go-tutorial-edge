# Advanced Encryption Standard (AES) in Go

AES is a symmetric key encryption algorithm that makes use of a shared secret between the sender and the receiver. AES is the most efficient and convenient encryption there is.

This exercise explores the following:

- Encrypt text using AES in Go
- Write this encrypted text as a file
- Decrypt text using shared secret

# Deep dive into AES

0. Keep a 32-byte key to be shared for encryption by sender and decrypytion by recipient.

   ```
   key := []byte("passphrasewhichneedstobe32bytes!")
   ```

1. Generate a new AES Cipher using this key.

   ```
   c = aes.NewCipher(key)
   ```

2. Implement a mode of operation for the cipher. The most common one is Galois/Counter Mode (GCM).

   ```
   gcm = cipher.NewGCM(c)
   ```

3. Generate a Number used ONCE (NONCE) using the GCM.
   - This nonce becomes the array size used to populate the encrypted data.
   - This nonce is also passed to Seal later on.

   ```
   nonce := make([]byte, gcm.NonceSize())
   ```

4. Populate the nonce array.

   ```
   io.ReadFull(rand.Reader, nonce)
   ```

5. Finally, encrypt the data using Seal.
   - Seal encrypts and authenticates plaintext.
   - Seal authenticates the additional data and appends the result to dst,
   - It then returns the updated slice.
   - IMPORTANT: The nonce must be NonceSize() bytes long and unique for all time, for a given key.

   ```
   gcm.Seal(nonce, nonce, text, nil)
   ```
