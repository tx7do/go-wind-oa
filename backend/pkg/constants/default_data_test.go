package constants

import (
	"testing"

	"github.com/stretchr/testify/assert"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
)

func TestComponentToModule(t *testing.T) {
	cases := []struct {
		component string
		want      identityV1.Module
	}{
		{"", identityV1.Module_MODULE_UNSPECIFIED},
		{"BasicLayout", identityV1.Module_MODULE_UNSPECIFIED},
		{"dashboard/analytics/index.vue", identityV1.Module_DASHBOARD},
		{"app/opm/user/index.vue", identityV1.Module_OPM},
		{"app/system/menu/index.vue", identityV1.Module_SYSTEM},
		{"app/dict/index.vue", identityV1.Module_DICT},
		{"app/tenant/tenant/index.vue", identityV1.Module_TENANT},
		{"app/permission/role/index.vue", identityV1.Module_PERMISSION},
		{"app/log/api_audit_log/index.vue", identityV1.Module_LOG},
		{"app/internal_message/message/index.vue", identityV1.Module_INTERNAL_MESSAGE},
		{"app/file/index.vue", identityV1.Module_FILE},
		{"app/task/index.vue", identityV1.Module_TASK},
		{"app/oa/approval/index.vue", identityV1.Module_MODULE_UNSPECIFIED},
		{"other/unknown.vue", identityV1.Module_MODULE_UNSPECIFIED},
	}

	for _, tc := range cases {
		assert.Equal(t, tc.want, ComponentToModule(tc.component), "component=%q", tc.component)
	}
}
