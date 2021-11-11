package zipperinsfmt

import (
	"encoding/json"

	"gitlab.com/evatix-go/core/constants"
	"gitlab.com/evatix-go/errorwrapper"
	"gitlab.com/evatix-go/errorwrapper/errnew"
	"gitlab.com/evatix-go/errorwrapper/errtype"
)

type CompressWithDefaults struct {
	SourcePaths []string     `json:"SourcePaths,omitempty"`
	Destination *Destination `json:"Destination,omitempty"`
}

func (compressWithDefaults *CompressWithDefaults) String() string {
	inBytes, err := json.Marshal(compressWithDefaults)
	if err != nil {
		return errnew.ErrorWithMessagesPtr(
			errtype.Marshalling,
			err,
			"CompressWithDefaults -> String -> error in Marshalling").String()
	}

	return string(inBytes) + constants.NewLineUnix
}

func (compressWithDefaults *CompressWithDefaults) IsInvalid() bool {
	return compressWithDefaults == nil ||
		compressWithDefaults.Destination == nil
}

func (compressWithDefaults *CompressWithDefaults) IsValid() bool {
	return !compressWithDefaults.IsInvalid()
}

func (compressWithDefaults *CompressWithDefaults) GetInvalidError() *errorwrapper.Wrapper {
	if compressWithDefaults == nil {
		return errnew.Messages.Many(
			errtype.EmptyPointerOrNullPointer, "CompressWithDefaults is nil")
	}

	if compressWithDefaults.Destination == nil {
		return errnew.Messages.Many(
			errtype.EmptyPointerOrNullPointer, "CompressWithDefaults.Destination is nil")
	}

	return errnew.EmptyPtr
}
