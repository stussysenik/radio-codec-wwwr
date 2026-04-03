package buildinfo

import "runtime"

var (
	version = "dev"
	commit  = "unknown"
	builtAt = "unknown"
	source  = "local"
)

type Info struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	BuiltAt string `json:"built_at"`
	Source  string `json:"source"`
	Runtime string `json:"runtime"`
}

func Current() Info {
	return Info{
		Version: version,
		Commit:  commit,
		BuiltAt: builtAt,
		Source:  source,
		Runtime: runtime.Version(),
	}
}
