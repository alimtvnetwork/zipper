package integratedtests

import (
	"gitlab.com/evatix-go/pathhelper/pathjoin"

	"gitlab.com/evatix-go/zipper/zipperinsfmt"
)

func prepareDecompressWithDefaultsFromCompress(compress *zipperinsfmt.Compress) *zipperinsfmt.DecompressWithDefaults {
	decompress := &zipperinsfmt.DecompressWithDefaults{
		SourcePath: pathjoin.JoinNormalized(
			compress.Destination.PrefixDir,
			compress.Destination.OutputDir,
		),
		Destination: &zipperinsfmt.Destination{
			PrefixDir: TempDirectory,
			OutputDir: compress.Options.Format.String(),
		},
	}

	return decompress
}
