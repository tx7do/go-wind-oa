package converter

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"

	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
	"go-wind-oa/pkg/constants"
)

func TestApiPermissionConverter_ExtraBranches(t *testing.T) {
	c := NewApiPermissionConverter()

	// ConvertCodeByOperationID actions
	assert.Equal(t, "user:create", c.ConvertCodeByOperationID("UserService_Create"))
	assert.Equal(t, "user:edit", c.ConvertCodeByOperationID("UserService_Update"))
	assert.Equal(t, "user:delete", c.ConvertCodeByOperationID("UserService_Delete"))
	assert.Equal(t, "", c.ConvertCodeByOperationID(""))

	// splitCamelAfterFirstWord empty
	f, r := c.splitCamelAfterFirstWord("")
	assert.Equal(t, "", f)
	assert.Equal(t, "", r)

	// pathToResource empty and param-only paths
	assert.Equal(t, "", c.pathToResource(""))
	assert.Equal(t, "", c.pathToResource("/{id}"))
	assert.Equal(t, "", c.pathToResource("/api/v1"))
}

func TestMenuPermissionConverter_ComposeMenuPaths(t *testing.T) {
	c := NewMenuPermissionConverter()

	menus := []*permissionV1.Menu{
		{Id: trans.Ptr(int64(1)), Path: trans.Ptr("admin")},
		{Id: trans.Ptr(int64(2)), ParentId: trans.Ptr(int64(1)), Path: trans.Ptr("users")},
		{Id: trans.Ptr(int64(3)), ParentId: trans.Ptr(int64(2)), Path: trans.Ptr("list")},
		// Empty child path
		{Id: trans.Ptr(int64(4)), ParentId: trans.Ptr(int64(1)), Path: trans.Ptr("")},
		// Missing parent
		{Id: trans.Ptr(int64(5)), ParentId: trans.Ptr(int64(999)), Path: trans.Ptr("orphan")},
		// Self-reference
		{Id: trans.Ptr(int64(6)), ParentId: trans.Ptr(int64(6)), Path: trans.Ptr("self")},
		// Cycle: 7 <-> 8
		{Id: trans.Ptr(int64(7)), ParentId: trans.Ptr(int64(8)), Path: trans.Ptr("cycA")},
		{Id: trans.Ptr(int64(8)), ParentId: trans.Ptr(int64(7)), Path: trans.Ptr("cycB")},
		// Child of empty parent
		{Id: trans.Ptr(int64(9)), Path: trans.Ptr("")},
		{Id: trans.Ptr(int64(10)), ParentId: trans.Ptr(int64(9)), Path: trans.Ptr("underEmpty")},
	}

	c.ComposeMenuPaths(menus)

	assert.Equal(t, "admin", menus[0].GetPath())
	assert.Equal(t, "admin/users", menus[1].GetPath())
	assert.Equal(t, "admin/users/list", menus[2].GetPath())
	assert.Equal(t, "admin", menus[3].GetPath())
	assert.Equal(t, "orphan", menus[4].GetPath())
	assert.Equal(t, "self", menus[5].GetPath())
	assert.NotEmpty(t, menus[6].GetPath())
	assert.NotEmpty(t, menus[7].GetPath())
	assert.Equal(t, "underEmpty", menus[9].GetPath())
}

func TestMenuPermissionConverter_ConvertCode_EdgesAndModuleName(t *testing.T) {
	c := NewMenuPermissionConverter()

	assert.Equal(t, "", c.ConvertCode("", "", permissionV1.Menu_MENU))
	assert.Equal(t, "", c.ConvertCode("   ", "", permissionV1.Menu_MENU))
	assert.Equal(t, "", c.ConvertCode("///", "", permissionV1.Menu_MENU))
	assert.Equal(t, "user", c.ConvertCode("/admin/users", "", permissionV1.Menu_Type(999)))
	assert.Equal(t, "user:view", c.ConvertCode("/admin/users/:id", "", permissionV1.Menu_MENU))

	assert.Equal(t, "system", c.MenuPathToModuleName("/system/menus"))
	assert.Equal(t, constants.DefaultBizPermissionModule, c.MenuPathToModuleName("/"))
	assert.Equal(t, constants.DefaultBizPermissionModule, c.MenuPathToModuleName(""))
}
