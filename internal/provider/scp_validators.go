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
)

var (
	scpNonBlankRe     = regexp.MustCompile(`\S`)
	scpSnapshotNameRe = regexp.MustCompile(`^[^/\\\x00-\x1F\x7F]+$`)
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
