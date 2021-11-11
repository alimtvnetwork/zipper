package zipperinsfmt

import (
	"encoding/json"

	"gitlab.com/evatix-go/core/constants"
	"gitlab.com/evatix-go/errorwrapper"
	"gitlab.com/evatix-go/errorwrapper/errnew"
	"gitlab.com/evatix-go/errorwrapper/errtype"
)

type ExtractMultipleFiles struct {
	SourcePaths []string     `json:"SourcePaths,omitempty"`
	SourcePath  string       `json:"SourcePath,omitempty"`
	Destination *Destination `json:"Destination,omitempty"`
	Options     *Options     `json:"Options"`
	IsClearDir  bool         `json:"IsClearDir"`
	Overwrite   *Overwrite   `json:"Overwrite"`
	RawConfig   *RawConfig   `json:"RawConfig"`
}

func (extractMultipleFiles *ExtractMultipleFiles) String() string {
	inBytes, err := json.Marshal(extractMultipleFiles)
	if err != nil {
		return errnew.ErrorWithMessagesPtr(
			errtype.Marshalling,
			err,
			"ExtractMultipleFiles -> String -> error in Marshalling").String()
	}

	return string(inBytes) + constants.NewLineUnix
}

func (extractMultipleFiles *ExtractMultipleFiles) IsInvalid() bool {
	return extractMultipleFiles == nil ||
		extractMultipleFiles.Destination == nil ||
		extractMultipleFiles.Options == nil || extractMultipleFiles.RawConfig == nil
}

func (extractMultipleFiles *ExtractMultipleFiles) IsValid() bool {
	return !extractMultipleFiles.IsInvalid()
}

func (extractMultipleFiles *ExtractMultipleFiles) GetInvalidError() *errorwrapper.Wrapper {
	if extractMultipleFiles == nil {
		return errnew.Messages.Many(
			errtype.EmptyPointerOrNullPointer, "ExtractMultipleFiles is nil")
	}

	if extractMultipleFiles.Destination == nil {
		return errnew.Messages.Many(
			errtype.EmptyPointerOrNullPointer, "ExtractMultipleFiles.Destination is nil")
	}

	if extractMultipleFiles.Options == nil {
		return errnew.Messages.Many(
			errtype.EmptyPointerOrNullPointer, "ExtractMultipleFiles.Options is nil")
	}

	if extractMultipleFiles.RawConfig == nil {
		return errnew.Messages.Many(
			errtype.EmptyPointerOrNullPointer, "ExtractMultipleFiles.RawConfig is nil")
	}

	return errnew.EmptyPtr
}
