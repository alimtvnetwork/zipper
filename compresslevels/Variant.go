package compresslevels

import (
	"compress/flate"

	"gitlab.com/evatix-go/core/coredata/corejson"
)

type Variant int8

const (
	Best Variant = iota
	Default
	Fast
	NoCompression
)

var ranges = [...]int{
	Best:          9,
	Default:       -1,
	Fast:          1,
	NoCompression: 0,
}

var rangesMap = map[int8]Variant{
	9:  Best,
	-1: Default,
	1:  Fast,
	0:  NoCompression,
}

var stringRanges = [...]string{
	Best:          "Best",
	Default:       "Default",
	Fast:          "Fast",
	NoCompression: "NoCompression",
}

var stringRangesMap = map[string]Variant{
	"Best":          Best,
	"Default":       Default,
	"Fast":          Fast,
	"NoCompression": NoCompression,
}

var flateRanges = [...]int8{
	Best:          flate.BestCompression,
	Default:       flate.DefaultCompression,
	Fast:          flate.BestSpeed,
	NoCompression: flate.NoCompression,
}

var flateRangesMap = map[int8]Variant{
	flate.BestCompression:    Best,
	flate.DefaultCompression: Default,
	flate.BestSpeed:          Fast,
	flate.NoCompression:      NoCompression,
}

func (v Variant) Flate() int8 {
	return flateRanges[v]
}

func (v Variant) Value() int8 {
	return int8(v)
}

func (v Variant) String() string {
	return stringRanges[v]
}

func (v Variant) Int() int {
	return ranges[v]
}

func (v Variant) IsBest() bool {
	return v == Best
}

func (v Variant) IsFast() bool {
	return v == Fast
}

func (v Variant) IsDefault() bool {
	return v == Default
}

func (v Variant) IsNoCompression() bool {
	return v == NoCompression
}

func (v *Variant) UnmarshalJSON(data []byte) error {
	converted := stringRangesMap[string(data)]
	*v = converted

	return nil
}

func (v *Variant) MarshalJSON() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *Variant) AsJsonMarshaller() corejson.JsonMarshaller {
	return v
}
