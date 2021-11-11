package deferrwrapper

import (
	"gitlab.com/evatix-go/errorwrapper/errnew"
	"gitlab.com/evatix-go/errorwrapper/errtype"
)

var (
	NilPointer         = errnew.Messages.Many(errtype.EmptyPointerOrNullPointer)
	ArchiveCompression = errnew.Messages.Many(
		errtype.Execution,
		"Archive Compression Failed ",
	)
	ArchiveDecompress = errnew.Messages.Many(
		errtype.Execution,
		"Archive Decompress Failed ",
	)
	ArchiveFilesExtract = errnew.Messages.Many(
		errtype.Execution,
		"Archive Files Extract Failed ",
	)
	NotSupportedFormat = errnew.Messages.Many(
		errtype.NotSupportedOption,
		"Archive Format Not Supported",
	)
	Listing = errnew.Messages.Many(
		errtype.ReadFailed, // need better type
		"Archive File Listing Issue",
	)
	InvalidInput = errnew.Messages.Many(errtype.InvalidInput)
)
