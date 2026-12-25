package service

import (
	"math"
	"testing"
)

func TestHaversineMeters(t *testing.T) {
	// 同一点距离为 0
	if d := haversineMeters(39.9042, 116.4074, 39.9042, 116.4074); d != 0 {
		t.Fatalf("same point distance = %v, want 0", d)
	}
	// 北京天安门到故宫午门附近大约 600~1000 米
	d := haversineMeters(39.9087, 116.3975, 39.9163, 116.3972)
	if d < 700 || d > 1000 {
		t.Fatalf("Tiananmen->Meridian Gate distance = %v m, out of expected range", d)
	}
	// 对称性
	dRev := haversineMeters(39.9163, 116.3972, 39.9087, 116.3975)
	if math.Abs(d-dRev) > 1e-6 {
		t.Fatalf("haversine not symmetric: %v vs %v", d, dRev)
	}
}

func TestWgs84ToGcj02(t *testing.T) {
	// 中国境外坐标保持不变
	lat, lon := 40.7128, -74.0060 // New York
	gLat, gLon := wgs84ToGcj02(lat, lon)
	if gLat != lat || gLon != lon {
		t.Fatalf("out of China coord mutated: (%v,%v) -> (%v,%v)", lat, lon, gLat, gLon)
	}
	if !outOfChina(lat, lon) {
		t.Fatal("New York should be outOfChina")
	}

	// 中国境内坐标有确定性偏移（通常数百米量级）
	bjLat, bjLon := 39.9042, 116.4074
	if outOfChina(bjLat, bjLon) {
		t.Fatal("Beijing should be inside China")
	}
	gLat, gLon = wgs84ToGcj02(bjLat, bjLon)
	if gLat == bjLat || gLon == bjLon {
		t.Fatalf("Beijing coord should be shifted: (%v,%v)", gLat, gLon)
	}
	shift := haversineMeters(bjLat, bjLon, gLat, gLon)
	if shift < 100 || shift > 1000 {
		t.Fatalf("Beijing WGS84->GCJ02 shift = %v m, out of expected range", shift)
	}
}
