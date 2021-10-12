package zipper

import (
	"os"

	"github.com/mholt/archiver/v3"
	"gitlab.com/evatix-go/core/errcore"
	"gitlab.com/evatix-go/errorwrapper"
	"gitlab.com/evatix-go/errorwrapper/errnew"
	"gitlab.com/evatix-go/errorwrapper/errtype"
	"gitlab.com/evatix-go/pathhelper/pathjoin"

	"gitlab.com/evatix-go/zipper/compressformats"
	"gitlab.com/evatix-go/zipper/zipperinsfmt"
)

func ApplyDecompress(decompress *zipperinsfmt.Decompress) *errorwrapper.Wrapper {
	if decompress.IsInvalid() {
		return decompress.GetInvalidError()
	}

	if decompress.IsClearDir {
		err := os.RemoveAll(
			pathjoin.JoinNormalized(
				decompress.Destination.PrefixDir,
				decompress.Destination.OutputDir,
			),
		)

		if err != nil {
			return errnew.ErrPtr(err)
		}
	}

	switch decompress.Options.Format {
	case compressformats.Zip:
		return zipDecompress(decompress)
	case compressformats.Tar:
		return tarDecompress(decompress)
	case compressformats.TarGZ:
		return tarGZDecompress(decompress)
	case compressformats.TarXZ:
		return tarXZDecompress(decompress)
	case compressformats.TarBz2:
		return tarBz2Decompress(decompress)
	default:
		msg := errcore.RangeNotMeet(
			errcore.OutOfRange.String(),
			compressformats.Min(),
			compressformats.Max(),
			compressformats.Ranges(),
		)

		return errnew.MessagesPtr(
			errtype.NotSupportedOption, msg)
	}
}

func zipDecompress(decompress *zipperinsfmt.Decompress) *errorwrapper.Wrapper {
	zip := archiver.Zip{
		OverwriteExisting:      decompress.Overwrite.IsForceWrite,
		MkdirAll:               decompress.RawConfig.IsMkdirAll,
		SelectiveCompression:   decompress.RawConfig.IsSelectiveCompression,
		ImplicitTopLevelFolder: decompress.RawConfig.IsImplicitTopLevelFolder,
		StripComponents:        decompress.RawConfig.StripComponents,
		ContinueOnError:        decompress.RawConfig.IsContinueOnError,
	}

	err := zip.Unarchive(
		decompress.SourcePath,
		pathjoin.JoinNormalized(
			decompress.Destination.PrefixDir,
			decompress.Destination.OutputDir,
		),
	)

	if err != nil {
		return errnew.MessagesPtr(
			errtype.DecompressingFailed,
			"ApplyDecompress -> decompress of zip failed\n"+decompress.String(),
		)
	}

	return errnew.EmptyPtr
}

func tarDecompress(decompress *zipperinsfmt.Decompress) *errorwrapper.Wrapper {
	tar := &archiver.Tar{
		OverwriteExisting:      decompress.Overwrite.IsForceWrite,
		MkdirAll:               decompress.RawConfig.IsMkdirAll,
		ImplicitTopLevelFolder: decompress.RawConfig.IsImplicitTopLevelFolder,
		StripComponents:        decompress.RawConfig.StripComponents,
		ContinueOnError:        decompress.RawConfig.IsContinueOnError,
	}

	err := tar.Unarchive(
		decompress.SourcePath,
		pathjoin.JoinNormalized(
			decompress.Destination.PrefixDir,
			decompress.Destination.OutputDir,
		),
	)

	if err != nil {
		return errnew.MessagesPtr(
			errtype.DecompressingFailed,
			"ApplyDecompress -> decompress of tar failed\n"+decompress.String(),
		)
	}

	return errnew.EmptyPtr
}

func tarGZDecompress(decompress *zipperinsfmt.Decompress) *errorwrapper.Wrapper {
	tar := archiver.NewTar()
	tarGZ := archiver.TarGz{
		Tar:            tar,
		SingleThreaded: decompress.RawConfig.IsSingleThreadedCompress,
	}

	err := tarGZ.Unarchive(
		decompress.SourcePath,
		pathjoin.JoinNormalized(
			decompress.Destination.PrefixDir,
			decompress.Destination.OutputDir,
		),
	)

	if err != nil {
		return errnew.MessagesPtr(
			errtype.DecompressingFailed,
			"ApplyDecompress -> decompress of tar.gz failed\n"+decompress.String(),
		)
	}

	return errnew.EmptyPtr
}

func tarXZDecompress(decompress *zipperinsfmt.Decompress) *errorwrapper.Wrapper {
	tarXZ := archiver.NewTarXz()

	err := tarXZ.Unarchive(
		decompress.SourcePath,
		pathjoin.JoinNormalized(
			decompress.Destination.PrefixDir,
			decompress.Destination.OutputDir,
		),
	)

	if err != nil {
		return errnew.MessagesPtr(
			errtype.DecompressingFailed,
			"ApplyDecompress -> decompress of tar.xz failed\n"+decompress.String(),
		)
	}

	return errnew.EmptyPtr
}

func tarBz2Decompress(decompress *zipperinsfmt.Decompress) *errorwrapper.Wrapper {
	tar := archiver.NewTar()
	tarBz2 := &archiver.TarBz2{
		Tar: tar,
	}

	err := tarBz2.Unarchive(
		decompress.SourcePath,
		pathjoin.JoinNormalized(
			decompress.Destination.PrefixDir,
			decompress.Destination.OutputDir,
		),
	)

	if err != nil {
		return errnew.MessagesPtr(
			errtype.DecompressingFailed,
			"ApplyDecompress -> decompress of tar.bz2 failed\n"+decompress.String(),
		)
	}

	return errnew.EmptyPtr
}
