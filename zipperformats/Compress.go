package zipperformats

import (
	"encoding/json"

	"gitlab.com/evatix-go/core/constants"
	"gitlab.com/evatix-go/errorwrapper"
	"gitlab.com/evatix-go/errorwrapper/errnew"

	"gitlab.com/evatix-go/zipper/internal/deferrwrapper"
)

type Compress struct {
	PathConfig *PathConfig `json:"PathConfig"`
	Options    *Options    `json:"Options"`
	Overwrite  *Overwrite  `json:"Overwrite"`
	RawConfig  *RawConfig  `json:"RawConfig"`
}

func (compress *Compress) String() string {
	inBytes, err := json.Marshal(compress)
	if err != nil {
		return errnew.ErrPtr(err).
			ConcatNewMessage("Compress -> String -> error in Marshalling").
			String()
	}

	return string(inBytes) + constants.NewLineUnix
}

func (compress *Compress) IsInvalid() bool {
	return compress == nil || compress.PathConfig == nil ||
		compress.PathConfig.Destination == nil ||
		compress.Options == nil || compress.RawConfig == nil
}

func (compress *Compress) IsValid() bool {
	return !compress.IsInvalid()
}

func (compress *Compress) GetInvalidError() *errorwrapper.Wrapper {
	if compress == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage("Compress is nil")
	}

	if compress.PathConfig == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(compress.String() + "Compress.PathConfig field is nil")
	}

	if compress.PathConfig.Destination == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(compress.String() + "Compress.PathConfig.Destination field is nil")
	}

	if compress.Options == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(compress.String() + "Compress.Options field is nil")
	}

	if compress.RawConfig == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(compress.String() + "Compress.RawConfig field is nil")
	}

	return errnew.EmptyPtr
}
