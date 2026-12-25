package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func TestOtherOARepos_CRUDAndTenantIsolation(t *testing.T) {
	ec := newPagingTestClient(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())
	now := time.Now().Truncate(time.Second)

	const tid = int64(90)
	const otherTid = int64(91)
	const uid = int64(10)

	// ---- BusinessTripApplicationRepo ----
	btRepo := &BusinessTripApplicationRepo{entClient: ec, log: newPagingTestLogger()}
	btID, err := btRepo.Create(ctx, tid, uid, "出差", "深圳", now, now.Add(24*time.Hour), "洽谈")
	require.NoError(t, err)
	btDTO, err := btRepo.Get(ctx, tid, btID)
	require.NoError(t, err)
	assert.Equal(t, "深圳", btDTO.GetDestination())
	assert.Equal(t, oaV1.BusinessTripApplication_PENDING, btDTO.GetTripStatus())
	_, err = btRepo.Get(ctx, otherTid, btID)
	require.Error(t, err)
	require.NoError(t, btRepo.UpdateStatus(ctx, tid, btID, oaV1.BusinessTripApplication_APPROVED))
	btDTO, err = btRepo.Get(ctx, tid, btID)
	require.NoError(t, err)
	assert.Equal(t, oaV1.BusinessTripApplication_APPROVED, btDTO.GetTripStatus())

	// ---- OutingApplicationRepo ----
	outRepo := &OutingApplicationRepo{entClient: ec, log: newPagingTestLogger()}
	outID, err := outRepo.Create(ctx, tid, uid, "拜访", "客户公司", now, now.Add(2*time.Hour))
	require.NoError(t, err)
	outDTO, err := outRepo.Get(ctx, tid, outID)
	require.NoError(t, err)
	assert.Equal(t, "拜访", outDTO.GetReason())
	_, err = outRepo.Get(ctx, otherTid, outID)
	require.Error(t, err)
	require.NoError(t, outRepo.UpdateStatus(ctx, tid, outID, oaV1.OutingApplication_REJECTED))
	outDTO, err = outRepo.Get(ctx, tid, outID)
	require.NoError(t, err)
	assert.Equal(t, oaV1.OutingApplication_REJECTED, outDTO.GetOutingStatus())

	// ---- OvertimeApplicationRepo ----
	otRepo := &OvertimeApplicationRepo{entClient: ec, log: newPagingTestLogger()}
	otID, err := otRepo.Create(ctx, tid, uid, "发版", now, now.Add(3*time.Hour), oaV1.OvertimeApplication_OVERTIME_PAY)
	require.NoError(t, err)
	otDTO, err := otRepo.Get(ctx, tid, otID)
	require.NoError(t, err)
	assert.Equal(t, oaV1.OvertimeApplication_OVERTIME_PAY, otDTO.GetCompensationType())
	_, err = otRepo.Get(ctx, otherTid, otID)
	require.Error(t, err)
	require.NoError(t, otRepo.UpdateStatus(ctx, tid, otID, oaV1.OvertimeApplication_WITHDRAWN))
	otDTO, err = otRepo.Get(ctx, tid, otID)
	require.NoError(t, err)
	assert.Equal(t, oaV1.OvertimeApplication_WITHDRAWN, otDTO.GetOvertimeStatus())

	// ---- SealApplicationRepo ----
	sealRepo := &SealApplicationRepo{entClient: ec, log: newPagingTestLogger()}
	sealID, err := sealRepo.Create(ctx, tid, uid, "签署合同", oaV1.SealApplication_CONTRACT_SEAL, 3, "甲方")
	require.NoError(t, err)
	sealDTO, err := sealRepo.Get(ctx, tid, sealID)
	require.NoError(t, err)
	assert.Equal(t, oaV1.SealApplication_CONTRACT_SEAL, sealDTO.GetSealType())
	assert.Equal(t, int32(3), sealDTO.GetFileCount())
	_, err = sealRepo.Get(ctx, otherTid, sealID)
	require.Error(t, err)
	require.NoError(t, sealRepo.UpdateStatus(ctx, tid, sealID, oaV1.SealApplication_APPROVED))
	sealDTO, err = sealRepo.Get(ctx, tid, sealID)
	require.NoError(t, err)
	assert.Equal(t, oaV1.SealApplication_APPROVED, sealDTO.GetSealStatus())
}
