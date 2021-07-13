package compresslevels

import (
	"compress/flate"

	"gitlab.com/evatix-go/core/coredata/corejson"
	"gitlab.com/evatix-go/core/coreinterface"
)

type Variant int8

const (
	Default Variant = iota
	Best
	Fast
	NoCompression
)

var ranges = [...]int8{
	Default:       -1,
	Best:          9,
	Fast:          1,
	NoCompression: 0,
}

var rangesMap = map[int8]Variant{
	-1: Default,
	9:  Best,
	1:  Fast,
	0:  NoCompression,
}

var stringRanges = [...]string{
	Default:       "Default",
	Best:          "Best",
	Fast:          "Fast",
	NoCompression: "NoCompression",
}

var stringRangesMap = map[string]Variant{
	"Default":       Default,
	"Best":          Best,
	"Fast":          Fast,
	"NoCompression": NoCompression,
}

var flateRanges = [...]int8{
	Default:       flate.DefaultCompression,
	Best:          flate.BestCompression,
	Fast:          flate.BestSpeed,
	NoCompression: flate.NoCompression,
}

var flateRangesMap = map[int8]Variant{
	flate.DefaultCompression: Default,
	flate.BestCompression:    Best,
	flate.BestSpeed:          Fast,
	flate.NoCompression:      NoCompression,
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
	return int(ranges[v])
}

func (v Variant) ValueInt8() int8 {
	return v.Value()
}

func (v Variant) RangesInt8() []int8 {
	return BasicEnumImpl.Ranges()
}

func (v Variant) ToEnumString(input int8) string {
	return BasicEnumImpl.ToEnumString(input)
}

func (v Variant) ToInt8EnumString(input int8) string {
	return BasicEnumImpl.ToNumberString(input)
}

func (v *Variant) AsBasicInt8EnumContractsDelegateBinder() coreinterface.BasicInt8EnumContractsDelegateBinder {
	return v
}

func (v Variant) Name() string {
	return BasicEnumImpl.ToEnumString(v.Value())
}

func (v Variant) ToNumberString() string {
	return BasicEnumImpl.ToNumberString(v.Value())
}

func (v *Variant) AsBasicEnumContractsBinder() coreinterface.BasicEnumContractsBinder {
	return v
}


func (v Variant) UnmarshallEnumToValueInt8(jsonUnmarshallingValue []byte) (int8, error) {
	return BasicEnumImpl.UnmarshallToValue(
		true,
		jsonUnmarshallingValue)
}

func (v Variant) UnmarshallEnumToValue(jsonUnmarshallingValue []byte) (int8, error) {
	return  BasicEnumImpl.UnmarshallToValue(
		true,
		jsonUnmarshallingValue)
}

func (v Variant) MaxInt8() int8 {
	return BasicEnumImpl.Max()
}

func (v Variant) MinInt8() int8 {
	return BasicEnumImpl.Min()
}

func (v *Variant) UnmarshalJSON(data []byte) error {
	val, err := v.UnmarshallEnumToValue(data)

	if err == nil {
		*v = Variant(val)
	}

	return err
}

func (v *Variant) MarshalJSON() ([]byte, error) {
	return BasicEnumImpl.ToEnumJsonBytes(v.Value()), nil
}

func (v *Variant) AsJsonMarshaller() corejson.JsonMarshaller {
	return v
}

func (v *Variant) AsBasicByteEnumContractsBinder() coreinterface.BasicInt8EnumContractsDelegateBinder {
	return v
}
