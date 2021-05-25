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
	NotSupportedFormat = errnew.MessagesPtr(
		errtype.NotSupportedOption,
		"Archive Format Not Supported",
	)
	Listing = errnew.MessagesPtr(
		errtype.FatalError, // need better type
		"Listing Error",
	)
	InvalidInput = errnew.MessagesPtr(errtype.InvalidInput)
)
