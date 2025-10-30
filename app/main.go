package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
)

const objectsDir string = ".git/objects/"
const nullOperator string = "\x00"

func gitObjReaderHelper(inputSha string) []byte {
	dir := objectsDir + inputSha[:2]
	fileName := inputSha[2:]
	fullPath := dir + "/" + fileName

	f, err := os.OpenFile(fullPath, os.O_RDONLY, os.ModePerm)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %s\n", err)
		os.Exit(1)
	}
	defer f.Close()

	r, err := zlib.NewReader(f)
	if err != nil {
		panic(err)
	}
	defer r.Close()
	decompressedBytes, err := io.ReadAll(r)
	if err != nil {
		panic(err)
	}

	return decompressedBytes
}

func catFile(inputSha string) {
	decompressedBytes := gitObjReaderHelper(inputSha)
	content := strings.Split(string(decompressedBytes), nullOperator)[1]
	// this will print the contents
	fmt.Fprintf(os.Stdout, "%s", content)
	os.Exit(0)
}

func hashObject(file string) {

	fileByte, err := os.ReadFile(file)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %s\n", err)
		os.Exit(1)
	}

	contentString := fmt.Sprintf("blob %d\x00%s", len(fileByte), fileByte)

	bufBytes := new(bytes.Buffer)
	// bufBytes.WriteString(contentString)
	writer := zlib.NewWriter(bufBytes)
	_, err = writer.Write([]byte(contentString))

	if err != nil {
		panic(err)
	}

	if err := writer.Close(); err != nil {
		panic(err)
	}

	contentBytes := sha1.Sum([]byte(contentString))
	contentHexString := hex.EncodeToString(contentBytes[:])
	dir := fmt.Sprintf(".git/objects/%s", contentHexString[:2])
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		panic(err)
	}

	err = os.WriteFile(fmt.Sprintf("%s/%s", dir, contentHexString[2:]), bufBytes.Bytes(), os.ModePerm)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s", contentHexString)
	os.Exit(0)
}

func lsTree(inputSha string) {
	decompressedBytes := gitObjReaderHelper(inputSha)

	nullByteIdx := bytes.IndexByte(decompressedBytes, 0)

	// headerBytes := decompressedBytes[:nullByteIdx+1]
	contentBytes := decompressedBytes[nullByteIdx+1:]

	parts := bytes.Split(contentBytes, []byte(nullOperator))
	newParts := parts[:len(parts)-1] //removing last sha

	for i := range newParts {
		splittedEntry := bytes.Split(newParts[i], []byte(" "))
		fmt.Println(string(splittedEntry[1]))
	}
	os.Exit(0)
}

// Usage: your_program.sh <command> <arg1> <arg2> ...
func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintf(os.Stderr, "Logs from your program will appear here!\n")

	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: mygit <command> [<args>...]\n")
		os.Exit(1)
	}

	switch command := os.Args[1]; command {
	case "init":
		// TODO: Uncomment the code below to pass the first stage!

		for _, dir := range []string{".git", ".git/objects", ".git/refs"} {
			if err := os.MkdirAll(dir, 0755); err != nil {
				fmt.Fprintf(os.Stderr, "Error creating directory: %s\n", err)
			}
		}

		headFileContents := []byte("ref: refs/heads/main\n")
		if err := os.WriteFile(".git/HEAD", headFileContents, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing file: %s\n", err)
		}

		fmt.Println("Initialized git directory")

	case "cat-file":
		if len(os.Args) < 4 {
			fmt.Fprintf(os.Stderr, "usage: mygit cat-file -p [<args>...]\n")
			os.Exit(1)
		}

		inputSha := os.Args[3]
		catFile(inputSha)

	case "hash-object":
		if len(os.Args) < 4 {
			fmt.Fprintf(os.Stderr, "usage: mygit hash-object -w [<args>...]\n")
			os.Exit(1)
		}

		hashObject(os.Args[3])
	case "ls-tree":
		lsTree(os.Args[3])
	}
}
