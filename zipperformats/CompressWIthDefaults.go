package zipperformats

import (
	"encoding/json"

	"gitlab.com/evatix-go/core/constants"
	"gitlab.com/evatix-go/errorwrapper"
	"gitlab.com/evatix-go/errorwrapper/errnew"

	"gitlab.com/evatix-go/zipper/internal/deferrwrapper"
)

type CompressWithDefaults struct {
	PathConfig *PathConfig `json:"PathConfig"`
}

func (compressWithDefaults *CompressWithDefaults) String() string {
	inBytes, err := json.Marshal(compressWithDefaults)
	if err != nil {
		return errnew.ErrPtr(err).
			ConcatNewMessage("CompressWithDefaults -> String -> error in Marshalling").
			String()
	}

	return string(inBytes) + constants.NewLineUnix
}

func (compressWithDefaults *CompressWithDefaults) IsInvalid() bool {
	return compressWithDefaults == nil ||
		compressWithDefaults.PathConfig == nil ||
		compressWithDefaults.PathConfig.Destination == nil
}

func (compressWithDefaults *CompressWithDefaults) IsValid() bool {
	return !compressWithDefaults.IsInvalid()
}

func (compressWithDefaults *CompressWithDefaults) GetInvalidError() *errorwrapper.Wrapper {
	if compressWithDefaults == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage("CompressWithDefaults is nil")
	}

	if compressWithDefaults.PathConfig == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(
				compressWithDefaults.String() +
					"CompressWithDefaults.PathConfig field is nil",
			)
	}

	if compressWithDefaults.PathConfig.Destination == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(
				compressWithDefaults.String() +
					"CompressWithDefaults.PathConfig.Destination field is nil",
			)
	}

	return errnew.EmptyPtr
}
