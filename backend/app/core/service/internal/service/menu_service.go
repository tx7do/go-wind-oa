package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-oa/app/core/service/internal/data"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"

	"github.com/tx7do/go-utils/trans"

	"go-wind-oa/pkg/constants"
	appViewer "go-wind-oa/pkg/entgo/viewer"
	"go-wind-oa/pkg/metadata"
)

type MenuService struct {
	permissionV1.UnimplementedMenuServiceServer

	log *log.Helper

	menuRepo *data.MenuRepo
}

func NewMenuService(ctx *bootstrap.Context, menuRepo *data.MenuRepo) *MenuService {
	svc := &MenuService{
		log:      ctx.NewLoggerHelper("menu/service/core-service"),
		menuRepo: menuRepo,
	}

	svc.init()

	return svc
}

func (s *MenuService) init() {
	ctx := appViewer.NewSystemViewerContext(context.Background())
	if count, _ := s.menuRepo.Count(ctx, nil); count == 0 {
		if err := s.createDefaultMenus(ctx); err != nil {
			s.log.Errorf("create default menus failed: %v", err)
		}
	}
}

func (s *MenuService) List(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.ListMenuResponse, error) {
	ret, err := s.menuRepo.List(ctx, req, false)
	if err != nil {

		return nil, err
	}

	return ret, nil
}

func (s *MenuService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.CountMenuResponse, error) {
	count, err := s.menuRepo.Count(ctx, req)
	if err != nil {
		return nil, err
	}

	return &permissionV1.CountMenuResponse{
		Count: int64(count),
	}, nil
}

func (s *MenuService) Get(ctx context.Context, req *permissionV1.GetMenuRequest) (*permissionV1.Menu, error) {
	ret, err := s.menuRepo.Get(ctx, req)
	if err != nil {

		return nil, err
	}

	return ret, nil
}

func (s *MenuService) Create(ctx context.Context, req *permissionV1.CreateMenuRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	if err := s.menuRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *MenuService) Update(ctx context.Context, req *permissionV1.UpdateMenuRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	if err := s.menuRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *MenuService) Delete(ctx context.Context, req *permissionV1.DeleteMenuRequest) (*emptypb.Empty, error) {
	if err := s.menuRepo.Delete(ctx, req); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *MenuService) createDefaultMenus(ctx context.Context) error {
	pending := make([]*permissionV1.Menu, 0, len(constants.DefaultMenus))
	for _, m := range constants.DefaultMenus {
		if mod := constants.ComponentToModule(m.GetComponent()); mod != identityV1.Module_MODULE_UNSPECIFIED {
			m.Module = trans.Ptr(mod)
		} else {
			m.Module = nil
		}
		pending = append(pending, m)
	}

	seeded := make(map[int64]bool, len(pending))
	var failed []error
	for len(pending) > 0 {
		rest := pending[:0]
		progressed := false
		for _, m := range pending {
			parentReady := m.GetParentId() == 0 || seeded[m.GetParentId()]
			if !parentReady {
				rest = append(rest, m)
				continue
			}
			if err := s.menuRepo.Create(ctx, &permissionV1.CreateMenuRequest{Data: m}); err != nil {
				s.log.Errorf("create default menu [%d %s] err: %v", m.GetId(), m.GetName(), err)
				failed = append(failed, fmt.Errorf("menu [%d %s]: %w", m.GetId(), m.GetName(), err))
				continue
			}
			seeded[m.GetId()] = true
			progressed = true
		}
		if !progressed {
			ids := make([]int64, 0, len(rest))
			for _, m := range rest {
				ids = append(ids, m.GetId())
			}
			failed = append(failed, fmt.Errorf("default menus stuck without parents: %v", ids))
			break
		}
		pending = rest
	}
	return errors.Join(failed...)
}

// SyncMenus 同步菜单（将前端传入的树形菜单递归插入数据库，先清空后重建）
func (s *MenuService) SyncMenus(ctx context.Context, req *permissionV1.SyncMenusRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := metadata.FromServerContext(ctx)
	if err != nil {
		return nil, permissionV1.ErrorUnauthorized("operator context missing")
	}

	// 清空现有菜单数据
	if err = s.menuRepo.Truncate(ctx); err != nil {
		return nil, err
	}

	// 递归插入树形菜单
	count, err := s.syncMenuTree(ctx, req.Items, nil, int64(operator.GetUserId()))
	if err != nil {
		return nil, err
	}

	s.log.Infof("sync menus success, total: %d", count)

	return &emptypb.Empty{}, nil
}

// syncMenuTree 递归插入菜单树：先插入父节点拿到 ID，再设置子节点的 parent_id
func (s *MenuService) syncMenuTree(ctx context.Context, menus []*permissionV1.Menu, parentId *int64, operatorId int64) (int, error) {
	count := 0
	for _, m := range menus {
		if m == nil {
			continue
		}

		// 保存子节点引用后清除，避免写入
		children := m.Children
		m.Children = nil

		// 清除前端可能传入的 ID，由数据库自增生成
		m.Id = nil
		m.ParentId = parentId
		if mod := constants.ComponentToModule(m.GetComponent()); mod != identityV1.Module_MODULE_UNSPECIFIED {
			m.Module = trans.Ptr(mod)
		} else {
			m.Module = nil
		}
		m.CreatedBy = trans.Ptr(operatorId)
		m.UpdatedBy = nil

		// 插入当前节点，获取数据库生成的 ID
		created, err := s.menuRepo.CreateReturn(ctx, &permissionV1.CreateMenuRequest{Data: m})
		if err != nil {
			s.log.Errorf("sync menu failed, name: %s, err: %v", m.GetName(), err)
			return count, err
		}
		count++

		// 递归插入子节点
		if len(children) > 0 {
			n, err := s.syncMenuTree(ctx, children, created.Id, operatorId)
			if err != nil {
				return count, err
			}
			count += n
		}
	}

	return count, nil
}
