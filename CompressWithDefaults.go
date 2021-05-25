package zipper

import (
	"github.com/mholt/archiver/v3"
	"gitlab.com/evatix-go/errorwrapper"
	"gitlab.com/evatix-go/errorwrapper/errnew"
	"gitlab.com/evatix-go/pathhelper/pathjoin"

	"gitlab.com/evatix-go/zipper/internal/deferrwrapper"
	"gitlab.com/evatix-go/zipper/zipperformats"
)

func CompressWithDefaults(compressWithDefaults *zipperformats.CompressWithDefaults,) *errorwrapper.Wrapper {
	if compressWithDefaults.IsInvalid() {
		return compressWithDefaults.GetInvalidError()
	}

	err := archiver.
		Archive(
			compressWithDefaults.PathConfig.SourcePaths,
			pathjoin.JoinNormalized(
				compressWithDefaults.PathConfig.Destination.PrefixDir,
				compressWithDefaults.PathConfig.Destination.OutputDir,
			),
		)

	if err != nil {
		return deferrwrapper.ArchiveCompression.
			ConcatNewMessage(
				"Compress -> archive to default failed\n" +
					compressWithDefaults.String(),
			)
	}

	return errnew.EmptyPtr
}
