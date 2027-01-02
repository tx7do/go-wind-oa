package constants

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRoleCodeHelpers(t *testing.T) {
	assert.True(t, HasRoleCodePrefix("platform:admin", PlatformRoleCodePrefix))
	assert.False(t, HasRoleCodePrefix("plat", PlatformRoleCodePrefix))

	assert.True(t, IsPlatformRoleCode(PlatformAdminRoleCode))
	assert.False(t, IsPlatformRoleCode(TenantAdminRoleCode))

	assert.True(t, IsTenantRoleCode(TenantAdminRoleCode))
	assert.False(t, IsTenantRoleCode(PlatformAdminRoleCode))

	assert.True(t, IsTemplateRoleCode(TenantAdminTemplateRoleCode))
	assert.False(t, IsTemplateRoleCode(TenantAdminRoleCode))

	assert.Equal(t, TenantAdminRoleCode, ExtractRoleCodeFromTemplate(TenantAdminTemplateRoleCode))
	assert.Equal(t, "custom:role", ExtractRoleCodeFromTemplate("custom:role"))
}
