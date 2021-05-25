package zipperformats

import (
	"encoding/json"

	"gitlab.com/evatix-go/core/constants"
	"gitlab.com/evatix-go/errorwrapper"
	"gitlab.com/evatix-go/errorwrapper/errnew"

	"gitlab.com/evatix-go/zipper/internal/deferrwrapper"
)

type UncompressWithDefaults struct {
	PathConfig *PathConfig `json:"PathConfig"`
}

func (uncompressWithDefaults *UncompressWithDefaults) String() string {
	inBytes, err := json.Marshal(uncompressWithDefaults)
	if err != nil {
		return errnew.ErrPtr(err).
			ConcatNewMessage("UncompressWithDefaults -> String -> error in Marshalling").
			String()
	}

	return string(inBytes) + constants.NewLineUnix
}

func (uncompressWithDefaults *UncompressWithDefaults) IsInvalid() bool {
	return uncompressWithDefaults == nil ||
		uncompressWithDefaults.PathConfig == nil ||
		uncompressWithDefaults.PathConfig.Destination == nil
}

func (uncompressWithDefaults *UncompressWithDefaults) IsValid() bool {
	return !uncompressWithDefaults.IsInvalid()
}

func (uncompressWithDefaults *UncompressWithDefaults) GetInvalidError() *errorwrapper.Wrapper {
	if uncompressWithDefaults == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage("UncompressWithDefaults is nil")
	}

	if uncompressWithDefaults.PathConfig == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(
				uncompressWithDefaults.String() +
					"UncompressWithDefaults.PathConfig field is nil",
			)
	}

	if uncompressWithDefaults.PathConfig.Destination == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(
				uncompressWithDefaults.String() +
					"UncompressWithDefaults.PathConfig.Destination field is nil",
			)
	}

	return errnew.EmptyPtr
}
