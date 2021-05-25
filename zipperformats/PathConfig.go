package zipperformats

type PathConfig struct {
	SourcePath  string       `json:"SourcePath"`
	SourcePaths []string     `json:"SourcePaths"`
	Destination *Destination `json:"Destination"`
}
