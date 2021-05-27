package deferrwrapper

import (
	"gitlab.com/evatix-go/errorwrapper/errnew"
	"gitlab.com/evatix-go/errorwrapper/errtype"
)

var (
	NilPointer         = errnew.MessagesPtr(errtype.EmptyPointerOrNullPointer)
	ArchiveCompression = errnew.MessagesPtr(
		errtype.Execution,
		"Archive Compression Failed ",
	)
	ArchiveUncompress = errnew.MessagesPtr(
		errtype.Execution,
		"Archive Uncompress Failed ",
	)
	ArchiveFilesExtract = errnew.MessagesPtr(
		errtype.Execution,
		"Archive Files Extract Failed ",
	)
	NotSupportedFormat = errnew.MessagesPtr(
		errtype.NotSupportedOption,
		"Archive Format Not Supported",
	)
	Listing = errnew.MessagesPtr(
		errtype.ReadFailed, // need better type
		"Archive File Listing Issue",
	)
	InvalidInput = errnew.MessagesPtr(errtype.InvalidInput)
)
