package zipper

import (
	"github.com/mholt/archiver/v3"
	"gitlab.com/evatix-go/core/constants"
	"gitlab.com/evatix-go/core/coredata/corestr"
	"gitlab.com/evatix-go/core/msgtype"
	"gitlab.com/evatix-go/errorwrapper/errdata/errstr"
	"gitlab.com/evatix-go/errorwrapper/errnew"

	"gitlab.com/evatix-go/zipper/compressformats"
	"gitlab.com/evatix-go/zipper/internal/deferrwrapper"
	"gitlab.com/evatix-go/zipper/zipperformats"
)

func ListFiles(listFiles *zipperformats.ListFiles) *errstr.Collection {
	if listFiles.IsInvalid() {
		return &errstr.Collection{
			Collection:   nil,
			ErrorWrapper: listFiles.GetInvalidError(),
		}
	}

	switch listFiles.Options.Format {
	case compressformats.Zip.String():
		return zipListFiles(listFiles)
	case compressformats.Tar.String():
		return tarListFiles(listFiles)
	case compressformats.TarGZ.String():
		return tarGZListFiles(listFiles)
	case compressformats.TarXZ.String():
		return tarXZListFiles(listFiles)
	case compressformats.TarBz2.String():
		return tarBz2ListFiles(listFiles)
	default:
		msg := msgtype.RangeNotMeet(
			msgtype.OutOfRange.String(),
			compressformats.Min(),
			compressformats.Max(),
			compressformats.Ranges(),
		)

		return &errstr.Collection{
			Collection: nil,
			ErrorWrapper: deferrwrapper.NotSupportedFormat.
				ConcatNewMessage(msg),
		}
	}
}

func zipListFiles(files *zipperformats.ListFiles) *errstr.Collection {
	strCollection := corestr.NewCollection(constants.ArbitraryCapacity10)
	err := archiver.DefaultZip.Walk(
		files.PathConfig.SourcePath,
		func(f archiver.File) error {
			strCollection.Add(f.Name())
			return nil
		})

	if err != nil {
		return &errstr.Collection{
			Collection: nil,
			ErrorWrapper: deferrwrapper.Listing.
				ConcatNewMessage(
					"ListFiles -> listing of zip failed.\n" +
						files.String(),
				),
		}
	}

	return &errstr.Collection{
		Collection:   strCollection,
		ErrorWrapper: errnew.EmptyPtr,
	}
}

func tarListFiles(files *zipperformats.ListFiles) *errstr.Collection {
	strCollection := corestr.NewCollection(constants.ArbitraryCapacity10)
	err := archiver.DefaultTar.Walk(
		files.PathConfig.SourcePath,
		func(f archiver.File) error {
			strCollection.Add(f.Name())
			return nil
		})

	if err != nil {
		return &errstr.Collection{
			Collection: nil,
			ErrorWrapper: deferrwrapper.Listing.
				ConcatNewMessage(
					"ListFiles -> listing of tar failed.\n" +
						files.String(),
				),
		}
	}

	return &errstr.Collection{
		Collection:   strCollection,
		ErrorWrapper: errnew.EmptyPtr,
	}
}

func tarGZListFiles(files *zipperformats.ListFiles) *errstr.Collection {
	strCollection := corestr.NewCollection(constants.ArbitraryCapacity10)
	err := archiver.DefaultTarGz.Walk(
		files.PathConfig.SourcePath,
		func(f archiver.File) error {
			strCollection.Add(f.Name())
			return nil
		})

	if err != nil {
		return &errstr.Collection{
			Collection: nil,
			ErrorWrapper: deferrwrapper.Listing.
				ConcatNewMessage(
					"ListFiles -> listing of tar.gz failed.\n" +
						files.String(),
				),
		}
	}

	return &errstr.Collection{
		Collection:   strCollection,
		ErrorWrapper: errnew.EmptyPtr,
	}
}

func tarXZListFiles(files *zipperformats.ListFiles) *errstr.Collection {
	strCollection := corestr.NewCollection(constants.ArbitraryCapacity10)
	err := archiver.DefaultTarXz.Walk(
		files.PathConfig.SourcePath,
		func(f archiver.File) error {
			strCollection.Add(f.Name())
			return nil
		})

	if err != nil {
		return &errstr.Collection{
			Collection: nil,
			ErrorWrapper: deferrwrapper.Listing.
				ConcatNewMessage(
					"ListFiles -> listing of tar.xz failed.\n" +
						files.String(),
				),
		}
	}

	return &errstr.Collection{
		Collection:   strCollection,
		ErrorWrapper: errnew.EmptyPtr,
	}
}

func tarBz2ListFiles(files *zipperformats.ListFiles) *errstr.Collection {
	strCollection := corestr.NewCollection(constants.ArbitraryCapacity10)
	err := archiver.DefaultTarBz2.Walk(
		files.PathConfig.SourcePath,
		func(f archiver.File) error {
			strCollection.Add(f.Name())
			return nil
		})

	if err != nil {
		return &errstr.Collection{
			Collection: nil,
			ErrorWrapper: deferrwrapper.Listing.
				ConcatNewMessage(
					"ListFiles -> listing of tar.bz2 failed.\n" +
						files.String(),
				),
		}
	}

	return &errstr.Collection{
		Collection:   strCollection,
		ErrorWrapper: errnew.EmptyPtr,
	}
}
