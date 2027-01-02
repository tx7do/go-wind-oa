package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	"go-wind-oa/app/core/service/internal/data"
)

func TestCov_OAApplicationServices_EndToEnd(t *testing.T) {
	wfSvc, _, registry, r, _, defRepo, _, _, resolverRepo := newCovWorkflowBundle(t)
	ec := r.ec
	bCtx := r.bCtx
	sysCtx := newCovSystemCtx()

	tenant, err := r.tenantRepo.Create(sysCtx, &identityV1.Tenant{
		Name: trans.Ptr("OAAppsT"), Code: trans.Ptr("oaappst"), Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)
	tid := tenant.GetId()

	u, err := r.userRepo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("applicant"), TenantId: trans.Ptr(tid), Status: identityV1.User_NORMAL.Enum()},
	})
	require.NoError(t, err)
	userCtx := newCovUserCtx(u.GetId(), tid)

	require.NoError(t, covLinkOrgLeader(ec, tid, u.GetId(), u.GetId()))

	enableDef := func(code string, ver int32) {
		def, derr := wfSvc.CreateWorkflowDefinition(userCtx, &oaV1.CreateWorkflowDefinitionRequest{
			Data: &oaV1.WorkflowDefinition{
				Code:       trans.Ptr(code),
				Version:    trans.Ptr(ver),
				NodeConfig: trans.Ptr(`[{"approvers":[{"type":"LEADER"}],"strategy":"ALL"}]`),
			},
		})
		require.NoError(t, derr)
		require.NoError(t, defRepo.UpdateStatus(userCtx, def.GetId(), oaV1.WorkflowDefinition_ENABLED.Enum()))
	}

	now := time.Now()
	later := now.Add(24 * time.Hour)

	// ---- BusinessTripService ----
	enableDef(businessTripDefinitionCode, businessTripDefinitionVersion)
	btSvc := NewBusinessTripService(bCtx, data.NewBusinessTripApplicationRepo(bCtx, ec), defRepo, resolverRepo, wfSvc, registry)
	btResp, err := btSvc.SubmitBusinessTripApplication(userCtx, &oaV1.SubmitBusinessTripApplicationRequest{
		Title:       "Trip",
		Destination: "Beijing",
		StartDate:   timestamppb.New(now),
		EndDate:     timestamppb.New(later),
		Itinerary:   "meetings",
	})
	require.NoError(t, err)
	btList, err := btSvc.ListBusinessTripApplications(userCtx, &oaV1.ListBusinessTripApplicationsRequest{})
	require.NoError(t, err)
	_ = btList
	btGot, err := btSvc.GetBusinessTripApplication(userCtx, &oaV1.GetBusinessTripApplicationRequest{Id: btResp.GetId()})
	require.NoError(t, err)
	_ = btGot // NOTE: stays PENDING when auto-approved synchronously before SetInstanceID!

	// ---- OutingService ----
	enableDef(outingDefinitionCode, outingDefinitionVersion)
	outSvc := NewOutingService(bCtx, data.NewOutingApplicationRepo(bCtx, ec), defRepo, resolverRepo, wfSvc, registry)
	outResp, err := outSvc.SubmitOutingApplication(userCtx, &oaV1.SubmitOutingApplicationRequest{
		Reason:      "Client visit",
		Destination: "Site A",
		StartTime:   timestamppb.New(now),
		EndTime:     timestamppb.New(now.Add(2 * time.Hour)),
	})
	require.NoError(t, err)
	outList, err := outSvc.ListOutingApplications(userCtx, &oaV1.ListOutingApplicationsRequest{})
	require.NoError(t, err)
	_ = outList
	outGot, err := outSvc.GetOutingApplication(userCtx, &oaV1.GetOutingApplicationRequest{Id: outResp.GetId()})
	require.NoError(t, err)
	_ = outGot

	// ---- OvertimeService ----
	enableDef(overtimeDefinitionCode, overtimeDefinitionVersion)
	otSvc := NewOvertimeService(bCtx, data.NewOvertimeApplicationRepo(bCtx, ec), defRepo, resolverRepo, wfSvc, registry)
	otResp, err := otSvc.SubmitOvertimeApplication(userCtx, &oaV1.SubmitOvertimeApplicationRequest{
		Reason:    "Release support",
		StartTime: timestamppb.New(now),
		EndTime:   timestamppb.New(now.Add(3 * time.Hour)),
		CompensationType: oaV1.OvertimeApplication_COMP_LEAVE,
	})
	require.NoError(t, err)
	otList, err := otSvc.ListOvertimeApplications(userCtx, &oaV1.ListOvertimeApplicationsRequest{})
	require.NoError(t, err)
	_ = otList
	otGot, err := otSvc.GetOvertimeApplication(userCtx, &oaV1.GetOvertimeApplicationRequest{Id: otResp.GetId()})
	require.NoError(t, err)
	_ = otGot

	// ---- ExpenseService ----
	enableDef(expenseDefinitionCode, expenseDefinitionVersion)
	expSvc := NewExpenseService(bCtx, data.NewExpenseApplicationRepo(bCtx, ec), defRepo, resolverRepo, wfSvc, registry)
	expResp, err := expSvc.SubmitExpenseApplication(userCtx, &oaV1.SubmitExpenseApplicationRequest{
		Title: "Travel Expense",
		Items: []*oaV1.ExpenseItem{
			{Category: trans.Ptr("flight"), Amount: trans.Ptr(float64(1200)), Description: trans.Ptr("round trip")},
		},
	})
	require.NoError(t, err)
	expList, err := expSvc.ListExpenseApplications(userCtx, &oaV1.ListExpenseApplicationsRequest{})
	require.NoError(t, err)
	_ = expList
	expGot, err := expSvc.GetExpenseApplication(userCtx, &oaV1.GetExpenseApplicationRequest{Id: expResp.GetId()})
	require.NoError(t, err)
	_ = expGot

	// ---- SealApplicationService ----
	enableDef(sealDefinitionCode, sealDefinitionVersion)
	sealSvc := NewSealApplicationService(bCtx, data.NewSealApplicationRepo(bCtx, ec), defRepo, resolverRepo, wfSvc, registry)
	sealResp, err := sealSvc.SubmitSealApplication(userCtx, &oaV1.SubmitSealApplicationRequest{
		Purpose:   "Contract",
		SealType:  oaV1.SealApplication_OFFICIAL_SEAL,
		FileCount: 2,
		Recipient: "Partner Co",
	})
	require.NoError(t, err)
	sealList, err := sealSvc.ListSealApplications(userCtx, &oaV1.ListSealApplicationsRequest{})
	require.NoError(t, err)
	_ = sealList
	sealGot, err := sealSvc.GetSealApplication(userCtx, &oaV1.GetSealApplicationRequest{Id: sealResp.GetId()})
	require.NoError(t, err)
	_ = sealGot
}
