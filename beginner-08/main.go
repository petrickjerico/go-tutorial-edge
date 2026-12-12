package main

var text = []byte("My Super Secret Code Stuff")

func main() {

	// Step 1: Encrypt the text and write it to a file
	encrypted := encrypt(text)

	// Step 2: Write the encrypted text to a file
	WriteFile("myfile.data", encrypted)

	// Step 3: Read the encrypted text from the file
	data, err := ReadFile("myfile.data")
	if err != nil {
		println("Error reading file:", err.Error())
		return
	}

	// Step 4: Decrypt the encrypted text and the text read from the file
	decryptedFromFile := decrypt(data)

	if string(decryptedFromFile) != string(text) {
		println("Decryption failed")
	} else {
		println("Decryption successful")
	}
}
