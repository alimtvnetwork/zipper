package zipper

import (
	"github.com/mholt/archiver/v3"
	"gitlab.com/evatix-go/core/msgtype"
	"gitlab.com/evatix-go/errorwrapper"
	"gitlab.com/evatix-go/errorwrapper/errnew"
	"gitlab.com/evatix-go/pathhelper/pathjoin"

	"gitlab.com/evatix-go/zipper/compressformats"
	"gitlab.com/evatix-go/zipper/internal/deferrwrapper"
	"gitlab.com/evatix-go/zipper/zipperformats"
)

func Uncompress(uncompress *zipperformats.Uncompress) *errorwrapper.Wrapper {
	if uncompress.IsInvalid() {
		return uncompress.GetInvalidError()
	}

	switch uncompress.Options.Format {
	case compressformats.Zip.String():
		return zipUncompress(uncompress)
	case compressformats.Tar.String():
		return tarUncompress(uncompress)
	case compressformats.TarGZ.String():
		return tarGZUncompress(uncompress)
	case compressformats.TarXZ.String():
		return tarXZUncompress(uncompress)
	case compressformats.TarBz2.String():
		return tarBz2Uncompress(uncompress)
	default:
		msg := msgtype.RangeNotMeet(
			msgtype.OutOfRange.String(),
			compressformats.Min(),
			compressformats.Max(),
			compressformats.Ranges(),
		)

		return deferrwrapper.NotSupportedFormat.
			ConcatNewMessage(msg)
	}
}

func zipUncompress(uncompress *zipperformats.Uncompress) *errorwrapper.Wrapper {
	zip := archiver.Zip{
		CompressionLevel:       uncompress.Options.CompressionLevel,
		OverwriteExisting:      uncompress.Overwrite.IsForceWrite,
		MkdirAll:               uncompress.RawConfig.IsMkdirAll,
		SelectiveCompression:   uncompress.RawConfig.IsSelectiveCompression,
		ImplicitTopLevelFolder: uncompress.RawConfig.IsImplicitTopLevelFolder,
		StripComponents:        uncompress.RawConfig.StripComponents,
		ContinueOnError:        uncompress.RawConfig.IsContinueOnError,
	}

	err := zip.Unarchive(
		uncompress.PathConfig.SourcePath,
		pathjoin.JoinNormalized(
			uncompress.PathConfig.Destination.PrefixDir,
			uncompress.PathConfig.Destination.OutputDir,
		),
	)

	if err != nil {
		return deferrwrapper.ArchiveUncompress.
			ConcatNewMessage(
				"Uncompress -> unarchive of zip failed.\n" +
					uncompress.String(),
			)
	}

	return errnew.EmptyPtr
}

func tarUncompress(uncompress *zipperformats.Uncompress) *errorwrapper.Wrapper {
	tar := archiver.Tar{
		OverwriteExisting:      uncompress.Overwrite.IsForceWrite,
		MkdirAll:               uncompress.RawConfig.IsMkdirAll,
		ImplicitTopLevelFolder: uncompress.RawConfig.IsImplicitTopLevelFolder,
		StripComponents:        uncompress.RawConfig.StripComponents,
		ContinueOnError:        uncompress.RawConfig.IsContinueOnError,
	}

	err := tar.Unarchive(
		uncompress.PathConfig.SourcePath,
		pathjoin.JoinNormalized(
			uncompress.PathConfig.Destination.PrefixDir,
			uncompress.PathConfig.Destination.OutputDir,
		),
	)

	if err != nil {
		return deferrwrapper.ArchiveUncompress.
			ConcatNewMessage(
				"Uncompress -> uncompress of tar failed.\n" +
					uncompress.String(),
			)
	}

	return errnew.EmptyPtr
}

func tarGZUncompress(uncompress *zipperformats.Uncompress) *errorwrapper.Wrapper {
	tarGZ := archiver.TarGz{
		CompressionLevel: uncompress.Options.CompressionLevel,
		SingleThreaded:   uncompress.RawConfig.IsSingleThreadedCompress,
	}

	err := tarGZ.Unarchive(
		uncompress.PathConfig.SourcePath,
		pathjoin.JoinNormalized(
			uncompress.PathConfig.Destination.PrefixDir,
			uncompress.PathConfig.Destination.OutputDir,
		),
	)

	if err != nil {
		return deferrwrapper.ArchiveUncompress.
			ConcatNewMessage(
				"Uncompress -> uncompress of tar.gz failed.\n" +
					uncompress.String(),
			)
	}

	return errnew.EmptyPtr
}

func tarXZUncompress(uncompress *zipperformats.Uncompress) *errorwrapper.Wrapper {
	tarXZ := archiver.TarXz{}

	err := tarXZ.Unarchive(
		uncompress.PathConfig.SourcePath,
		pathjoin.JoinNormalized(
			uncompress.PathConfig.Destination.PrefixDir,
			uncompress.PathConfig.Destination.OutputDir,
		),
	)

	if err != nil {
		return deferrwrapper.ArchiveUncompress.
			ConcatNewMessage(
				"Uncompress -> uncompress of tar.xz failed.\n" +
					uncompress.String(),
			)
	}

	return errnew.EmptyPtr
}

func tarBz2Uncompress(uncompress *zipperformats.Uncompress) *errorwrapper.Wrapper {
	tarBz2 := archiver.TarBz2{
		CompressionLevel: uncompress.Options.CompressionLevel,
	}

	err := tarBz2.Unarchive(
		uncompress.PathConfig.SourcePath,
		pathjoin.JoinNormalized(
			uncompress.PathConfig.Destination.PrefixDir,
			uncompress.PathConfig.Destination.OutputDir,
		),
	)

	if err != nil {
		return deferrwrapper.ArchiveUncompress.
			ConcatNewMessage(
				"Uncompress -> uncompress of tar.bz2 failed.\n" +
					uncompress.String(),
			)
	}

	return errnew.EmptyPtr
}
