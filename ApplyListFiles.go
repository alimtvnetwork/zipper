package zipper

import (
	"github.com/mholt/archiver/v3"
	"gitlab.com/evatix-go/core/constants"
	"gitlab.com/evatix-go/core/coredata/corestr"
	"gitlab.com/evatix-go/core/errcore"
	"gitlab.com/evatix-go/errorwrapper/errdata/errstr"
	"gitlab.com/evatix-go/errorwrapper/errnew"
	"gitlab.com/evatix-go/errorwrapper/errtype"

	"gitlab.com/evatix-go/zipper/compressformats"
	"gitlab.com/evatix-go/zipper/zipperinsfmt"
)

func ApplyListFiles(listFiles *zipperinsfmt.ListFiles) *errstr.Collection {
	if listFiles.IsInvalid() {
		return &errstr.Collection{
			Collection:   nil,
			ErrorWrapper: listFiles.GetInvalidError(),
		}
	}

	switch listFiles.Options.Format {
	case compressformats.Zip:
		return zipListFiles(listFiles)
	case compressformats.Tar:
		return tarListFiles(listFiles)
	case compressformats.TarGZ:
		return tarGZListFiles(listFiles)
	case compressformats.TarXZ:
		return tarXZListFiles(listFiles)
	case compressformats.TarBz2:
		return tarBz2ListFiles(listFiles)
	default:
		msg := errcore.RangeNotMeet(
			errcore.OutOfRange.String(),
			compressformats.Min(),
			compressformats.Max(),
			compressformats.Ranges(),
		)

		return &errstr.Collection{
			Collection: nil,
			ErrorWrapper: errnew.MessagesPtr(
				errtype.NotSupportedOption, msg),
		}
	}
}

func zipListFiles(files *zipperinsfmt.ListFiles) *errstr.Collection {
	strCollection := corestr.NewCollection(constants.ArbitraryCapacity10)
	err := archiver.DefaultZip.Walk(
		files.SourcePath,
		func(f archiver.File) error {
			strCollection.Add(f.Name())
			return nil
		})

	if err != nil {
		return &errstr.Collection{
			Collection: nil,
			ErrorWrapper: errnew.MessagesPtr(
				errtype.FileAccess,
				"ApplyListFiles -> listing of zip failed.\n"+
					files.String(),
			),
		}
	}

	return &errstr.Collection{
		Collection:   strCollection,
		ErrorWrapper: errnew.EmptyPtr,
	}
}

func tarListFiles(files *zipperinsfmt.ListFiles) *errstr.Collection {
	strCollection := corestr.NewCollection(constants.ArbitraryCapacity10)
	err := archiver.DefaultTar.Walk(
		files.SourcePath,
		func(f archiver.File) error {
			strCollection.Add(f.Name())
			return nil
		})

	if err != nil {
		return &errstr.Collection{
			Collection: nil,
			ErrorWrapper: errnew.MessagesPtr(
				errtype.FileAccess,
				"ApplyListFiles -> listing of tar failed.\n"+
					files.String(),
			),
		}
	}

	return &errstr.Collection{
		Collection:   strCollection,
		ErrorWrapper: errnew.EmptyPtr,
	}
}

func tarGZListFiles(files *zipperinsfmt.ListFiles) *errstr.Collection {
	strCollection := corestr.NewCollection(constants.ArbitraryCapacity10)
	err := archiver.DefaultTarGz.Walk(
		files.SourcePath,
		func(f archiver.File) error {
			strCollection.Add(f.Name())
			return nil
		})

	if err != nil {
		return &errstr.Collection{
			Collection: nil,
			ErrorWrapper: errnew.MessagesPtr(
				errtype.FileAccess,
				"ApplyListFiles -> listing of tar.gz failed.\n"+
					files.String(),
			),
		}
	}

	return &errstr.Collection{
		Collection:   strCollection,
		ErrorWrapper: errnew.EmptyPtr,
	}
}

func tarXZListFiles(files *zipperinsfmt.ListFiles) *errstr.Collection {
	strCollection := corestr.NewCollection(constants.ArbitraryCapacity10)
	err := archiver.DefaultTarXz.Walk(
		files.SourcePath,
		func(f archiver.File) error {
			strCollection.Add(f.Name())
			return nil
		})

	if err != nil {
		return &errstr.Collection{
			Collection: nil,
			ErrorWrapper: errnew.MessagesPtr(
				errtype.FileAccess,
				"ApplyListFiles -> listing of tar.xz failed.\n"+
					files.String(),
			),
		}
	}

	return &errstr.Collection{
		Collection:   strCollection,
		ErrorWrapper: errnew.EmptyPtr,
	}
}

func tarBz2ListFiles(files *zipperinsfmt.ListFiles) *errstr.Collection {
	strCollection := corestr.NewCollection(constants.ArbitraryCapacity10)
	err := archiver.DefaultTarBz2.Walk(
		files.SourcePath,
		func(f archiver.File) error {
			strCollection.Add(f.Name())
			return nil
		})

	if err != nil {
		return &errstr.Collection{
			Collection: nil,
			ErrorWrapper: errnew.MessagesPtr(
				errtype.FileAccess,
				"ApplyListFiles -> listing of tar.bz2 failed.\n"+
					files.String(),
			),
		}
	}

	return &errstr.Collection{
		Collection:   strCollection,
		ErrorWrapper: errnew.EmptyPtr,
	}
}
