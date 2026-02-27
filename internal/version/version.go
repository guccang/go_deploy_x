package version

import (
	"fmt"
	"strconv"
	"strings"
)

type Version struct {
	Major int
	Minor int
	Patch int
	Pre   string
	Build string
}

func Parse(version string) (*Version, error) {
	v := &Version{}

	parts := strings.SplitN(version, "+", 2)
	if len(parts) == 2 {
		v.Build = parts[1]
	}

	parts = strings.SplitN(parts[0], "-", 2)
	if len(parts) == 2 {
		v.Pre = parts[1]
	}

	numbers := strings.Split(parts[0], ".")
	if len(numbers) != 3 {
		return nil, fmt.Errorf("invalid version format: %s, expected MAJOR.MINOR.PATCH", version)
	}

	var err error
	if v.Major, err = strconv.Atoi(numbers[0]); err != nil {
		return nil, fmt.Errorf("invalid major version: %s", numbers[0])
	}
	if v.Minor, err = strconv.Atoi(numbers[1]); err != nil {
		return nil, fmt.Errorf("invalid minor version: %s", numbers[1])
	}
	if v.Patch, err = strconv.Atoi(numbers[2]); err != nil {
		return nil, fmt.Errorf("invalid patch version: %s", numbers[2])
	}

	return v, nil
}

func (v *Version) String() string {
	version := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.Pre != "" {
		version += "-" + v.Pre
	}
	if v.Build != "" {
		version += "+" + v.Build
	}
	return version
}

func (v *Version) IncPatch() {
	v.Patch++
	v.Pre = ""
	v.Build = ""
}

func (v *Version) IncMinor() {
	v.Minor++
	v.Patch = 0
	v.Pre = ""
	v.Build = ""
}

func (v *Version) IncMajor() {
	v.Major++
	v.Minor = 0
	v.Patch = 0
	v.Pre = ""
	v.Build = ""
}

func Increment(current string, increment string) (string, error) {
	v, err := Parse(current)
	if err != nil {
		return "", err
	}

	switch increment {
	case "patch":
		v.IncPatch()
	case "minor":
		v.IncMinor()
	case "major":
		v.IncMajor()
	default:
		return "", fmt.Errorf("invalid increment type: %s, must be patch, minor, or major", increment)
	}

	return v.String(), nil
}
