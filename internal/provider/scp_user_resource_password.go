package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

const (
	attrPassword              = "password"
	attrOldPassword           = "old_password"
	attrSoapPassword          = "soap_webservice_password"
	attrPasswordWO            = "password_wo"
	attrOldPasswordWO         = "old_password_wo"
	attrPasswordWOVersion     = "password_wo_version"
	attrSoapPasswordWO        = "soap_webservice_password_wo"
	attrSoapPasswordWOVersion = "soap_webservice_password_wo_version"
)

func userPasswordAttr(description, writeOnlyAttr string) schema.StringAttribute {
	return schema.StringAttribute{
		MarkdownDescription: fmt.Sprintf("%s Stored in Terraform state; prefer `%s` on Terraform / OpenTofu >= 1.11.", description, writeOnlyAttr),
		Optional:            true,
		Sensitive:           true,
		Validators: []validator.String{
			scpMaxLenValidator(),
			stringvalidator.PreferWriteOnlyAttribute(path.MatchRoot(writeOnlyAttr)),
		},
	}
}

func userWriteOnlyPasswordAttr(description, storedAttr, requiredAttr string) schema.StringAttribute {
	return schema.StringAttribute{
		MarkdownDescription: fmt.Sprintf("%s Write-only alternative to `%s` that is never stored in Terraform state. Requires `%s` (Terraform / OpenTofu >= 1.11).", description, storedAttr, requiredAttr),
		Optional:            true,
		Sensitive:           true,
		WriteOnly:           true,
		Validators: []validator.String{
			scpMaxLenValidator(),
			stringvalidator.ConflictsWith(path.MatchRoot(storedAttr)),
			stringvalidator.AlsoRequires(path.MatchRoot(requiredAttr)),
		},
	}
}

func userPasswordVersionAttr(writeOnlyAttr string) schema.Int64Attribute {
	return schema.Int64Attribute{
		MarkdownDescription: fmt.Sprintf("Trigger version for `%[1]s`. Change this value to send `%[1]s` again.", writeOnlyAttr),
		Optional:            true,
		Validators: []validator.Int64{
			int64validator.AlsoRequires(path.MatchRoot(writeOnlyAttr)),
		},
	}
}

// amendUserPasswords adds password fields only when they are being changed.
// The update endpoint is a PUT, so including them every time would repeat the
// password change, with an outdated old password, on any unrelated update.
func amendUserPasswords(change resourceChange, body map[string]any) {
	set := func(key, attr string) {
		if value, ok := change.configString(attr); ok {
			body[key] = value
		}
	}
	if change.changed(attrPassword) {
		set("password", attrPassword)
		set("oldPassword", attrOldPassword)
	}
	if change.changed(attrPasswordWOVersion) {
		set("password", attrPasswordWO)
		set("oldPassword", attrOldPasswordWO)
	}
	if change.changed(attrSoapPassword) {
		set("soapWebservicePassword", attrSoapPassword)
	}
	if change.changed(attrSoapPasswordWOVersion) {
		set("soapWebservicePassword", attrSoapPasswordWO)
	}
}
