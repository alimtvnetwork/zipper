package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"os"

	"github.com/mholt/archiver/v3"

	"gitlab.com/evatix-go/zipper"
	"gitlab.com/evatix-go/zipper/zipperinsfmt"
)

func main() {
	// fmt.Println("Hello World")
	// zipArchive()
	// zipExtract()
	// zipUnArchive()

	// tarArchive()
	// tarUnArchive()

	// tarGZArchive()
	// tarGZUnArchive()

	// tarXZArchive()
	// tarXZUnArchive()

	compressTest()
}

func compressTest() {
	jsonFile, err := os.Open("assets/json-formats/Compress.json")
	if err != nil {
		panic(err)
	}

	fmt.Println("Successfully Opened Compress.json")

	defer jsonFile.Close()

	byteValue, _ := ioutil.ReadAll(jsonFile)

	var result zipperinsfmt.Compress
	errUnmarshal := json.Unmarshal(byteValue, &result)
	if errUnmarshal != nil {
		panic(errUnmarshal)
	}

	fmt.Println(result)
	errW := zipper.ApplyCompress(&result)
	errW.HandleError()
}

func bz2Compress(in io.Reader, out io.Writer) {
	bz2 := archiver.NewBz2()
	err := bz2.Compress(in, out)
	if err != nil {
		panic(err)
	}
}

func bz2DeCompress(in io.Reader, out io.Writer) {
	bz2 := archiver.NewBz2()
	err := bz2.Decompress(in, out)
	if err != nil {
		panic(err)
	}
}

func tarXZArchive() {
	tar := archiver.NewTarXz()
	err := tar.Archive([]string{"./assets", "./go.mod"}, "test.tar.xz")
	if err != nil {
		panic(err)
	}
}

func tarXZUnArchive() {
	tar := archiver.NewTarXz()
	err := tar.Unarchive("test.tar.xz", "testasset")
	if err != nil {
		panic(err)
	}
}

func tarGZArchive() {
	tar := archiver.NewTarGz()
	err := tar.Archive([]string{"./assets", "./go.mod"}, "test.tar.gz")
	if err != nil {
		panic(err)
	}
}

func tarGZUnArchive() {
	tar := archiver.NewTarGz()
	err := tar.Unarchive("test.tar.gz", "testasset")
	if err != nil {
		panic(err)
	}
}

func tarArchive() {
	tar := archiver.NewTar()
	err := tar.Archive([]string{"./assets", "./go.mod"}, "test.tar")
	if err != nil {
		panic(err)
	}
}

func tarUnArchive() {
	tar := archiver.NewTar()
	err := tar.Unarchive("test.tar", "testasset")
	if err != nil {
		panic(err)
	}
}

func zipArchive() {
	zip := archiver.NewZip()
	zip.CompressionLevel = 0
	err := zip.Archive([]string{"Decompress.go", "ApplyCompress.go", "makefile"}, "test.zip")
	if err != nil {
		panic(err)
	}
}

func zipExtract() {
	zip := archiver.NewZip()
	srcFiles := []string{"Decompress.go"}

	for _, src := range srcFiles {
		err := zip.Extract("test.zip", src, "./output")
		if err != nil {
			panic(err)
		}
	}
}

func zipUnArchive() {
	zip := archiver.NewZip()
	err := zip.Unarchive("test.zip", "testasset")
	if err != nil {
		panic(err)
	}
}
