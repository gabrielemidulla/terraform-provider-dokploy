package provider

import "github.com/hashicorp/terraform-plugin-framework/types"

// stringOrNull maps an empty API string to null. The Dokploy API returns ""
// for optional fields that were never set; storing that for an attribute the
// config leaves out makes Terraform fail with "inconsistent result after
// apply".
func stringOrNull(s string) types.String {
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(s)
}
