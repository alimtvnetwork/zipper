package zipper

import (
	"github.com/mholt/archiver/v3"
	"gitlab.com/evatix-go/errorwrapper"
	"gitlab.com/evatix-go/errorwrapper/errnew"
	"gitlab.com/evatix-go/pathhelper/pathjoin"

	"gitlab.com/evatix-go/zipper/internal/deferrwrapper"
	"gitlab.com/evatix-go/zipper/zipperformats"
)

func UnompressWithDefaults(uncompressWithDefaults *zipperformats.UncompressWithDefaults) *errorwrapper.Wrapper {
	if uncompressWithDefaults.IsInvalid() {
		return uncompressWithDefaults.GetInvalidError()
	}

	err := archiver.
		Unarchive(
			uncompressWithDefaults.PathConfig.SourcePath,
			pathjoin.JoinNormalized(
				uncompressWithDefaults.PathConfig.Destination.PrefixDir,
				uncompressWithDefaults.PathConfig.Destination.OutputDir,
			),
		)

	if err != nil {
		return deferrwrapper.ArchiveCompression.
			ConcatNewMessage(
				"Uncompress -> uncompress to default failed.\n" +
					uncompressWithDefaults.String(),
			)
	}

	return errnew.EmptyPtr
}
