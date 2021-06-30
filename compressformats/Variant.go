package compressformats

import (
	"gitlab.com/evatix-go/core/coredata/corejson"
	"gitlab.com/evatix-go/core/coreinterface"
)

type Variant byte

const (
	Zip Variant = iota
	Tar
	TarGZ
	TarXZ
	TarBz2
)

var ranges = [...]string{
	Zip:    "Zip",
	Tar:    "Tar",
	TarGZ:  "TarGZ",
	TarXZ:  "TarXZ",
	TarBz2: "TarBz2",
}

var rangesMap = map[string]Variant{
	"Zip":    Zip,
	"Tar":    Tar,
	"TarGZ":  TarGZ,
	"TarXZ":  TarXZ,
	"TarBz2": TarBz2,
}

func (v Variant) Value() byte {
	return byte(v)
}

func (v Variant) String() string {
	return ranges[v]
}

func (v Variant) IsZip() bool {
	return v == Zip
}

func (v Variant) IsTar() bool {
	return v == Tar
}

func (v Variant) IsTarGZ() bool {
	return v == TarGZ
}

func (v Variant) IsTarXZ() bool {
	return v == TarXZ
}

func (v Variant) IsTarBz2() bool {
	return v == TarBz2
}

func Min() Variant {
	return Zip
}

func Max() Variant {
	return TarBz2
}

func (v Variant) Name() string {
	return BasicEnumImpl.ToEnumString(v.Value())
}

func (v Variant) ToNumberString() string {
	return BasicEnumImpl.ToNumberString(v.Value())
}

func (v Variant) AsBasicEnumContractsBinder() coreinterface.BasicEnumContractsBinder {
	return &v
}

func (v Variant) UnmarshallEnumToValue(jsonUnmarshallingValue []byte) (byte, error) {
	return BasicEnumImpl.UnmarshallEnumToValue(jsonUnmarshallingValue)
}

func (v Variant) MaxByte() byte {
	return BasicEnumImpl.Max()
}

func (v Variant) MinByte() byte {
	return BasicEnumImpl.Min()
}

func (v Variant) ValueByte() byte {
	return v.Value()
}

func (v Variant) RangesByte() []byte {
	return v.RangesByte()
}

func Ranges() []string {
	return ranges[:]
}

func (v *Variant) UnmarshalJSON(data []byte) error {
	val, err := BasicEnumImpl.UnmarshallEnumToValue(data)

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

func (v *Variant) AsBasicByteEnumContractsBinder() coreinterface.BasicByteEnumContractsBinder {
	return v
}
