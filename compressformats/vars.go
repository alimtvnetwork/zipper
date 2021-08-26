package compressformats

import (
	"gitlab.com/evatix-go/core/coredata/coredynamic"
	"gitlab.com/evatix-go/core/coreimpl/enumimpl"
)

var (
	ranges = [...]string{
		Zip:    "Zip",
		Tar:    "Tar",
		TarGZ:  "TarGZ",
		TarXZ:  "TarXZ",
		TarBz2: "TarBz2",
	}

	rangesMap = map[string]Variant{
		"Zip":    Zip,
		"Tar":    Tar,
		"TarGZ":  TarGZ,
		"TarXZ":  TarXZ,
		"TarBz2": TarBz2,
	}

	BasicEnumImpl = enumimpl.NewBasicByteUsingIndexedSlice(
		coredynamic.TypeName(Zip),
		ranges[:])
)
