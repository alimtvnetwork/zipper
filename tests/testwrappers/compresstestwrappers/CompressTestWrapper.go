package compresstestwrappers

import (
	"gitlab.com/evatix-go/zipper/zipperformats"
)

// Reference : https://gitlab.com/evatix-go/strhelper/-/blob/draft/develop/tests/testwrappers/linestestwrappers/CompareWrapper.go
type CompressTestWrapper struct {
	ExpectedData *[]string                  `json:"ExpectedData"`
	InputData    *[]*zipperformats.Compress `json:"InputData"`
	PackageName  string                     `json:"PackageName"`
	MethodName   string                     `json:"MethodName"`
	CaseHeader   string                     `json:"CaseHeader"`
}
