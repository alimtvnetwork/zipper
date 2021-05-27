package integratedtests

import (
	"gitlab.com/evatix-go/pathhelper/pathjoin"

	"gitlab.com/evatix-go/zipper/zipperformats"
)

func prepareUncompressWithDefaultsFromCompress(compress *zipperformats.Compress) *zipperformats.UncompressWithDefaults {
	uncompress := &zipperformats.UncompressWithDefaults{
		PathConfig: &zipperformats.PathConfig{
			// compress prefix : x and out -: y.zip, then uncompress source : x/y.zip
			SourcePath: pathjoin.JoinNormalized(
				compress.PathConfig.Destination.PrefixDir,
				compress.PathConfig.Destination.OutputDir,
			),
			Destination: &zipperformats.Destination{
				PrefixDir: TempDirectory,
				OutputDir: compress.Options.Format.String(),
			},
		},
	}

	return uncompress
}
