package resourceassert

import (
	"strconv"
)

func (u *ServiceUserResourceAssert) HasDisabledBool(expected bool) *ServiceUserResourceAssert {
	u.ValueSet("disabled", strconv.FormatBool(expected))
	return u
}

func (u *ServiceUserResourceAssert) HasDefaultWorkloadIdentityOidc(issuer, subject string, audienceList ...string) *ServiceUserResourceAssert {
	userApplyDefaultWorkloadIdentityOidcChecks(u.ResourceAssert, issuer, subject, audienceList...)
	return u
}

func (u *ServiceUserResourceAssert) HasDefaultWorkloadIdentityAws(arn string, issuer ...string) *ServiceUserResourceAssert {
	userApplyDefaultWorkloadIdentityAwsChecks(u.ResourceAssert, arn, issuer...)
	return u
}

func (u *ServiceUserResourceAssert) HasDefaultWorkloadIdentityAzure(issuer, subject string) *ServiceUserResourceAssert {
	userApplyDefaultWorkloadIdentityAzureChecks(u.ResourceAssert, issuer, subject)
	return u
}

func (u *ServiceUserResourceAssert) HasDefaultWorkloadIdentityGcp(subject string) *ServiceUserResourceAssert {
	userApplyDefaultWorkloadIdentityGcpChecks(u.ResourceAssert, subject)
	return u
}
