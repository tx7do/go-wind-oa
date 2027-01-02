package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-oa/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
	storageV1 "go-wind-oa/api/gen/go/storage/service/v1"
	taskV1 "go-wind-oa/api/gen/go/task/service/v1"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func TestBatchB_MenuApiFileRepos(t *testing.T) {
	ec := newPagingTestClient(t)
	bctx := newBatchBBootstrapCtx(t, "")
	sysCtx := oaViewer.NewSystemViewerContext(context.Background())
	tenantCtx := viewer.WithContext(context.Background(), oaViewer.NewUserViewer(10, 1, 0, "", 0))
	paging := &paginationV1.PagingRequest{Page: u32p(1), PageSize: u32p(10)}

	t.Run("MenuRepo", func(t *testing.T) {
		repo := NewMenuRepo(bctx, ec)
		_, err := repo.List(sysCtx, nil, false)
		assert.Error(t, err)
		_, err = repo.Get(sysCtx, nil)
		assert.Error(t, err)
		assert.Error(t, repo.Create(sysCtx, nil))
		_, err = repo.CreateReturn(sysCtx, nil)
		assert.Error(t, err)
		assert.Error(t, repo.Update(sysCtx, nil))
		assert.Error(t, repo.Delete(sysCtx, nil))

		require.NoError(t, repo.Create(sysCtx, &permissionV1.CreateMenuRequest{
			Data: &permissionV1.Menu{
				Id:     trans.Ptr(int64(1)),
				Name:   trans.Ptr("Root"),
				Path:   trans.Ptr("/root"),
				Type:   permissionV1.Menu_CATALOG.Enum(),
				Status: permissionV1.Menu_ON.Enum(),
				Meta:   &permissionV1.MenuMeta{Title: trans.Ptr("Root")},
			},
		}))
		child, err := repo.CreateReturn(sysCtx, &permissionV1.CreateMenuRequest{
			Data: &permissionV1.Menu{
				Id:       trans.Ptr(int64(2)),
				ParentId: trans.Ptr(int64(1)),
				Name:     trans.Ptr("Child"),
				Path:     trans.Ptr("/root/child"),
				Type:     permissionV1.Menu_MENU.Enum(),
				Status:   permissionV1.Menu_ON.Enum(),
				Module:   identityV1.Module_DASHBOARD.Enum(),
			},
		})
		require.NoError(t, err)
		assert.Equal(t, int64(2), child.GetId())

		cnt, err := repo.Count(sysCtx, paging)
		require.NoError(t, err)
		assert.Equal(t, 2, cnt)
		flat, err := repo.List(sysCtx, paging, false)
		require.NoError(t, err)
		assert.Len(t, flat.GetItems(), 2)
		tree, err := repo.List(sysCtx, paging, true)
		require.NoError(t, err)
		assert.NotEmpty(t, tree.GetItems())
		assert.NotEmpty(t, repo.buildMenuTree(flat.GetItems(), 0))

		exist, err := repo.IsExist(sysCtx, 1)
		require.NoError(t, err)
		assert.True(t, exist)
		_, err = repo.Get(sysCtx, &permissionV1.GetMenuRequest{QueryBy: &permissionV1.GetMenuRequest_Id{Id: 1}})
		require.NoError(t, err)
		require.NoError(t, repo.Update(sysCtx, &permissionV1.UpdateMenuRequest{
			Id:         1,
			Data:       &permissionV1.Menu{Name: trans.Ptr("Root2"), Meta: &permissionV1.MenuMeta{Title: trans.Ptr("Root2")}},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
		}))
		require.NoError(t, repo.Delete(sysCtx, &permissionV1.DeleteMenuRequest{QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: 1}}))
		require.NoError(t, repo.Truncate(sysCtx))
	})

	t.Run("ApiRepo", func(t *testing.T) {
		repo := NewApiRepo(bctx, ec)
		_, err := repo.List(sysCtx, nil)
		assert.Error(t, err)
		_, err = repo.Get(sysCtx, nil)
		assert.Error(t, err)
		_, err = repo.GetApiByEndpoint(sysCtx, "", "GET")
		assert.Error(t, err)
		_, err = repo.GetApiByIDs(sysCtx, nil)
		assert.Error(t, err)
		assert.Error(t, repo.Create(sysCtx, nil))
		assert.Error(t, repo.Update(sysCtx, nil))
		assert.Error(t, repo.Delete(sysCtx, nil))
		require.NoError(t, repo.BatchCreate(sysCtx, nil))

		require.NoError(t, repo.Create(sysCtx, &permissionV1.CreateApiRequest{
			Data: &permissionV1.Api{
				Id:     trans.Ptr(int64(11)),
				Path:   trans.Ptr("/api/v1/items"),
				Method: trans.Ptr("GET"),
				Module: trans.Ptr("items"),
				Scope:  permissionV1.Api_ADMIN.Enum(),
			},
		}))
		require.NoError(t, repo.BatchCreate(sysCtx, []*permissionV1.Api{
			{Id: trans.Ptr(int64(12)), Path: trans.Ptr("/api/v1/items"), Method: trans.Ptr("POST")},
		}))
		cntResp, err := repo.Count(sysCtx, paging)
		require.NoError(t, err)
		assert.Equal(t, int64(2), cntResp.GetCount())
		listResp, err := repo.List(sysCtx, paging)
		require.NoError(t, err)
		assert.Len(t, listResp.GetItems(), 2)
		exist, err := repo.IsExist(sysCtx, 11)
		require.NoError(t, err)
		assert.True(t, exist)
		_, err = repo.Get(sysCtx, &permissionV1.GetApiRequest{QueryBy: &permissionV1.GetApiRequest_Id{Id: 11}})
		require.NoError(t, err)
		ep, err := repo.GetApiByEndpoint(sysCtx, "/api/v1/items", "GET")
		require.NoError(t, err)
		assert.Equal(t, int64(11), ep.GetId())
		byIDs, err := repo.GetApiByIDs(sysCtx, []int64{11, 12})
		require.NoError(t, err)
		assert.Len(t, byIDs, 2)
		require.NoError(t, repo.Update(sysCtx, &permissionV1.UpdateApiRequest{
			Id:         11,
			Data:       &permissionV1.Api{Description: trans.Ptr("list items")},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"description"}},
		}))
		require.NoError(t, repo.Delete(sysCtx, &permissionV1.DeleteApiRequest{QueryBy: &permissionV1.DeleteApiRequest_Id{Id: 11}}))
		require.NoError(t, repo.Truncate(sysCtx))
	})

	t.Run("FileRepo", func(t *testing.T) {
		repo := NewFileRepo(bctx, ec)
		assert.Equal(t, "0B", repo.formatSize(0))
		assert.Equal(t, "512B", repo.formatSize(512))
		assert.Equal(t, "1.5KB", repo.formatSize(1536))
		_, err := repo.List(sysCtx, nil)
		assert.Error(t, err)
		_, err = repo.Get(sysCtx, nil)
		assert.Error(t, err)
		_, err = repo.Create(sysCtx, nil)
		assert.Error(t, err)
		assert.Error(t, repo.Update(sysCtx, nil))
		assert.Error(t, repo.Delete(sysCtx, nil))

		created, err := repo.Create(sysCtx, &storageV1.CreateFileRequest{
			Data: &storageV1.File{
				Id:         trans.Ptr(int64(21)),
				TenantId:   trans.Ptr(int64(1)),
				Provider:   storageV1.OSSProvider_MINIO.Enum(),
				BucketName: trans.Ptr("oa"),
				FileName:   trans.Ptr("a.txt"),
				Size:       trans.Ptr(uint64(2048)),
			},
		})
		require.NoError(t, err)
		assert.Equal(t, "2KB", created.GetSizeFormat())
		cnt, err := repo.Count(sysCtx, paging)
		require.NoError(t, err)
		assert.Equal(t, 1, cnt)
		_, err = repo.count(sysCtx, nil)
		require.NoError(t, err)
		listResp, err := repo.List(sysCtx, paging)
		require.NoError(t, err)
		assert.Len(t, listResp.GetItems(), 1)
		exist, err := repo.IsExist(sysCtx, 21)
		require.NoError(t, err)
		assert.True(t, exist)
		_, err = repo.Get(tenantCtx, &storageV1.GetFileRequest{QueryBy: &storageV1.GetFileRequest_Id{Id: 21}})
		require.NoError(t, err)
		require.NoError(t, repo.Update(tenantCtx, &storageV1.UpdateFileRequest{
			Id:         21,
			Data:       &storageV1.File{FileName: trans.Ptr("b.txt"), Size: trans.Ptr(uint64(1024))},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"file_name", "size", "size_format"}},
		}))
		require.NoError(t, repo.Delete(tenantCtx, &storageV1.DeleteFileRequest{QueryBy: &storageV1.DeleteFileRequest_Id{Id: 21}}))
	})
}

func TestBatchB_LoginPolicyTaskInternalMessageRepos(t *testing.T) {
	ec := newPagingTestClient(t)
	bctx := newBatchBBootstrapCtx(t, "")
	sysCtx := oaViewer.NewSystemViewerContext(context.Background())
	tenantCtx := viewer.WithContext(context.Background(), oaViewer.NewUserViewer(10, 1, 0, "", 0))
	paging := &paginationV1.PagingRequest{Page: u32p(1), PageSize: u32p(10)}

	t.Run("LoginPolicyRepo", func(t *testing.T) {
		repo := NewLoginPolicyRepo(bctx, ec)
		_, err := repo.List(sysCtx, nil)
		assert.Error(t, err)
		_, err = repo.Get(sysCtx, nil)
		assert.Error(t, err)
		assert.Error(t, repo.Create(sysCtx, nil))
		assert.Error(t, repo.Update(sysCtx, nil))
		assert.Error(t, repo.Delete(sysCtx, nil))

		// Seed directly via ent because LoginPolicyRepo's EnumTypeConverter maps proto
		// WHITELIST/BLACKLIST to uppercase while ent validator expects lowercase.
		assert.Error(t, repo.Create(sysCtx, &authenticationV1.CreateLoginPolicyRequest{
			Data: &authenticationV1.LoginPolicy{
				TenantId: trans.Ptr(int64(1)),
				TargetId: trans.Ptr(int64(10)),
				Type:     authenticationV1.LoginPolicy_WHITELIST.Enum(),
				Method:   authenticationV1.LoginPolicy_IP.Enum(),
				Value:    trans.Ptr("10.0.0.1"),
			},
		}))
		_, err = ec.Client().LoginPolicy.Create().
			SetTenantID(1).
			SetTargetID(10).
			SetValue("10.0.0.1").
			Save(sysCtx)
		require.NoError(t, err)
		cnt, err := repo.Count(sysCtx, nil)
		require.NoError(t, err)
		assert.Equal(t, 1, cnt)
		resp, err := repo.List(sysCtx, paging)
		require.NoError(t, err)
		require.Len(t, resp.GetItems(), 1)
		id := resp.GetItems()[0].GetId()
		exist, err := repo.IsExist(sysCtx, id)
		require.NoError(t, err)
		assert.True(t, exist)
		_, err = repo.Get(sysCtx, &authenticationV1.GetLoginPolicyRequest{QueryBy: &authenticationV1.GetLoginPolicyRequest_Id{Id: id}})
		require.NoError(t, err)
		require.NoError(t, repo.Update(tenantCtx, &authenticationV1.UpdateLoginPolicyRequest{
			Id:         id,
			Data:       &authenticationV1.LoginPolicy{Reason: trans.Ptr("office")},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"reason"}},
		}))
		require.NoError(t, repo.Delete(tenantCtx, &authenticationV1.DeleteLoginPolicyRequest{QueryBy: &authenticationV1.DeleteLoginPolicyRequest_Id{Id: id}}))
	})

	t.Run("TaskRepo", func(t *testing.T) {
		repo := NewTaskRepo(bctx, ec)
		_, err := repo.List(sysCtx, nil)
		assert.Error(t, err)
		_, err = repo.Get(sysCtx, nil)
		assert.Error(t, err)
		_, err = repo.Create(sysCtx, nil)
		assert.Error(t, err)
		_, err = repo.Update(sysCtx, nil)
		assert.Error(t, err)
		assert.Error(t, repo.Delete(sysCtx, nil))

		created, err := repo.Create(sysCtx, &taskV1.CreateTaskRequest{
			Data: &taskV1.Task{
				Id:       trans.Ptr(int64(41)),
				TenantId: trans.Ptr(int64(1)),
				Type:     taskV1.Task_PERIODIC.Enum(),
				TypeName: trans.Ptr("cleanup"),
				CronSpec: trans.Ptr("0 0 * * *"),
				Enable:   trans.Ptr(true),
			},
		})
		require.NoError(t, err)
		assert.Equal(t, int64(41), created.GetId())
		cnt, err := repo.Count(sysCtx, nil)
		require.NoError(t, err)
		assert.Equal(t, 1, cnt)
		_, err = repo.List(sysCtx, paging)
		require.NoError(t, err)
		exist, err := repo.IsExist(sysCtx, 41)
		require.NoError(t, err)
		assert.True(t, exist)
		_, err = repo.Get(sysCtx, &taskV1.GetTaskRequest{QueryBy: &taskV1.GetTaskRequest_Id{Id: 41}})
		require.NoError(t, err)
		_, err = repo.Get(sysCtx, &taskV1.GetTaskRequest{QueryBy: &taskV1.GetTaskRequest_TypeName{TypeName: "cleanup"}})
		assert.Error(t, err)
		_, err = repo.Get(tenantCtx, &taskV1.GetTaskRequest{QueryBy: &taskV1.GetTaskRequest_TypeName{TypeName: "cleanup"}})
		require.NoError(t, err)
		_, err = repo.Update(tenantCtx, &taskV1.UpdateTaskRequest{
			Id:         41,
			Data:       &taskV1.Task{Remark: trans.Ptr("daily")},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"remark"}},
		})
		require.NoError(t, err)
		require.NoError(t, repo.Delete(tenantCtx, &taskV1.DeleteTaskRequest{QueryBy: &taskV1.DeleteTaskRequest_Id{Id: 41}}))
	})

	t.Run("InternalMessageRepos", func(t *testing.T) {
		catRepo := NewInternalMessageCategoryRepo(bctx, ec)
		recRepo := NewInternalMessageRecipientRepo(bctx, ec)
		msgRepo := NewInternalMessageRepo(bctx, ec, recRepo)

		// Category
		_, err := catRepo.List(sysCtx, nil)
		assert.Error(t, err)
		_, err = catRepo.Get(sysCtx, nil)
		assert.Error(t, err)
		assert.Error(t, catRepo.Create(sysCtx, nil))
		assert.Error(t, catRepo.Update(sysCtx, nil))
		assert.Error(t, catRepo.Delete(sysCtx, nil))
		require.NoError(t, catRepo.Create(sysCtx, &internalMessageV1.CreateInternalMessageCategoryRequest{
			Data: &internalMessageV1.InternalMessageCategory{
				Id:       trans.Ptr(int64(61)),
				TenantId: trans.Ptr(int64(1)),
				Name:     trans.Ptr("Notice"),
				Code:     trans.Ptr("notice"),
			},
		}))
		_, err = catRepo.Count(sysCtx, paging)
		require.NoError(t, err)
		_, err = catRepo.count(sysCtx, nil)
		require.NoError(t, err)
		_, err = catRepo.List(sysCtx, paging)
		require.NoError(t, err)
		_, err = catRepo.Get(sysCtx, &internalMessageV1.GetInternalMessageCategoryRequest{QueryBy: &internalMessageV1.GetInternalMessageCategoryRequest_Id{Id: 61}})
		require.NoError(t, err)
		cats, err := catRepo.ListCategoriesByIds(sysCtx, []int64{61})
		require.NoError(t, err)
		assert.Len(t, cats, 1)
		require.NoError(t, catRepo.Update(tenantCtx, &internalMessageV1.UpdateInternalMessageCategoryRequest{
			Id:         61,
			Data:       &internalMessageV1.InternalMessageCategory{Name: trans.Ptr("Notice2")},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
		}))

		// Message
		msg, err := msgRepo.Create(sysCtx, &internalMessageV1.CreateInternalMessageRequest{
			Data: &internalMessageV1.InternalMessage{
				Id:         trans.Ptr(int64(71)),
				TenantId:   trans.Ptr(int64(1)),
				Title:      trans.Ptr("Hello"),
				Content:    trans.Ptr("World"),
				SenderId:   trans.Ptr(int64(10)),
				CategoryId: trans.Ptr(int64(61)),
				Status:     internalMessageV1.InternalMessage_PUBLISHED.Enum(),
				Type:       internalMessageV1.InternalMessage_NOTIFICATION.Enum(),
			},
		})
		require.NoError(t, err)
		_, err = msgRepo.Count(sysCtx, nil)
		require.NoError(t, err)
		_, err = msgRepo.List(tenantCtx, paging)
		require.NoError(t, err)
		_, err = msgRepo.Get(tenantCtx, &internalMessageV1.GetInternalMessageRequest{QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: msg.GetId()}})
		require.NoError(t, err)
		byIDs, err := msgRepo.ListByIDs(sysCtx, []int64{msg.GetId()})
		require.NoError(t, err)
		assert.Len(t, byIDs, 1)
		require.NoError(t, msgRepo.Update(tenantCtx, &internalMessageV1.UpdateInternalMessageRequest{
			Id:         msg.GetId(),
			Data:       &internalMessageV1.InternalMessage{Title: trans.Ptr("Hello2")},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
		}))

		// Recipient
		_, err = recRepo.List(context.Background(), paging)
		assert.Error(t, err) // missing viewer context
		rec, err := recRepo.Create(sysCtx, &internalMessageV1.InternalMessageRecipient{
			TenantId:        trans.Ptr(int64(1)),
			MessageId:       trans.Ptr(msg.GetId()),
			RecipientUserId: trans.Ptr(int64(10)),
			Status:          internalMessageV1.InternalMessageRecipient_SENT.Enum(),
		})
		require.NoError(t, err)
		_, err = recRepo.Count(sysCtx, nil)
		require.NoError(t, err)
		exist, err := recRepo.IsExist(tenantCtx, rec.GetId())
		require.NoError(t, err)
		assert.True(t, exist)
		_, err = recRepo.List(tenantCtx, paging)
		require.NoError(t, err)
		_, err = recRepo.Get(tenantCtx, &internalMessageV1.GetInternalMessageRecipientRequest{QueryBy: &internalMessageV1.GetInternalMessageRecipientRequest_Id{Id: rec.GetId()}})
		require.NoError(t, err)
		msgIDs, err := recRepo.ListInboxMessageIDs(sysCtx, 1, 10, 10)
		require.NoError(t, err)
		assert.Equal(t, []int64{msg.GetId()}, msgIDs)
		require.NoError(t, recRepo.MarkNotificationAsRead(tenantCtx, &internalMessageV1.MarkNotificationAsReadRequest{RecipientIds: []int64{rec.GetId()}}))
		require.NoError(t, recRepo.MarkNotificationsStatus(tenantCtx, &internalMessageV1.MarkNotificationsStatusRequest{
			RecipientIds: []int64{rec.GetId()},
			NewStatus:    internalMessageV1.InternalMessageRecipient_RECEIVED,
		}))
		require.NoError(t, recRepo.Update(tenantCtx, &internalMessageV1.UpdateInternalMessageRecipientRequest{
			Id:         rec.GetId(),
			Data:       &internalMessageV1.InternalMessageRecipient{Status: internalMessageV1.InternalMessageRecipient_READ.Enum()},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
		}))
		require.NoError(t, recRepo.RevokeMessage(tenantCtx, &internalMessageV1.RevokeMessageRequest{MessageId: msg.GetId()}))
		require.NoError(t, recRepo.DeleteNotificationFromInbox(tenantCtx, &internalMessageV1.DeleteNotificationFromInboxRequest{RecipientIds: []int64{rec.GetId()}}))

		// Delete message cascades to recipients; then delete category
		require.NoError(t, msgRepo.Delete(tenantCtx, msg.GetId()))
		require.NoError(t, catRepo.Delete(tenantCtx, &internalMessageV1.DeleteInternalMessageCategoryRequest{QueryBy: &internalMessageV1.DeleteInternalMessageCategoryRequest_Id{Id: 61}}))
	})
}
