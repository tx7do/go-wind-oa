package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/hibiken/asynq"
	"github.com/minio/minio-go/v7"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-oa/api/gen/go/internal_message/service/v1"
	storageV1 "go-wind-oa/api/gen/go/storage/service/v1"
	taskV1 "go-wind-oa/api/gen/go/task/service/v1"
	"go-wind-oa/app/core/service/internal/data"
	"go-wind-oa/pkg/task"
)

type covFakeTokenLookup struct {
	tokens []string
}

func (f covFakeTokenLookup) GetAccessTokens(_ context.Context, _ authenticationV1.ClientType, _ int64) []string {
	return f.tokens
}

type covFakeScheduler struct {
	types   []string
	removed []string
	started []string
}

func (f *covFakeScheduler) TaskTypeExists(taskType string) bool { return true }
func (f *covFakeScheduler) GetRegisteredTaskTypes() []string   { return f.types }
func (f *covFakeScheduler) NewTask(typeName string, _ any, _ ...asynq.Option) error {
	f.started = append(f.started, typeName)
	return nil
}
func (f *covFakeScheduler) NewWaitResultTask(typeName string, _ any, _ ...asynq.Option) error {
	f.started = append(f.started, typeName)
	return nil
}
func (f *covFakeScheduler) NewPeriodicTask(_, typeName string, _ any, _ ...asynq.Option) (string, error) {
	f.started = append(f.started, typeName)
	return "id-" + typeName, nil
}
func (f *covFakeScheduler) RemovePeriodicTask(id string) error {
	f.removed = append(f.removed, id)
	return nil
}
func (f *covFakeScheduler) RemoveAllPeriodicTask() {}

func TestCov_InternalMessageAndRecipient_Full(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newCovBootstrapCtx()
	r := newCovCoreRepos(ec, bCtx)

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	recRepo := data.NewInternalMessageRecipientRepo(bCtx, ec)
	msgRepo := data.NewInternalMessageRepo(bCtx, ec, recRepo)
	catRepo := data.NewInternalMessageCategoryRepo(bCtx, ec)

	msgSvc := NewInternalMessageService(bCtx, msgRepo, catRepo, recRepo, r.userRepo, covFakeTokenLookup{tokens: []string{"tok1"}}, rdb)
	recSvc := NewInternalMessageRecipientService(bCtx, msgRepo, recRepo)

	sysCtx := newCovSystemCtx()
	// Create tenant & users
	tenant, err := r.tenantRepo.Create(sysCtx, &identityV1.Tenant{
		Name: trans.Ptr("MsgT"), Code: trans.Ptr("msgt"), Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)
	tid := tenant.GetId()

	u1, err := r.userRepo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("sender"), TenantId: trans.Ptr(tid), Status: identityV1.User_NORMAL.Enum()},
	})
	require.NoError(t, err)
	u2, err := r.userRepo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("recv"), TenantId: trans.Ptr(tid), Status: identityV1.User_NORMAL.Enum()},
	})
	require.NoError(t, err)

	// Create category
	err = catRepo.Create(sysCtx, &internalMessageV1.CreateInternalMessageCategoryRequest{
		Data: &internalMessageV1.InternalMessageCategory{Name: trans.Ptr("System"), Code: trans.Ptr("sys"), IsEnabled: trans.Ptr(true)},
	})
	require.NoError(t, err)
	cats, err := catRepo.List(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	catID := cats.GetItems()[0].GetId()

	// CRUD message
	_, err = msgSvc.CreateMessage(sysCtx, nil)
	require.Error(t, err)
	_, err = msgSvc.UpdateMessage(sysCtx, nil)
	require.Error(t, err)

	created, err := msgSvc.CreateMessage(sysCtx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:      trans.Ptr("Hello"),
			Content:    trans.Ptr("World"),
			CategoryId: trans.Ptr(catID),
			Status:     internalMessageV1.InternalMessage_PUBLISHED.Enum(),
			Type:       internalMessageV1.InternalMessage_NOTIFICATION.Enum(),
		},
	})
	require.NoError(t, err)
	msgID := created.GetId()

	listResp, err := msgSvc.ListMessage(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.NotEmpty(t, listResp.GetItems())
	assert.Equal(t, "System", listResp.GetItems()[0].GetCategoryName())

	got, err := msgSvc.GetMessage(sysCtx, &internalMessageV1.GetInternalMessageRequest{
		QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: msgID},
	})
	require.NoError(t, err)
	assert.Equal(t, "System", got.GetCategoryName())

	_, err = msgSvc.UpdateMessage(sysCtx, &internalMessageV1.UpdateInternalMessageRequest{
		Id:   msgID,
		Data: &internalMessageV1.InternalMessage{Id: trans.Ptr(msgID), Title: trans.Ptr("Hello2")},
	})
	require.NoError(t, err)

	// SendMessage guards & paths
	_, err = msgSvc.SendMessage(sysCtx, nil)
	require.Error(t, err)
	_, err = msgSvc.SendMessage(newCovUserCtx(0, tid), &internalMessageV1.SendMessageRequest{Title: trans.Ptr("x")})
	require.Error(t, err)

	senderCtx := newCovUserCtx(u1.GetId(), tid)
	// Send to specific recipient
	sr1, err := msgSvc.SendMessage(senderCtx, &internalMessageV1.SendMessageRequest{
		Title:           trans.Ptr("Direct"),
		Content:         "Hi u2",
		Type:            internalMessageV1.InternalMessage_NOTIFICATION,
		RecipientUserId: u2.Id,
	})
	require.NoError(t, err)
	require.NotZero(t, sr1.GetMessageId())

	// Send to multiple target users
	_, err = msgSvc.SendMessage(senderCtx, &internalMessageV1.SendMessageRequest{
		Title:         trans.Ptr("Multi"),
		Content:       "Hi all listed",
		Type:          internalMessageV1.InternalMessage_NOTIFICATION,
		TargetUserIds: []int64{u2.GetId(), 99999},
	})
	require.NoError(t, err)

	// Send to target_all
	_, err = msgSvc.SendMessage(senderCtx, &internalMessageV1.SendMessageRequest{
		Title:     trans.Ptr("Broadcast"),
		Content:   "All users",
		Type:      internalMessageV1.InternalMessage_NOTIFICATION,
		TargetAll: trans.Ptr(true),
	})
	require.NoError(t, err)

	// ListMyMessages
	_, err = msgSvc.ListMyMessages(sysCtx, &internalMessageV1.ListMyMessagesRequest{})
	require.Error(t, err)
	u2Ctx := newCovUserCtx(u2.GetId(), tid)
	myMsgs, err := msgSvc.ListMyMessages(u2Ctx, &internalMessageV1.ListMyMessagesRequest{Limit: trans.Ptr(int32(0))})
	require.NoError(t, err)
	assert.NotEmpty(t, myMsgs.GetItems())

	// InternalMessageRecipientService
	_, err = recSvc.Create(sysCtx, nil)
	require.Error(t, err)
	recCreated, err := recSvc.Create(sysCtx, &internalMessageV1.CreateInternalMessageRecipientRequest{
		Data: &internalMessageV1.InternalMessageRecipient{
			MessageId:       trans.Ptr(msgID),
			RecipientUserId: u2.Id,
			Status:          internalMessageV1.InternalMessageRecipient_SENT.Enum(),
		},
	})
	require.NoError(t, err)

	inbox, err := recSvc.ListUserInbox(u2Ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.NotEmpty(t, inbox.GetItems())

	_, err = recSvc.MarkNotificationAsRead(u2Ctx, &internalMessageV1.MarkNotificationAsReadRequest{
		UserId:       u2.GetId(),
		RecipientIds: []int64{recCreated.GetId()},
	})
	require.NoError(t, err)

	_, err = recSvc.MarkNotificationsStatus(u2Ctx, &internalMessageV1.MarkNotificationsStatusRequest{
		UserId:       u2.GetId(),
		RecipientIds: []int64{recCreated.GetId()},
		NewStatus:    internalMessageV1.InternalMessageRecipient_READ,
	})
	require.NoError(t, err)

	_, err = recSvc.DeleteNotificationFromInbox(u2Ctx, &internalMessageV1.DeleteNotificationFromInboxRequest{
		UserId:       u2.GetId(),
		RecipientIds: []int64{recCreated.GetId()},
	})
	require.NoError(t, err)

	// RevokeMessage: forbidden for non-sender, allowed for sender
	_, err = msgSvc.RevokeMessage(u2Ctx, &internalMessageV1.RevokeMessageRequest{
		MessageId: sr1.GetMessageId(),
		UserId:    u1.GetId(),
	})
	require.Error(t, err)
	_, err = msgSvc.RevokeMessage(senderCtx, &internalMessageV1.RevokeMessageRequest{
		MessageId: sr1.GetMessageId(),
		UserId:    u1.GetId(),
	})
	require.NoError(t, err)

	// DeleteMessage
	_, err = msgSvc.DeleteMessage(sysCtx, &internalMessageV1.DeleteInternalMessageRequest{QueryBy: &internalMessageV1.DeleteInternalMessageRequest_Id{Id: msgID}})
	require.NoError(t, err)
}

func TestCov_TaskService_Full(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newCovBootstrapCtx()
	r := newCovCoreRepos(ec, bCtx)
	taskRepo := data.NewTaskRepo(bCtx, ec)
	svc := NewTaskService(bCtx, taskRepo, r.userRepo)
	ctx := newCovSystemCtx()

	// Without scheduler
	_, err := svc.ListTaskTypeName(ctx, &emptypb.Empty{})
	require.Error(t, err)
	_, err = svc.StopAllTask(ctx, &emptypb.Empty{})
	require.Error(t, err)
	_, err = svc.RestartAllTask(ctx, &emptypb.Empty{})
	require.Error(t, err)

	sched := &covFakeScheduler{types: []string{"job:a", "job:b"}}
	svc.RegisterTaskScheduler(sched)

	typesResp, err := svc.ListTaskTypeName(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, []string{"job:a", "job:b"}, typesResp.GetTypeNames())

	// Validation
	_, err = svc.Create(ctx, nil)
	require.Error(t, err)
	_, err = svc.Create(ctx, &taskV1.CreateTaskRequest{Data: &taskV1.Task{}})
	require.Error(t, err)
	_, err = svc.Create(ctx, &taskV1.CreateTaskRequest{Data: &taskV1.Task{TypeName: trans.Ptr("p1"), Type: taskV1.Task_PERIODIC.Enum()}})
	require.Error(t, err)
	_, err = svc.Update(ctx, nil)
	require.Error(t, err)
	_, err = svc.Delete(ctx, nil)
	require.Error(t, err)

	// Create periodic, delay, wait_result tasks with options
	now := time.Now()
	_, err = svc.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			TypeName:    trans.Ptr("job:periodic"),
			Type:        taskV1.Task_PERIODIC.Enum(),
			CronSpec:    trans.Ptr("*/5 * * * *"),
			Enable:      trans.Ptr(true),
			TaskPayload: trans.Ptr(`{"k":"v"}`),
			TaskOptions: &taskV1.TaskOption{
				MaxRetry:  trans.Ptr(uint32(3)),
				Timeout:   durationpb.New(time.Minute),
				Deadline:  timestamppb.New(now.Add(time.Hour)),
				ProcessIn: durationpb.New(time.Second),
				ProcessAt: timestamppb.New(now.Add(time.Minute)),
				UniqueTtl: durationpb.New(time.Minute),
				Retention: durationpb.New(time.Hour),
				Group:     trans.Ptr("default"),
				TaskId:    trans.Ptr("tid-1"),
			},
		},
	})
	require.NoError(t, err)

	_, err = svc.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			TypeName: trans.Ptr("job:delay"),
			Type:     taskV1.Task_DELAY.Enum(),
			Enable:   trans.Ptr(true),
		},
	})
	require.NoError(t, err)

	_, err = svc.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			TypeName: trans.Ptr("job:wait"),
			Type:     taskV1.Task_WAIT_RESULT.Enum(),
			Enable:   trans.Ptr(true),
		},
	})
	require.NoError(t, err)

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, listResp.GetItems(), 3)

	pTask := listResp.GetItems()[0]
	got, err := svc.Get(ctx, &taskV1.GetTaskRequest{QueryBy: &taskV1.GetTaskRequest_Id{Id: pTask.GetId()}})
	require.NoError(t, err)
	assert.NotEmpty(t, got.GetTypeName())

	// Update periodic task
	_, err = svc.Update(ctx, &taskV1.UpdateTaskRequest{
		Id: pTask.GetId(),
		Data: &taskV1.Task{
			Id:       pTask.Id,
			TypeName: pTask.TypeName,
			Type:     pTask.Type,
			CronSpec: pTask.CronSpec,
			Enable:   trans.Ptr(true),
		},
	})
	require.NoError(t, err)

	// ControlTask: Restart, Stop, Start, unknown
	ctrlCtx := newCovUserCtx(1, 0)
	_ = ctrlCtx
	_, err = svc.ControlTask(ctx, &taskV1.ControlTaskRequest{TypeName: "job:periodic", ControlType: taskV1.ControlTaskRequest_Restart})
	_ = err
	_, err = svc.ControlTask(ctx, &taskV1.ControlTaskRequest{TypeName: "job:periodic", ControlType: taskV1.ControlTaskRequest_Stop})
	_ = err
	_, err = svc.ControlTask(ctx, &taskV1.ControlTaskRequest{TypeName: "job:periodic", ControlType: taskV1.ControlTaskRequest_Start})
	_ = err
	_, err = svc.ControlTask(ctx, &taskV1.ControlTaskRequest{TypeName: "job:periodic", ControlType: taskV1.ControlTaskRequest_ControlType(99)})
	require.Error(t, err)

	// StartAll / StopAll / RestartAll
	_, err = svc.StartAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = svc.StopAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	rr, err := svc.RestartAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int32(3), rr.GetCount())

	// AsyncBackup
	err = svc.AsyncBackup("backup", &task.BackupTaskData{Name: "db"})
	require.NoError(t, err)

	// Delete
	_, err = svc.Delete(ctx, &taskV1.DeleteTaskRequest{QueryBy: &taskV1.DeleteTaskRequest_Id{Id: pTask.GetId()}})
	require.NoError(t, err)
}

func TestCov_FileTransferService_Full(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newCovBootstrapCtx()
	fileRepo := data.NewFileRepo(bCtx, ec)
	svc := NewFileTransferService(bCtx, nil, fileRepo)
	ctx := newCovSystemCtx()

	// UploadFile guards
	_, err := svc.UploadFile(ctx, nil)
	require.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{})
	require.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_Presign{}})
	require.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_File{}})
	require.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Source:        &storageV1.UploadFileRequest_File{},
	})
	require.Error(t, err) // nil reader

	// recordFile directly
	fid, err := svc.recordFile(ctx, 1, 2, "report.pdf", minio.UploadInfo{
		Bucket: "docs",
		Key:    "2026/01/report.pdf",
		Size:   1024,
	}, "https://cdn.example/report.pdf")
	require.NoError(t, err)
	require.NotZero(t, fid)

	// DownloadFile guards
	_, err = svc.DownloadFile(ctx, nil)
	require.Error(t, err)
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{})
	require.Error(t, err)
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 99999},
	})
	require.Error(t, err)
	// downloadFileFromURL blocks loopback SSRF
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer ts.Close()
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: ts.URL},
	})
	require.Error(t, err)
}
