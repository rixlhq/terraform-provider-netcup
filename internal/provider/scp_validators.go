package provider

import (
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

const (
	scpMaxStringLen = 255
	scpMaxSSHKeyLen = 4096
	scpNonBlankMsg  = "must contain at least one non-whitespace character"
	scpSnapshotMsg  = "must not be empty or contain '/', '\\', or control characters"
	scpPortNum      = `(?:[0-9]|[1-9][0-9]{1,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-5])`
	scpPortItem     = scpPortNum + `(?:-` + scpPortNum + `)?`
	scpPortRangeMsg = "must be a port (0-65535), port range (e.g. 1024-65535), or comma-separated list thereof"
)

var (
	scpNonBlankRe     = regexp.MustCompile(`\S`)
	scpSnapshotNameRe = regexp.MustCompile(`^[^/\\\x00-\x1F\x7F]+$`)
	// scpPortRangeRe extends the OpenAPI FirewallRule port/range pattern to also
	// allow comma-separated ports or ranges, which the live SCP API accepts and
	// returns (see issue #52).
	scpPortRangeRe = regexp.MustCompile(`^` + scpPortItem + `(?:,` + scpPortItem + `)*$`)
)

func scpMaxLenValidator() validator.String {
	return stringvalidator.UTF8LengthAtMost(scpMaxStringLen)
}

func scpNonBlankValidators(maxLen int) []validator.String {
	return []validator.String{
		stringvalidator.UTF8LengthAtMost(maxLen),
		stringvalidator.RegexMatches(scpNonBlankRe, scpNonBlankMsg),
	}
}

func scpSnapshotNameValidators() []validator.String {
	return []validator.String{
		stringvalidator.UTF8LengthAtMost(scpMaxStringLen),
		stringvalidator.NoneOf(".", ".."),
		stringvalidator.RegexMatches(scpSnapshotNameRe, scpSnapshotMsg),
	}
}

func scpPortRangeValidator() validator.String {
	return stringvalidator.RegexMatches(scpPortRangeRe, scpPortRangeMsg)
}
