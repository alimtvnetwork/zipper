package main

import (
	"fmt"
	"io"

	"github.com/mholt/archiver/v3"
)

func main() {
	fmt.Println("Hello World")
	// zipArchive()
	// zipUnArchive()

	// tarArchive()
	// tarUnArchive()

	// tarGZArchive()
	// tarGZUnArchive()

	// tarXZArchive()
	// tarXZUnArchive()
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
	err := zip.Archive([]string{"./assets", "./go.mod"}, "test.zip")
	if err != nil {
		panic(err)
	}
}

func zipUnArchive() {
	zip := archiver.NewZip()
	err := zip.Unarchive("test.zip", "testasset")
	if err != nil {
		panic(err)
	}
}
