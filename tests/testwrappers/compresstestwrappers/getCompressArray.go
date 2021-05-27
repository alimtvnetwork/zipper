package compresstestwrappers

import (
	"gitlab.com/evatix-go/zipper/compressformats"
	"gitlab.com/evatix-go/zipper/compresslevels"
	"gitlab.com/evatix-go/zipper/zipperformats"
)

func getCompressZipArray() *[]*zipperformats.Compress {
	compressArray := []*zipperformats.Compress{
		{
			PathConfig: &zipperformats.PathConfig{
				SourcePaths: []string{
					"./assets/json-formats/Compress.json",
					"./assets/json-formats/Uncompress.json",
				},
				Destination: &zipperformats.Destination{
					PrefixDir: "./temp",
					OutputDir: "assets1.zip",
				},
			},
			Options: &zipperformats.Options{
				Format:           compressformats.Zip,
				CompressionLevel: compresslevels.Best,
			},
		},
		{
			PathConfig: &zipperformats.PathConfig{
				SourcePaths: []string{
					"./assets/json-formats/Compress.json",
					"./assets/json-formats/Uncompress.json",
				},
				Destination: &zipperformats.Destination{
					PrefixDir: "./temp",
					OutputDir: "assets2.zip",
				},
			},
			Options: &zipperformats.Options{
				Format:           compressformats.Zip,
				CompressionLevel: compresslevels.Fast,
			},
		},
	}

	return &compressArray
}

func getCompressTarArray() *[]*zipperformats.Compress {
	compressArray := []*zipperformats.Compress{
		{
			PathConfig: &zipperformats.PathConfig{
				SourcePaths: []string{
					"./assets/json-formats/Compress.json",
					"./assets/json-formats/Uncompress.json",
				},
				Destination: &zipperformats.Destination{
					PrefixDir: "./temp",
					OutputDir: "assets1.tar",
				},
			},
			Options: &zipperformats.Options{
				Format: compressformats.Tar,
			},
		},
	}

	return &compressArray
}

func getCompressTarXZArray() *[]*zipperformats.Compress {
	compressArray := []*zipperformats.Compress{
		{
			PathConfig: &zipperformats.PathConfig{
				SourcePaths: []string{
					"./assets/json-formats/Compress.json",
					"./assets/json-formats/Uncompress.json",
				},
				Destination: &zipperformats.Destination{
					PrefixDir: "./temp",
					OutputDir: "assets1.tar.xz",
				},
			},
			Options: &zipperformats.Options{
				Format: compressformats.TarXZ,
			},
		},
	}

	return &compressArray
}

func getCompressTarGZArray() *[]*zipperformats.Compress {
	compressArray := []*zipperformats.Compress{
		{
			PathConfig: &zipperformats.PathConfig{
				SourcePaths: []string{
					"./assets/json-formats/Compress.json",
					"./assets/json-formats/Uncompress.json",
				},
				Destination: &zipperformats.Destination{
					PrefixDir: "./temp",
					OutputDir: "assets1.tar.gz",
				},
			},
			Options: &zipperformats.Options{
				Format: compressformats.TarGZ,
			},
		},
	}

	return &compressArray
}

func getCompressTarBz2Array() *[]*zipperformats.Compress {
	compressArray := []*zipperformats.Compress{
		{
			PathConfig: &zipperformats.PathConfig{
				SourcePaths: []string{
					"./assets/json-formats/Compress.json",
					"./assets/json-formats/Uncompress.json",
				},
				Destination: &zipperformats.Destination{
					PrefixDir: "./temp",
					OutputDir: "assets1.tar.bz2",
				},
			},
			Options: &zipperformats.Options{
				Format: compressformats.TarBz2,
			},
		},
	}

	return &compressArray
}
