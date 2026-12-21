package data

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-oa/app/core/service/internal/data/ent"
	"go-wind-oa/app/core/service/internal/data/ent/leavebalance"

	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
)

type LeaveBalanceRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper
}

func NewLeaveBalanceRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
) *LeaveBalanceRepo {
	return &LeaveBalanceRepo{
		log:       ctx.NewLoggerHelper("leave-balance/repo/core-service"),
		entClient: entClient,
	}
}

func leaveBalanceToDTO(e *ent.LeaveBalance) *oaV1.LeaveBalance {
	if e == nil {
		return nil
	}
	dto := &oaV1.LeaveBalance{
		Id:          trans.Ptr(e.ID),
		UserId:      trans.Ptr(e.UserID),
		LeaveTypeId: trans.Ptr(e.LeaveTypeID),
		Year:        trans.Ptr(int32(e.Year)),
		TotalDays:   trans.Ptr(e.TotalDays),
		UsedDays:    trans.Ptr(e.UsedDays),
		TenantId:    e.TenantID,
	}
	dto.CreatedAt = timeutil.TimeToTimestamppb(e.CreatedAt)
	return dto
}

// Get 读取指定用户/类型/年度的额度，不存在返回 nil（无错误）。
func (r *LeaveBalanceRepo) Get(ctx context.Context, tid, userID, typeID int64, year int) (*oaV1.LeaveBalance, error) {
	entity, err := r.entClient.Client().LeaveBalance.Query().
		Where(
			leavebalance.TenantIDEQ(tid),
			leavebalance.UserIDEQ(userID),
			leavebalance.LeaveTypeIDEQ(typeID),
			leavebalance.YearEQ(year),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		r.log.Errorf("query leave balance failed: %s", err.Error())
		return nil, oaV1.ErrorInternalServerError("query leave balance failed")
	}
	return leaveBalanceToDTO(entity), nil
}

// Grant 授予/调整额度：存在则覆盖 total_days，不存在则创建。
func (r *LeaveBalanceRepo) Grant(ctx context.Context, tid, operatorID, userID, typeID int64, year int, totalDays float64) error {
	_, err := r.entClient.Client().LeaveBalance.Query().
		Where(
			leavebalance.TenantIDEQ(tid),
			leavebalance.UserIDEQ(userID),
			leavebalance.LeaveTypeIDEQ(typeID),
			leavebalance.YearEQ(year),
		).
		Only(ctx)
	if ent.IsNotFound(err) {
		if _, err := r.entClient.Client().LeaveBalance.Create().
			SetUserID(userID).
			SetLeaveTypeID(typeID).
			SetYear(year).
			SetTotalDays(totalDays).
			SetUsedDays(0).
			SetTenantID(tid).
			SetCreatedBy(operatorID).
			SetCreatedAt(time.Now()).
			Save(ctx); err != nil {
			r.log.Errorf("insert leave balance failed: %s", err.Error())
			return oaV1.ErrorInternalServerError("insert leave balance failed")
		}
		return nil
	}
	if err != nil {
		r.log.Errorf("query leave balance failed: %s", err.Error())
		return oaV1.ErrorInternalServerError("query leave balance failed")
	}

	if _, err := r.entClient.Client().LeaveBalance.Update().
		Where(
			leavebalance.TenantIDEQ(tid),
			leavebalance.UserIDEQ(userID),
			leavebalance.LeaveTypeIDEQ(typeID),
			leavebalance.YearEQ(year),
		).
		SetTotalDays(totalDays).
		SetUpdatedAt(time.Now()).
		SetUpdatedBy(operatorID).
		Save(ctx); err != nil {
		r.log.Errorf("update leave balance failed: %s", err.Error())
		return oaV1.ErrorInternalServerError("update leave balance failed")
	}
	return nil
}

// AddUsedDays 审批通过后扣减额度。额度不足时不做钳制（提交时已校验，此处容忍并发窗口）。
func (r *LeaveBalanceRepo) AddUsedDays(ctx context.Context, tid, userID, typeID int64, year int, days float64) error {
	if _, err := r.entClient.Client().LeaveBalance.Update().
		Where(
			leavebalance.TenantIDEQ(tid),
			leavebalance.UserIDEQ(userID),
			leavebalance.LeaveTypeIDEQ(typeID),
			leavebalance.YearEQ(year),
		).
		AddUsedDays(days).
		SetUpdatedAt(time.Now()).
		Save(ctx); err != nil {
		r.log.Errorf("deduct leave balance failed: %s", err.Error())
		return oaV1.ErrorInternalServerError("deduct leave balance failed")
	}
	return nil
}

// List 查询额度。userID==0 时查全部（admin）。
func (r *LeaveBalanceRepo) List(ctx context.Context, tid, userID int64, year int, page, pageSize int32) ([]*oaV1.LeaveBalance, int, error) {
	query := r.entClient.Client().LeaveBalance.Query().
		Where(
			leavebalance.TenantIDEQ(tid),
			leavebalance.YearEQ(year),
		)
	if userID != 0 {
		query = query.Where(leavebalance.UserIDEQ(userID))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		r.log.Errorf("count leave balances failed: %s", err.Error())
		return nil, 0, oaV1.ErrorInternalServerError("count leave balances failed")
	}
	// 不传分页参数=不限页；否则按 page/pageSize 切片
	if pageSize > 0 {
		if page < 1 {
			page = 1
		}
		query = query.Offset((int(page) - 1) * int(pageSize)).Limit(int(pageSize))
	}
	entities, err := query.Order(ent.Desc(leavebalance.FieldID)).All(ctx)
	if err != nil {
		r.log.Errorf("list leave balances failed: %s", err.Error())
		return nil, 0, oaV1.ErrorInternalServerError("list leave balances failed")
	}
	items := make([]*oaV1.LeaveBalance, 0, len(entities))
	for _, e := range entities {
		items = append(items, leaveBalanceToDTO(e))
	}
	return items, total, nil
}

// ListUnCarriedByType 查某类型某年度尚未结转的额度行（carried_at 为空）。
func (r *LeaveBalanceRepo) ListUnCarriedByType(ctx context.Context, tid, typeID int64, year int) ([]*ent.LeaveBalance, error) {
	rows, err := r.entClient.Client().LeaveBalance.Query().
		Where(
			leavebalance.TenantIDEQ(tid),
			leavebalance.LeaveTypeIDEQ(typeID),
			leavebalance.YearEQ(year),
			leavebalance.CarriedAtIsNil(),
		).
		All(ctx)
	if err != nil {
		r.log.Errorf("list uncarried leave balances failed: %s", err.Error())
		return nil, oaV1.ErrorInternalServerError("list uncarried leave balances failed")
	}
	return rows, nil
}

// MarkCarried 标记某额度行已完成结转（幂等戳）。
func (r *LeaveBalanceRepo) MarkCarried(ctx context.Context, tid, id int64) error {
	if _, err := r.entClient.Client().LeaveBalance.Update().
		Where(
			leavebalance.TenantIDEQ(tid),
			leavebalance.IDEQ(id),
		).
		SetCarriedAt(time.Now()).
		SetUpdatedAt(time.Now()).
		Save(ctx); err != nil {
		r.log.Errorf("mark leave balance carried failed: %s", err.Error())
		return oaV1.ErrorInternalServerError("mark leave balance carried failed")
	}
	return nil
}

// AddTotalDays 在指定年度额度上叠加天数：存在则累加，不存在则创建（结转写入用）。
func (r *LeaveBalanceRepo) AddTotalDays(ctx context.Context, tid, operatorID, userID, typeID int64, year int, days float64) error {
	_, err := r.entClient.Client().LeaveBalance.Query().
		Where(
			leavebalance.TenantIDEQ(tid),
			leavebalance.UserIDEQ(userID),
			leavebalance.LeaveTypeIDEQ(typeID),
			leavebalance.YearEQ(year),
		).
		Only(ctx)
	if ent.IsNotFound(err) {
		if _, err := r.entClient.Client().LeaveBalance.Create().
			SetUserID(userID).
			SetLeaveTypeID(typeID).
			SetYear(year).
			SetTotalDays(days).
			SetUsedDays(0).
			SetTenantID(tid).
			SetCreatedBy(operatorID).
			SetCreatedAt(time.Now()).
			Save(ctx); err != nil {
			r.log.Errorf("insert carryover leave balance failed: %s", err.Error())
			return oaV1.ErrorInternalServerError("insert carryover leave balance failed")
		}
		return nil
	}
	if err != nil {
		r.log.Errorf("query leave balance for carryover failed: %s", err.Error())
		return oaV1.ErrorInternalServerError("query leave balance for carryover failed")
	}
	if _, err := r.entClient.Client().LeaveBalance.Update().
		Where(
			leavebalance.TenantIDEQ(tid),
			leavebalance.UserIDEQ(userID),
			leavebalance.LeaveTypeIDEQ(typeID),
			leavebalance.YearEQ(year),
		).
		AddTotalDays(days).
		SetUpdatedAt(time.Now()).
		SetUpdatedBy(operatorID).
		Save(ctx); err != nil {
		r.log.Errorf("add carryover leave balance failed: %s", err.Error())
		return oaV1.ErrorInternalServerError("add carryover leave balance failed")
	}
	return nil
}
