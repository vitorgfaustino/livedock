package web

import (
	"testing"
	"time"

	"github.com/livedock/livedock/server/internal/model"
)

func TestClassifyDeviceUpdate(t *testing.T) {
	now := time.Now()
	revoked := now
	published := &model.AndroidUpdate{VersionCode: 5, MinSDK: 31}
	for name, test := range map[string]struct {
		device model.Device
		want   model.DeviceUpdateClass
	}{
		"no telemetry":      {model.Device{}, model.DeviceClassUnreported},
		"no version":        {model.Device{AndroidVersion: "12", AndroidSDK: 31}, model.DeviceClassUnreported},
		"no published":      {model.Device{InstalledVersionCode: 4, InstalledVersionName: "1.4"}, model.DeviceClassNoRelease},
		"development build": {model.Device{InstalledVersionCode: 4, InstalledVersionName: "1.4-debug"}, model.DeviceClassDevelopment},
		"same code":         {model.Device{InstalledVersionCode: 5, InstalledVersionName: "1.5"}, model.DeviceClassUpToDate},
		"older code":        {model.Device{InstalledVersionCode: 4, InstalledVersionName: "1.4", AndroidSDK: 34}, model.DeviceClassAvailable},
		"newer code":        {model.Device{InstalledVersionCode: 6, InstalledVersionName: "1.6"}, model.DeviceClassSuperseded},
		"incompatible":      {model.Device{InstalledVersionCode: 4, InstalledVersionName: "1.4", AndroidSDK: 30}, model.DeviceClassIncompatible},
		"revoked":           {model.Device{InstalledVersionCode: 4, RevokedAt: &revoked}, model.DeviceClassRevoked},
	} {
		t.Run(name, func(t *testing.T) {
			var recommended *model.AndroidUpdate
			if name != "no published" && name != "no telemetry" && name != "no version" {
				recommended = published
			}
			if got := model.ClassifyDeviceUpdate(test.device, recommended); got != test.want {
				t.Fatalf("class = %v, want %v", got, test.want)
			}
		})
	}
}

func TestUpdateSummarySeparatesNoReleaseFromNoTelemetry(t *testing.T) {
	devices := []model.DeviceSummary{
		{Device: model.Device{InstalledVersionCode: 4, InstalledVersionName: "1.4"}},
		{Device: model.Device{InstalledVersionCode: 5, InstalledVersionName: "1.5"}},
		{Device: model.Device{}},
	}
	summary := summarizeDeviceUpdates(devices, nil)
	if summary.NoRelease != 2 || summary.Unknown != 1 || summary.UpToDate != 0 || summary.Outdated != 0 {
		t.Fatalf("unexpected no-release summary: %+v", summary)
	}
	summary = summarizeDeviceUpdates(devices, &model.AndroidUpdate{VersionCode: 5, MinSDK: 31})
	if summary.Outdated != 1 || summary.UpToDate != 1 || summary.Unknown != 1 || summary.NoRelease != 0 {
		t.Fatalf("unexpected published summary: %+v", summary)
	}
	summary = summarizeDeviceUpdates([]model.DeviceSummary{
		{Device: model.Device{InstalledVersionCode: 6, InstalledVersionName: "1.6"}},
		{Device: model.Device{InstalledVersionCode: 4, InstalledVersionName: "1.4", AndroidSDK: 30}},
	}, &model.AndroidUpdate{VersionCode: 5, MinSDK: 31})
	if summary.Superseded != 1 || summary.Incompatible != 1 || summary.Outdated != 0 {
		t.Fatalf("unexpected superior/incompatible summary: %+v", summary)
	}
}

func TestDeviceUpdateViewLabelsAndRevocation(t *testing.T) {
	recommended := &model.AndroidUpdate{VersionCode: 5, MinSDK: 31}
	view := toDeviceUpdateView(model.DeviceSummary{Device: model.Device{
		InstalledVersionCode: 4, InstalledVersionName: "1.4", AndroidVersion: "12", AndroidSDK: 34,
	}}, recommended)
	if view.InstalledLabel != "1.4" || view.InstalledVersionCode != 4 || view.UpdateStatusLabel != "Atualização disponível" || view.UpdateBadge != "warn" {
		t.Fatalf("outdated label: %+v", view)
	}
	view = toDeviceUpdateView(model.DeviceSummary{Device: model.Device{
		InstalledVersionCode: 5, InstalledVersionName: "1.5", AndroidVersion: "12", AndroidSDK: 34,
	}}, recommended)
	if view.UpdateStatusLabel != "Atualizado" || view.UpdateBadge != "ok" {
		t.Fatalf("updated label: %+v", view)
	}
	now := time.Now()
	view = toDeviceUpdateView(model.DeviceSummary{Device: model.Device{
		InstalledVersionCode: 5, InstalledVersionName: "1.5", RevokedAt: &now,
	}}, recommended)
	if view.UpdateStatusLabel != "revogado" || view.UpdateBadge != "neutral" {
		t.Fatalf("revoked label: %+v", view)
	}
	view = toDeviceUpdateView(model.DeviceSummary{Device: model.Device{}}, nil)
	if view.UpdateStatusLabel != "Versão não informada" || view.UpdateBadge != "neutral" {
		t.Fatalf("unknown label: %+v", view)
	}
}
