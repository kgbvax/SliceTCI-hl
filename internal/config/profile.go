package config

import "strings"

// A profile is a separate set of settings, so a second SliceTCI can run
// against another radio: SliceTCI.exe -profile=Radio2. "" is the normal copy.
var profile string

// profilePortBase is the first default TCI port of a named profile, clear of
// the normal copy's 50001-50008.
const profilePortBase = 50011

// SetProfile selects the profile. Call it before Load. Only letters, digits,
// "-" and "_" are kept, at most 20, since the name goes into paths.
func SetProfile(name string) {
	name = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			return r
		}
		return -1
	}, name)
	if len(name) > 20 {
		name = name[:20]
	}
	profile = name
}

// Profile returns the current profile name.
func Profile() string { return profile }

// ProfileFromArgs finds -profile=Name or -profile Name in the command line.
func ProfileFromArgs(args []string) string {
	for i, a := range args {
		a = strings.TrimPrefix(a, "-")
		if v, ok := strings.CutPrefix(a, "-profile="); ok {
			return v
		}
		if v, ok := strings.CutPrefix(a, "profile="); ok {
			return v
		}
		if (a == "profile" || a == "-profile") && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}
