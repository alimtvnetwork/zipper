package zipperformats

import (
	"encoding/json"

	"gitlab.com/evatix-go/core/constants"
	"gitlab.com/evatix-go/errorwrapper"
	"gitlab.com/evatix-go/errorwrapper/errnew"

	"gitlab.com/evatix-go/zipper/internal/deferrwrapper"
)

type Uncompress struct {
	PathConfig *PathConfig `json:"PathConfig"`
	IsClearDir bool        `json:"IsClearDir"`
	Options    *Options    `json:"Options"`
	Overwrite  *Overwrite  `json:"Overwrite"`
	RawConfig  *RawConfig  `json:"RawConfig"`
}

func (uncompress *Uncompress) String() string {
	inBytes, err := json.Marshal(uncompress)
	if err != nil {
		return errnew.ErrPtr(err).
			ConcatNewMessage("Uncompress -> String -> error in Marshalling").
			String()
	}

	return string(inBytes) + constants.NewLineUnix
}

func (uncompress *Uncompress) IsInvalid() bool {
	return uncompress == nil || uncompress.PathConfig == nil ||
		uncompress.PathConfig.Destination == nil ||
		uncompress.Options == nil
}

func (uncompress *Uncompress) IsValid() bool {
	return !uncompress.IsInvalid()
}

func (uncompress *Uncompress) GetInvalidError() *errorwrapper.Wrapper {
	if uncompress == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage("Uncompress is nil")
	}

	if uncompress.PathConfig == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(uncompress.String() + "Uncompress.PathConfig field is nil")
	}

	if uncompress.PathConfig.Destination == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(uncompress.String() + "Uncompress.PathConfig.Destination field is nil")
	}

	if uncompress.Options == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(uncompress.String() + "Uncompress.Options field is nil")
	}

	return errnew.EmptyPtr
}
