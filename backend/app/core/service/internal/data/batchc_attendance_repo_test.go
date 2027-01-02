package data

import (
	"context"
	"testing"
	"time"

	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	"go-wind-oa/app/core/service/internal/data/ent/attendancerecord"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func newBatchCAttendanceRepo(t *testing.T) *AttendanceRepo {
	t.Helper()
	return &AttendanceRepo{
		entClient: newPagingTestClient(t),
		log:       newPagingTestLogger(),
	}
}

func TestBatchCAttendanceRepoHelpers(t *testing.T) {
	if AttendanceRecordToDTO(nil) != nil {
		t.Fatalf("expected nil DTO for nil entity")
	}

	protoValues := []oaV1.AttendanceRecord_DayResult{
		oaV1.AttendanceRecord_NORMAL,
		oaV1.AttendanceRecord_LATE,
		oaV1.AttendanceRecord_EARLY_LEAVE,
		oaV1.AttendanceRecord_ABSENT,
		oaV1.AttendanceRecord_ON_LEAVE,
		oaV1.AttendanceRecord_PENDING,
	}
	for _, pv := range protoValues {
		entVal := dayResultToEntity(pv)
		if got := dayResultToProto(entVal); got != pv {
			t.Fatalf("dayResult roundtrip %v -> %v -> %v", pv, entVal, got)
		}
	}
	if dayResultToProto(attendancerecord.DayResult("UNKNOWN")) != oaV1.AttendanceRecord_PENDING {
		t.Fatalf("expected unknown DayResult to map to PENDING")
	}
	if holidayTypeToEntity(oaV1.Holiday_WORKDAY) != "WORKDAY" || holidayTypeToEntity(oaV1.Holiday_HOLIDAY) != "HOLIDAY" {
		t.Fatalf("holidayTypeToEntity mismatch")
	}
}

func TestBatchCAttendanceRepoRecords(t *testing.T) {
	repo := newBatchCAttendanceRepo(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())
	const tid = int64(8201)
	d1 := time.Date(2026, 5, 1, 0, 0, 0, 0, time.Local)
	d2 := time.Date(2026, 5, 2, 0, 0, 0, 0, time.Local)

	// Missing record returns nil, nil
	rec, err := repo.GetByUserDate(ctx, tid, 10, d1)
	if err != nil || rec != nil {
		t.Fatalf("GetByUserDate missing = %v, %v", rec, err)
	}

	// CreateCheckIn + GetByUserDate + SetCheckOut
	checkInAt := d1.Add(9 * time.Hour)
	rec, err = repo.CreateCheckIn(ctx, tid, 10, d1, checkInAt, 31.2, 121.5, "aa:bb")
	if err != nil || rec == nil {
		t.Fatalf("CreateCheckIn: %v, %v", rec, err)
	}
	checkOutAt := d1.Add(18 * time.Hour)
	if err := repo.SetCheckOut(ctx, tid, rec.ID, checkOutAt, 31.2, 121.5, "cc:dd", oaV1.AttendanceRecord_NORMAL); err != nil {
		t.Fatalf("SetCheckOut: %v", err)
	}
	got, err := repo.GetByUserDate(ctx, tid, 10, d1)
	if err != nil || got == nil {
		t.Fatalf("GetByUserDate after checkout: %v, %v", got, err)
	}
	dto := AttendanceRecordToDTO(got)
	if dto.GetDayResult() != oaV1.AttendanceRecord_NORMAL || dto.GetCheckInWifiBssid() != "aa:bb" || dto.GetCheckOutWifiBssid() != "cc:dd" {
		t.Fatalf("AttendanceRecordToDTO mismatch: %+v", dto)
	}

	// SettleMaterialize & SettlePending
	if err := repo.SettleMaterialize(ctx, tid, 11, d1, oaV1.AttendanceRecord_ABSENT, 1); err != nil {
		t.Fatalf("SettleMaterialize: %v", err)
	}
	if err := repo.SettlePending(ctx, tid, got.ID, oaV1.AttendanceRecord_LATE, 1); err != nil {
		t.Fatalf("SettlePending: %v", err)
	}

	// ListByUserRange
	rangeItems, err := repo.ListByUserRange(ctx, tid, 10, d1, d2)
	if err != nil || len(rangeItems) != 1 {
		t.Fatalf("ListByUserRange = %d, %v", len(rangeItems), err)
	}

	// ListByDate (all, user filter, paged with page<1)
	allItems, total, err := repo.ListByDate(ctx, tid, 0, d1, 0, 0)
	if err != nil || total != 2 || len(allItems) != 2 {
		t.Fatalf("ListByDate all: total=%d len=%d err=%v", total, len(allItems), err)
	}
	userItems, total, err := repo.ListByDate(ctx, tid, 11, d1, 0, 1)
	if err != nil || total != 1 || len(userItems) != 1 {
		t.Fatalf("ListByDate filtered: total=%d len=%d err=%v", total, len(userItems), err)
	}

	// ListUserIDs & ListTenantIDs (empty)
	if _, err := repo.ListUserIDs(ctx, tid); err != nil {
		t.Fatalf("ListUserIDs: %v", err)
	}
	if _, err := repo.ListTenantIDs(ctx); err != nil {
		t.Fatalf("ListTenantIDs: %v", err)
	}
}

func TestBatchCAttendanceRepoSettingAndHolidays(t *testing.T) {
	repo := newBatchCAttendanceRepo(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())
	const tid = int64(8202)

	// GetSetting auto-creates defaults
	setting, err := repo.GetSetting(ctx, tid)
	if err != nil || setting.GetWorkStartTime() != "09:00" || setting.GetWorkEndTime() != "18:00" {
		t.Fatalf("GetSetting default: %+v err=%v", setting, err)
	}
	if err := repo.UpdateSetting(ctx, tid, 1, "08:30", "17:30"); err != nil {
		t.Fatalf("UpdateSetting: %v", err)
	}
	setting, err = repo.GetSetting(ctx, tid)
	if err != nil || setting.GetWorkStartTime() != "08:30" || setting.GetWorkEndTime() != "17:30" {
		t.Fatalf("GetSetting updated: %+v err=%v", setting, err)
	}

	// Holidays
	date1 := time.Date(2026, 10, 1, 0, 0, 0, 0, time.Local)
	date2 := time.Date(2026, 10, 10, 0, 0, 0, 0, time.Local)
	if h, err := repo.GetHolidayByDate(ctx, tid, date1); err != nil || h != nil {
		t.Fatalf("GetHolidayByDate missing: %v, %v", h, err)
	}
	if err := repo.UpsertHoliday(ctx, tid, 1, date1, oaV1.Holiday_HOLIDAY, "National Day"); err != nil {
		t.Fatalf("UpsertHoliday insert: %v", err)
	}
	if err := repo.UpsertHoliday(ctx, tid, 1, date1, oaV1.Holiday_HOLIDAY, "National Day Updated"); err != nil {
		t.Fatalf("UpsertHoliday update: %v", err)
	}
	if err := repo.UpsertHoliday(ctx, tid, 1, date2, oaV1.Holiday_WORKDAY, "Makeup Workday"); err != nil {
		t.Fatalf("UpsertHoliday workday: %v", err)
	}

	holidays, err := repo.ListHolidays(ctx, tid, 2026)
	if err != nil || len(holidays) != 2 {
		t.Fatalf("ListHolidays = %d, %v", len(holidays), err)
	}
	if holidays[0].GetName() != "National Day Updated" || holidays[1].GetHolidayType() != oaV1.Holiday_WORKDAY {
		t.Fatalf("ListHolidays content mismatch: %+v", holidays)
	}
	if err := repo.DeleteHoliday(ctx, tid, holidays[0].GetId()); err != nil {
		t.Fatalf("DeleteHoliday: %v", err)
	}
	holidays, err = repo.ListHolidays(ctx, tid, 2026)
	if err != nil || len(holidays) != 1 {
		t.Fatalf("ListHolidays after delete = %d, %v", len(holidays), err)
	}
}
