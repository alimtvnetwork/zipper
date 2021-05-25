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

func Compress(compress *zipperformats.Compress) *errorwrapper.Wrapper {
	if compress.IsInvalid() {
		return compress.GetInvalidError()
	}

	switch compress.Options.Format {
	case compressformats.Zip.String():
		return zipCompress(compress)
	case compressformats.Tar.String():
		return tarCompress(compress)
	case compressformats.TarGZ.String():
		return tarGZCompress(compress)
	case compressformats.TarXZ.String():
		return tarXZCompress(compress)
	case compressformats.TarBz2.String():
		return tarBz2Compress(compress)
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

func tarBz2Compress(compress *zipperformats.Compress) *errorwrapper.Wrapper {
	tarBz2 := archiver.TarBz2{
		CompressionLevel: compress.Options.CompressionLevel,
	}

	err := tarBz2.Archive(
		compress.PathConfig.SourcePaths,
		pathjoin.JoinNormalized(
			compress.PathConfig.Destination.PrefixDir,
			compress.PathConfig.Destination.OutputDir,
		),
	)

	if err != nil {
		return deferrwrapper.ArchiveCompression.
			ConcatNewMessage(
				"Compress -> archive to tar.bz2 failed\n" +
					compress.String(),
			)
	}

	return errnew.EmptyPtr
}

func tarXZCompress(compress *zipperformats.Compress) *errorwrapper.Wrapper {
	tarXZ := archiver.TarXz{}

	err := tarXZ.Archive(
		compress.PathConfig.SourcePaths,
		pathjoin.JoinNormalized(
			compress.PathConfig.Destination.PrefixDir,
			compress.PathConfig.Destination.OutputDir,
		),
	)

	if err != nil {
		return deferrwrapper.ArchiveCompression.
			ConcatNewMessage(
				"Compress -> archive to tar.xz failed\n" +
					compress.String(),
			)
	}

	return errnew.EmptyPtr
}

func tarGZCompress(compress *zipperformats.Compress) *errorwrapper.Wrapper {
	tarGZ := archiver.TarGz{
		CompressionLevel: compress.Options.CompressionLevel,
		SingleThreaded:   compress.RawConfig.IsSingleThreadedCompress,
	}

	err := tarGZ.Archive(
		compress.PathConfig.SourcePaths,
		pathjoin.JoinNormalized(
			compress.PathConfig.Destination.PrefixDir,
			compress.PathConfig.Destination.OutputDir,
		),
	)

	if err != nil {
		return deferrwrapper.ArchiveCompression.
			ConcatNewMessage(
				"Compress -> archive to tar.gz failed\n" +
					compress.String(),
			)
	}

	return errnew.EmptyPtr
}

func tarCompress(compress *zipperformats.Compress) *errorwrapper.Wrapper {
	tar := archiver.Tar{
		OverwriteExisting:      compress.Overwrite.IsForceWrite,
		MkdirAll:               compress.RawConfig.IsMkdirAll,
		ImplicitTopLevelFolder: compress.RawConfig.IsImplicitTopLevelFolder,
		StripComponents:        compress.RawConfig.StripComponents,
		ContinueOnError:        compress.RawConfig.IsContinueOnError,
	}

	err := tar.Archive(
		compress.PathConfig.SourcePaths,
		pathjoin.JoinNormalized(
			compress.PathConfig.Destination.PrefixDir,
			compress.PathConfig.Destination.OutputDir,
		),
	)

	if err != nil {
		return deferrwrapper.ArchiveCompression.
			ConcatNewMessage(
				"Compress -> archive to tar failed\n" +
					compress.String(),
			)
	}

	return errnew.EmptyPtr
}

func zipCompress(compress *zipperformats.Compress) *errorwrapper.Wrapper {
	zip := archiver.Zip{
		CompressionLevel:       compress.Options.CompressionLevel,
		OverwriteExisting:      compress.Overwrite.IsForceWrite,
		MkdirAll:               compress.RawConfig.IsMkdirAll,
		SelectiveCompression:   compress.RawConfig.IsSelectiveCompression,
		ImplicitTopLevelFolder: compress.RawConfig.IsImplicitTopLevelFolder,
		StripComponents:        compress.RawConfig.StripComponents,
		ContinueOnError:        compress.RawConfig.IsContinueOnError,
	}

	err := zip.Archive(
		compress.PathConfig.SourcePaths,
		pathjoin.JoinNormalized(
			compress.PathConfig.Destination.PrefixDir,
			compress.PathConfig.Destination.OutputDir,
		),
	)

	if err != nil {
		return deferrwrapper.ArchiveCompression.
			ConcatNewMessage(
				"Compress -> archive to zip failed\n" +
					compress.String(),
			)
	}

	return errnew.EmptyPtr
}
