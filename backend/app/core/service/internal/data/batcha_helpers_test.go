package data

import (
	"context"
	"testing"

	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/mapper"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"

	"go-wind-oa/app/core/service/internal/data/ent"
	"go-wind-oa/app/core/service/internal/data/ent/membership"
	"go-wind-oa/app/core/service/internal/data/ent/membershiporgunit"
	"go-wind-oa/app/core/service/internal/data/ent/membershipposition"
	"go-wind-oa/app/core/service/internal/data/ent/membershiprole"
	"go-wind-oa/app/core/service/internal/data/ent/permission"
	"go-wind-oa/app/core/service/internal/data/ent/permissiongroup"
	"go-wind-oa/app/core/service/internal/data/ent/role"
	"go-wind-oa/app/core/service/internal/data/ent/rolemetadata"
	"go-wind-oa/app/core/service/internal/data/ent/rolepermission"
	"go-wind-oa/app/core/service/internal/data/ent/user"
	"go-wind-oa/app/core/service/internal/data/ent/userorgunit"
	"go-wind-oa/app/core/service/internal/data/ent/userposition"
	"go-wind-oa/app/core/service/internal/data/ent/userrole"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func batchASystemCtx() context.Context {
	return oaViewer.NewSystemViewerContext(context.Background())
}

func batchATenantCtx(tenantID int64) context.Context {
	return viewer.WithContext(context.Background(), oaViewer.NewUserViewer(1, tenantID, 0, "", 0))
}

func newBatchAMembershipOrgUnitRepo(ec *entCrud.EntClient[*ent.Client]) *MembershipOrgUnitRepo {
	return &MembershipOrgUnitRepo{
		log:       newPagingTestLogger(),
		entClient: ec,
		statusConverter: mapper.NewEnumTypeConverter[identityV1.MembershipOrgUnit_Status, membershiporgunit.Status](
			identityV1.MembershipOrgUnit_Status_name,
			identityV1.MembershipOrgUnit_Status_value,
		),
	}
}

func newBatchAMembershipPositionRepo(ec *entCrud.EntClient[*ent.Client]) *MembershipPositionRepo {
	return &MembershipPositionRepo{
		log:       newPagingTestLogger(),
		entClient: ec,
		statusConverter: mapper.NewEnumTypeConverter[identityV1.MembershipPosition_Status, membershipposition.Status](
			identityV1.MembershipPosition_Status_name,
			identityV1.MembershipPosition_Status_value,
		),
	}
}

func newBatchAMembershipRoleRepo(ec *entCrud.EntClient[*ent.Client]) *MembershipRoleRepo {
	return &MembershipRoleRepo{
		log:       newPagingTestLogger(),
		entClient: ec,
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.MembershipRole_Status, membershiprole.Status](
			permissionV1.MembershipRole_Status_name,
			permissionV1.MembershipRole_Status_value,
		),
	}
}

func newBatchAUserOrgUnitRepo(ec *entCrud.EntClient[*ent.Client]) *UserOrgUnitRepo {
	return &UserOrgUnitRepo{
		log:       newPagingTestLogger(),
		entClient: ec,
		statusConverter: mapper.NewEnumTypeConverter[identityV1.UserOrgUnit_Status, userorgunit.Status](
			identityV1.UserOrgUnit_Status_name,
			identityV1.UserOrgUnit_Status_value,
		),
	}
}

func newBatchAUserPositionRepo(ec *entCrud.EntClient[*ent.Client]) *UserPositionRepo {
	return &UserPositionRepo{
		log:       newPagingTestLogger(),
		entClient: ec,
		statusConverter: mapper.NewEnumTypeConverter[identityV1.UserPosition_Status, userposition.Status](
			identityV1.UserPosition_Status_name,
			identityV1.UserPosition_Status_value,
		),
	}
}

func newBatchAUserRoleRepo(ec *entCrud.EntClient[*ent.Client]) *UserRoleRepo {
	return &UserRoleRepo{
		log:       newPagingTestLogger(),
		entClient: ec,
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.UserRole_Status, userrole.Status](
			permissionV1.UserRole_Status_name,
			permissionV1.UserRole_Status_value,
		),
		mapper: mapper.NewCopierMapper[permissionV1.UserRole, ent.UserRole](),
	}
}

func newBatchAPermissionApiRepo(ec *entCrud.EntClient[*ent.Client]) *PermissionApiRepo {
	return &PermissionApiRepo{
		log:       newPagingTestLogger(),
		entClient: ec,
	}
}

func newBatchAPermissionMenuRepo(ec *entCrud.EntClient[*ent.Client]) *PermissionMenuRepo {
	return &PermissionMenuRepo{
		log:       newPagingTestLogger(),
		entClient: ec,
	}
}

func newBatchARoleMetadataRepo(ec *entCrud.EntClient[*ent.Client]) *RoleMetadataRepo {
	repo := &RoleMetadataRepo{
		log:       newPagingTestLogger(),
		entClient: ec,
		mapper:    mapper.NewCopierMapper[permissionV1.RoleMetadata, ent.RoleMetadata](),
		syncPolicyConverter: mapper.NewEnumTypeConverter[permissionV1.RoleMetadata_SyncPolicy, rolemetadata.SyncPolicy](
			permissionV1.RoleMetadata_SyncPolicy_name, permissionV1.RoleMetadata_SyncPolicy_value,
		),
		scopeConverter: mapper.NewEnumTypeConverter[permissionV1.RoleMetadata_Scope, rolemetadata.Scope](
			permissionV1.RoleMetadata_Scope_name, permissionV1.RoleMetadata_Scope_value,
		),
	}
	repo.init()
	return repo
}

func newBatchARolePermissionRepo(ec *entCrud.EntClient[*ent.Client]) *RolePermissionRepo {
	repo := &RolePermissionRepo{
		log:       newPagingTestLogger(),
		entClient: ec,
		mapper:    mapper.NewCopierMapper[permissionV1.RolePermission, ent.RolePermission](),
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.RolePermission_Status, rolepermission.Status](
			permissionV1.RolePermission_Status_name,
			permissionV1.RolePermission_Status_value,
		),
		effectConverter: mapper.NewEnumTypeConverter[permissionV1.RolePermission_EffectiveStatus, rolepermission.Effect](
			permissionV1.RolePermission_EffectiveStatus_name,
			permissionV1.RolePermission_EffectiveStatus_value,
		),
	}
	repo.init()
	return repo
}

func newBatchAPermissionGroupRepo(ec *entCrud.EntClient[*ent.Client]) *PermissionGroupRepo {
	repo := &PermissionGroupRepo{
		log:       newPagingTestLogger(),
		entClient: ec,
		mapper:    mapper.NewCopierMapper[permissionV1.PermissionGroup, ent.PermissionGroup](),
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.PermissionGroup_Status, permissiongroup.Status](
			permissionV1.PermissionGroup_Status_name, permissionV1.PermissionGroup_Status_value,
		),
	}
	repo.init()
	return repo
}

func newBatchAPermissionRepo(ec *entCrud.EntClient[*ent.Client]) *PermissionRepo {
	repo := &PermissionRepo{
		log:       newPagingTestLogger(),
		entClient: ec,
		mapper:    mapper.NewCopierMapper[permissionV1.Permission, ent.Permission](),
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.Permission_Status, permission.Status](
			permissionV1.Permission_Status_name, permissionV1.Permission_Status_value,
		),
		permissionApiRepo:  newBatchAPermissionApiRepo(ec),
		permissionMenuRepo: newBatchAPermissionMenuRepo(ec),
		rolePermissionRepo: newBatchARolePermissionRepo(ec),
	}
	repo.init()
	return repo
}

func newBatchARoleRepo(ec *entCrud.EntClient[*ent.Client]) *RoleRepo {
	repo := &RoleRepo{
		log:       newPagingTestLogger(),
		entClient: ec,
		mapper:    mapper.NewCopierMapper[permissionV1.Role, ent.Role](),
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.Role_Status, role.Status](
			permissionV1.Role_Status_name,
			permissionV1.Role_Status_value,
		),
		typeConverter: mapper.NewEnumTypeConverter[permissionV1.Role_Type, role.Type](
			permissionV1.Role_Type_name,
			permissionV1.Role_Type_value,
		),
		permissionRepo:     newBatchAPermissionRepo(ec),
		rolePermissionRepo: newBatchARolePermissionRepo(ec),
		roleMetadataRepo:   newBatchARoleMetadataRepo(ec),
		userRoleRepo:       newBatchAUserRoleRepo(ec),
	}
	repo.init()
	return repo
}

func newBatchAMembershipRepo(ec *entCrud.EntClient[*ent.Client]) *MembershipRepo {
	repo := &MembershipRepo{
		log:       newPagingTestLogger(),
		entClient: ec,
		mapper:    mapper.NewCopierMapper[identityV1.Membership, ent.Membership](),
		statusConverter: mapper.NewEnumTypeConverter[identityV1.Membership_Status, membership.Status](
			identityV1.Membership_Status_name,
			identityV1.Membership_Status_value,
		),
		membershipRoleRepo:     newBatchAMembershipRoleRepo(ec),
		membershipPositionRepo: newBatchAMembershipPositionRepo(ec),
		membershipOrgUnitRepo:  newBatchAMembershipOrgUnitRepo(ec),
	}
	repo.init()
	return repo
}

func newBatchAUserRepo(ec *entCrud.EntClient[*ent.Client]) *userRepo {
	repo := &userRepo{
		log:              newPagingTestLogger(),
		entClient:        ec,
		mapper:           mapper.NewCopierMapper[identityV1.User, ent.User](),
		genderConverter:  mapper.NewEnumTypeConverter[identityV1.User_Gender, user.Gender](identityV1.User_Gender_name, identityV1.User_Gender_value),
		statusConverter:  mapper.NewEnumTypeConverter[identityV1.User_Status, user.Status](identityV1.User_Status_name, identityV1.User_Status_value),
		userRoleRepo:     newBatchAUserRoleRepo(ec),
		userOrgUnitRepo:  newBatchAUserOrgUnitRepo(ec),
		userPositionRepo: newBatchAUserPositionRepo(ec),
		membershipRepo:   newBatchAMembershipRepo(ec),
	}
	repo.init()
	return repo
}

func batchAMustTx(t *testing.T, ec *entCrud.EntClient[*ent.Client], ctx context.Context, fn func(tx *ent.Tx) error) {
	t.Helper()
	tx, err := ec.Client().Tx(ctx)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		t.Fatalf("tx fn failed: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit tx: %v", err)
	}
}
