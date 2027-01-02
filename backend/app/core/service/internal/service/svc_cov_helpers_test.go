package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	"go-wind-oa/app/core/service/internal/data"
	"go-wind-oa/app/core/service/internal/data/ent"
	"go-wind-oa/app/core/service/internal/data/ent/userorgunit"
	appViewer "go-wind-oa/pkg/entgo/viewer"
	"go-wind-oa/pkg/metadata"
)

func newCovBootstrapCtx() *bootstrap.Context {
	return bootstrap.NewContextWithParam(context.Background(), nil, nil, log.DefaultLogger)
}

func newCovLogger() *log.Helper {
	return log.NewHelper(log.DefaultLogger)
}

func newCovSystemCtx() context.Context {
	return appViewer.NewSystemViewerContext(context.Background())
}

func newCovUserCtx(uid, tid int64) context.Context {
	vc := appViewer.NewUserViewer(uid, tid, 0, "", identityV1.DataScope_ALL)
	return viewer.WithContext(context.Background(), vc)
}

func newCovOperatorCtx(uid, tid int64) context.Context {
	ctx := newCovUserCtx(uid, tid)
	ctx, _ = metadata.NewContext(ctx, metadata.NewUserOperator(uid, tid, 0, identityV1.DataScope_ALL))
	return ctx
}

type covCoreRepos struct {
	bCtx                *bootstrap.Context
	ec                  *entgo.EntClient[*ent.Client]
	rolePermRepo        *data.RolePermissionRepo
	permApiRepo         *data.PermissionApiRepo
	permMenuRepo        *data.PermissionMenuRepo
	permRepo            *data.PermissionRepo
	permGroupRepo       *data.PermissionGroupRepo
	roleMetadataRepo    *data.RoleMetadataRepo
	userRoleRepo        *data.UserRoleRepo
	userOrgUnitRepo     *data.UserOrgUnitRepo
	userPositionRepo    *data.UserPositionRepo
	roleRepo            *data.RoleRepo
	tenantRepo          *data.TenantRepo
	tenantUsageRepo     *data.TenantUsageRepo
	orgUnitRepo         *data.OrgUnitRepo
	positionRepo        *data.PositionRepo
	membershipRoleRepo  *data.MembershipRoleRepo
	membershipPosRepo   *data.MembershipPositionRepo
	membershipOrgRepo   *data.MembershipOrgUnitRepo
	membershipRepo      *data.MembershipRepo
	userRepo            data.UserRepo
	userCredentialRepo  *data.UserCredentialRepo
	menuRepo            *data.MenuRepo
	apiRepo             *data.ApiRepo
}

func newCovCoreRepos(ec *entgo.EntClient[*ent.Client], bCtx *bootstrap.Context) *covCoreRepos {
	r := &covCoreRepos{bCtx: bCtx, ec: ec}
	r.rolePermRepo = data.NewRolePermissionRepo(bCtx, ec)
	r.permApiRepo = data.NewPermissionApiRepo(bCtx, ec)
	r.permMenuRepo = data.NewPermissionMenuRepo(bCtx, ec)
	r.permRepo = data.NewPermissionRepo(bCtx, ec, r.permApiRepo, r.permMenuRepo, r.rolePermRepo)
	r.permGroupRepo = data.NewPermissionGroupRepo(bCtx, ec)
	r.roleMetadataRepo = data.NewRoleMetadataRepo(bCtx, ec)
	r.userRoleRepo = data.NewUserRoleRepo(bCtx, ec)
	r.userOrgUnitRepo = data.NewUserOrgUnitRepo(bCtx, ec)
	r.userPositionRepo = data.NewUserPositionRepo(bCtx, ec)
	r.roleRepo = data.NewRoleRepo(bCtx, ec, r.rolePermRepo, r.permRepo, r.roleMetadataRepo, r.userRoleRepo)
	r.tenantRepo = data.NewTenantRepo(bCtx, ec)
	r.tenantUsageRepo = data.NewTenantUsageRepo(bCtx, ec, nil)
	r.orgUnitRepo = data.NewOrgUnitRepo(bCtx, ec)
	r.positionRepo = data.NewPositionRepo(bCtx, ec)
	r.membershipRoleRepo = data.NewMembershipRoleRepo(bCtx, ec)
	r.membershipPosRepo = data.NewMembershipPositionRepo(bCtx, ec)
	r.membershipOrgRepo = data.NewMembershipOrgUnitRepo(bCtx, ec)
	r.membershipRepo = data.NewMembershipRepo(bCtx, ec, r.membershipRoleRepo, r.membershipPosRepo, r.membershipOrgRepo)
	r.userRepo = data.NewUserRepo(bCtx, ec, r.userRoleRepo, r.userOrgUnitRepo, r.userPositionRepo, r.membershipRepo)
	r.userCredentialRepo = data.NewUserCredentialRepo(bCtx, ec, password.NewBCryptCrypto())
	r.menuRepo = data.NewMenuRepo(bCtx, ec)
	r.apiRepo = data.NewApiRepo(bCtx, ec)
	return r
}

func covLinkOrgLeader(ec *entgo.EntClient[*ent.Client], tid, userID, leaderID int64) error {
	ctx := newCovSystemCtx()
	ou, err := ec.Client().OrgUnit.Create().
		SetName("TestDept").
		SetTenantID(tid).
		SetLeaderID(leaderID).
		Save(ctx)
	if err != nil {
		return err
	}
	_, err = ec.Client().UserOrgUnit.Create().
		SetTenantID(tid).
		SetUserID(userID).
		SetOrgUnitID(ou.ID).
		SetIsPrimary(true).
		SetStatus(userorgunit.StatusActive).
		Save(ctx)
	return err
}
