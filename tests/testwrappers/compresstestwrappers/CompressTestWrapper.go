package compresstestwrappers

import (
	"gitlab.com/evatix-go/zipper/zipperformats"
)

type CompressTestWrapper struct {
	ExpectedData *[]string                  `json:"ExpectedData"`
	InputData    *[]*zipperformats.Compress `json:"InputData"`
	PackageName  string                     `json:"PackageName"`
	MethodName   string                     `json:"MethodName"`
	CaseHeader   string                     `json:"CaseHeader"`
}
