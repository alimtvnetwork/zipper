package zipperformats

import (
	"encoding/json"

	"gitlab.com/evatix-go/core/constants"
	"gitlab.com/evatix-go/errorwrapper"
	"gitlab.com/evatix-go/errorwrapper/errnew"

	"gitlab.com/evatix-go/zipper/internal/deferrwrapper"
)

type ExtractMultipleFiles struct {
	PathConfig *PathConfig `json:"PathConfig"`
	Options    *Options    `json:"Options"`
	IsClearDir bool        `json:"IsClearDir"`
	Overwrite  *Overwrite  `json:"Overwrite"`
	RawConfig  *RawConfig  `json:"RawConfig"`
}

func (extractMultipleFiles *ExtractMultipleFiles) String() string {
	inBytes, err := json.Marshal(extractMultipleFiles)
	if err != nil {
		return errnew.ErrPtr(err).
			ConcatNewMessage("ExtractMultipleFiles -> String -> error in Marshalling").
			String()
	}

	return string(inBytes) + constants.NewLineUnix
}

func (extractMultipleFiles *ExtractMultipleFiles) IsInvalid() bool {
	return extractMultipleFiles == nil || extractMultipleFiles.PathConfig == nil ||
		extractMultipleFiles.PathConfig.Destination == nil ||
		extractMultipleFiles.Options == nil || extractMultipleFiles.RawConfig == nil
}

func (extractMultipleFiles *ExtractMultipleFiles) IsValid() bool {
	return !extractMultipleFiles.IsInvalid()
}

func (extractMultipleFiles *ExtractMultipleFiles) GetInvalidError() *errorwrapper.Wrapper {
	if extractMultipleFiles == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage("ExtractMultipleFiles is nil")
	}

	if extractMultipleFiles.PathConfig == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(
				extractMultipleFiles.String() +
					"ExtractMultipleFiles.PathConfig field is nil",
			)
	}

	if extractMultipleFiles.PathConfig.Destination == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(
				extractMultipleFiles.String() +
					"ExtractMultipleFiles.PathConfig.Destination field is nil",
			)
	}

	if extractMultipleFiles.Options == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(
				extractMultipleFiles.String() +
					"ExtractMultipleFiles.Options field is nil",
			)
	}

	if extractMultipleFiles.RawConfig == nil {
		return deferrwrapper.InvalidInput.
			ConcatNewMessage(
				extractMultipleFiles.String() +
					"ExtractMultipleFiles.RawConfig field is nil",
			)
	}

	return errnew.EmptyPtr
}
