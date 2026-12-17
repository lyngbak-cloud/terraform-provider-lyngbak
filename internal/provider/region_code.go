package provider

import (
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// The API also accepts a short code such as "eu" but always answers with the
// long one, which Terraform would read as a changed, replaceable resource.
func longRegionCode() validator.String {
	return stringvalidator.RegexMatches(regexp.MustCompile(`^[a-z]+-[a-z]+-[0-9]+$`), "must be the long region code, such as eu-east-1")
}
