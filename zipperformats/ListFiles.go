package zipperformats

import (
	"encoding/json"

	"gitlab.com/evatix-go/core/constants"
	"gitlab.com/evatix-go/errorwrapper"
	"gitlab.com/evatix-go/errorwrapper/errnew"

	"gitlab.com/evatix-go/zipper/internal/deferrwrapper"
)

type ListFiles struct {
	PathConfig *PathConfig `json:"PathConfig"`
	Options    *Options    `json:"Options"`
}

func (listFiles *ListFiles) String() string {
	inBytes, err := json.Marshal(listFiles)
	if err != nil {
		return errnew.ErrPtr(err).
			ConcatNewMessage("ListFiles -> String -> error in Marshalling").
			String()
	}

	return string(inBytes) + constants.NewLineUnix
}

func (listFiles *ListFiles) IsInvalid() bool {
	return listFiles == nil ||
		listFiles.PathConfig == nil ||
		listFiles.Options == nil
}

func (listFiles *ListFiles) IsValid() bool {
	return !listFiles.IsInvalid()
}

func (listFiles *ListFiles) GetInvalidError() *errorwrapper.Wrapper {
	if listFiles == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage("listFiles is nil")
	}

	if listFiles.PathConfig == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(listFiles.String() + "listFiles.PathConfig field is nil")
	}

	if listFiles.Options == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(listFiles.String() + "listFiles.Options field is nil")
	}

	return errnew.EmptyPtr
}
