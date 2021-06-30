package compresslevels

import "gitlab.com/evatix-go/core/coreimpl/enumimpl"

var (
	BasicEnumImpl = enumimpl.NewBasicInt8UsingIndexedSlice(
		stringRanges[:])
)
