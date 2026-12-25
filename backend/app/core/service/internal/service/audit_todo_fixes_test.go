package service

import (
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	"go-wind-oa/app/core/service/internal/data"
)

func TestAttendanceService_UpsertValidation(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newServiceTestBootstrapCtx()
	svc := &AttendanceService{
		log:          log.NewHelper(log.DefaultLogger),
		geofenceRepo: data.NewGeofenceRepo(bCtx, ec),
		wifiRepo:     data.NewWifiFingerprintRepo(bCtx, ec),
	}
	userCtx := newUserCtx(1, 100)

	// 地理围栏：空名称与非正半径必须被拒
	_, err := svc.UpsertGeofence(userCtx, &oaV1.Geofence{Name: trans.Ptr("   "), RadiusMeters: trans.Ptr(float64(100))})
	require.Error(t, err)
	_, err = svc.UpsertGeofence(userCtx, &oaV1.Geofence{Name: trans.Ptr("HQ"), RadiusMeters: trans.Ptr(float64(0))})
	require.Error(t, err)
	_, err = svc.UpsertGeofence(userCtx, &oaV1.Geofence{Name: trans.Ptr("HQ"), RadiusMeters: trans.Ptr(float64(-10))})
	require.Error(t, err)
	// 合法围栏通过
	_, err = svc.UpsertGeofence(userCtx, &oaV1.Geofence{
		Name:         trans.Ptr("HQ"),
		Latitude:     trans.Ptr(float64(39.9)),
		Longitude:    trans.Ptr(float64(116.4)),
		RadiusMeters: trans.Ptr(float64(200)),
	})
	assert.NoError(t, err)

	// Wi-Fi：空 BSSID 必须被拒
	_, err = svc.UpsertWifiFingerprint(userCtx, &oaV1.WifiFingerprint{Ssid: trans.Ptr("Office"), Bssid: trans.Ptr("  ")})
	require.Error(t, err)
	// 合法 Wi-Fi 通过
	_, err = svc.UpsertWifiFingerprint(userCtx, &oaV1.WifiFingerprint{Ssid: trans.Ptr("Office"), Bssid: trans.Ptr("AA:BB:CC:DD:EE:FF")})
	assert.NoError(t, err)
}
