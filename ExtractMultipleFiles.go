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

func ExtractMultipleFiles(multipleFiles *zipperformats.ExtractMultipleFiles) *errorwrapper.Wrapper {
	if multipleFiles.IsInvalid() {
		return multipleFiles.GetInvalidError()
	}

	switch multipleFiles.Options.Format {
	case compressformats.Zip:
		return zipExtractMultipleFiles(multipleFiles)
	case compressformats.Tar:
		return tarExtractMultipleFiles(multipleFiles)
	case compressformats.TarGZ:
		return tarGZExtractMultipleFiles(multipleFiles)
	case compressformats.TarXZ:
		return tarXZExtractMultipleFiles(multipleFiles)
	case compressformats.TarBz2:
		return tarBz2ExtractMultipleFiles(multipleFiles)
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

func zipExtractMultipleFiles(extractFiles *zipperformats.ExtractMultipleFiles) *errorwrapper.Wrapper {
	zip := archiver.Zip{
		OverwriteExisting:      extractFiles.Overwrite.IsForceWrite,
		MkdirAll:               extractFiles.RawConfig.IsMkdirAll,
		SelectiveCompression:   extractFiles.RawConfig.IsSelectiveCompression,
		ImplicitTopLevelFolder: extractFiles.RawConfig.IsImplicitTopLevelFolder,
		StripComponents:        extractFiles.RawConfig.StripComponents,
		ContinueOnError:        extractFiles.RawConfig.IsContinueOnError,
	}

	for _, file := range extractFiles.PathConfig.SourcePaths {
		err := zip.Extract(
			extractFiles.PathConfig.SourcePath,
			file,
			pathjoin.JoinNormalized(
				extractFiles.PathConfig.Destination.PrefixDir,
				extractFiles.PathConfig.Destination.OutputDir,
			),
		)

		if err != nil {
			return deferrwrapper.ArchiveFilesExtract.
				ConcatNewMessage(
					"ExtractMultipleFiles -> extraction of " + file + " failed.\n" +
						extractFiles.String(),
				)
		}
	}

	return errnew.EmptyPtr
}

func tarExtractMultipleFiles(extractFiles *zipperformats.ExtractMultipleFiles) *errorwrapper.Wrapper {
	tar := archiver.Tar{
		OverwriteExisting:      extractFiles.Overwrite.IsForceWrite,
		MkdirAll:               extractFiles.RawConfig.IsMkdirAll,
		ImplicitTopLevelFolder: extractFiles.RawConfig.IsImplicitTopLevelFolder,
		StripComponents:        extractFiles.RawConfig.StripComponents,
		ContinueOnError:        extractFiles.RawConfig.IsContinueOnError,
	}

	for _, file := range extractFiles.PathConfig.SourcePaths {
		err := tar.Extract(
			extractFiles.PathConfig.SourcePath,
			file,
			pathjoin.JoinNormalized(
				extractFiles.PathConfig.Destination.PrefixDir,
				extractFiles.PathConfig.Destination.OutputDir,
			),
		)

		if err != nil {
			return deferrwrapper.ArchiveFilesExtract.
				ConcatNewMessage(
					"ExtractMultipleFiles -> extraction of " + file + " failed.\n" +
						extractFiles.String(),
				)
		}
	}

	return errnew.EmptyPtr
}

func tarGZExtractMultipleFiles(extractFiles *zipperformats.ExtractMultipleFiles) *errorwrapper.Wrapper {
	tarGZ := archiver.TarGz{
		SingleThreaded: extractFiles.RawConfig.IsSingleThreadedCompress,
	}

	for _, file := range extractFiles.PathConfig.SourcePaths {
		err := tarGZ.Extract(
			extractFiles.PathConfig.SourcePath,
			file,
			pathjoin.JoinNormalized(
				extractFiles.PathConfig.Destination.PrefixDir,
				extractFiles.PathConfig.Destination.OutputDir,
			),
		)

		if err != nil {
			return deferrwrapper.ArchiveFilesExtract.
				ConcatNewMessage(
					"ExtractMultipleFiles -> extraction of " + file + " failed.\n" +
						extractFiles.String(),
				)
		}
	}

	return errnew.EmptyPtr
}

func tarXZExtractMultipleFiles(extractFiles *zipperformats.ExtractMultipleFiles) *errorwrapper.Wrapper {
	tarXZ := archiver.TarXz{}

	for _, file := range extractFiles.PathConfig.SourcePaths {
		err := tarXZ.Extract(
			extractFiles.PathConfig.SourcePath,
			file,
			pathjoin.JoinNormalized(
				extractFiles.PathConfig.Destination.PrefixDir,
				extractFiles.PathConfig.Destination.OutputDir,
			),
		)

		if err != nil {
			return deferrwrapper.ArchiveFilesExtract.
				ConcatNewMessage(
					"ExtractMultipleFiles -> extraction of " + file + " failed.\n" +
						extractFiles.String(),
				)
		}
	}

	return errnew.EmptyPtr
}

func tarBz2ExtractMultipleFiles(extractFiles *zipperformats.ExtractMultipleFiles) *errorwrapper.Wrapper {
	tarBz2 := archiver.TarBz2{}

	for _, file := range extractFiles.PathConfig.SourcePaths {
		err := tarBz2.Extract(
			extractFiles.PathConfig.SourcePath,
			file,
			pathjoin.JoinNormalized(
				extractFiles.PathConfig.Destination.PrefixDir,
				extractFiles.PathConfig.Destination.OutputDir,
			),
		)

		if err != nil {
			return deferrwrapper.ArchiveFilesExtract.
				ConcatNewMessage(
					"ExtractMultipleFiles -> extraction of " + file + " failed.\n" +
						extractFiles.String(),
				)
		}
	}

	return errnew.EmptyPtr
}
