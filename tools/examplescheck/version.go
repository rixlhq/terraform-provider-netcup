package main

import (
	"fmt"
	"strconv"
	"strings"
)

type version [3]int

// parseVersion reads "1.2.3", "1.2" or "1.2.3-beta1".
func parseVersion(text string) (version, error) {
	var v version
	core, _, _ := strings.Cut(text, "-")
	parts := strings.Split(core, ".")
	if len(parts) > len(v) {
		return version{}, fmt.Errorf("invalid version %q", text)
	}
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil {
			return version{}, fmt.Errorf("invalid version %q: %w", text, err)
		}
		v[i] = n
	}
	return v, nil
}

func (v version) less(other version) bool {
	for i := range v {
		if v[i] != other[i] {
			return v[i] < other[i]
		}
	}
	return false
}

func (v version) String() string {
	return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2])
}

// queryVersion is the first Terraform version with list blocks.
var queryVersion = version{1, 14}

func hasQuery(sources map[string]string) bool {
	for name := range sources {
		if strings.HasSuffix(name, queryExt) {
			return true
		}
	}
	return false
}

// minimumVersion returns the highest lower bound of the required_version
// constraints in sources, and at least queryVersion when they have list blocks.
func minimumVersion(sources map[string]string) (version, bool) {
	var minimum version
	found := hasQuery(sources)
	if found {
		minimum = queryVersion
	}
	for _, content := range sources {
		for _, text := range captures(requiredVersionRe, content) {
			v, err := parseVersion(text)
			if err != nil {
				continue // terraform validate reports the malformed constraint.
			}
			if !found || minimum.less(v) {
				minimum, found = v, true
			}
		}
	}
	return minimum, found
}
