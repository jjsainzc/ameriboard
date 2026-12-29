package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ameriboard/internal/monitoring"
	"ameriboard/internal/ysfreflector"

	"github.com/labstack/echo/v4"
)

func testReflectorProcess(t *testing.T, name, state string) string {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "123")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "status"), []byte("Name:\t"+name+"\nState:\t"+state+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestMonitoringSelectionSkipsDisabledSources(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC()
	stamp := now.Add(-time.Second).Format("2006-01-02 15:04:05.000")
	ysfLog := fmt.Sprintf("M: %s Currently linked repeaters/gateways:\nM: %s TEST1 : 127.0.0.1:1234 2/60\n", stamp, stamp)
	dvLog := fmt.Sprintf("I: %s DMR, Begin TX: src=100 rpt=0 dst=42 slot=2 cc=0 metadata=TEST1\n", stamp)
	for name, content := range map[string]string{
		"YSFReflector-" + now.Format("2006-01-02") + ".log": ysfLog,
		"MMDVM_Bridge-" + now.Format("2006-01-02") + ".log": dvLog,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	marker := filepath.Join(dir, "echolink-called")
	command := filepath.Join(dir, "tlbcmd")
	if err := os.WriteFile(command, []byte(fmt.Sprintf("#!/bin/sh\necho called >> %q\n", marker)), 0o700); err != nil {
		t.Fatal(err)
	}
	disabled := monitoring.Options{}
	service := NewReflectorService(ReflectorConfig{
		YSFLogDir: dir, DMRLogDir: dir, EchoLinkCommand: command, BridgeConfigDir: dir, Monitoring: &disabled,
	})
	service.SetOwnReflectors(func() []ysfreflector.Status {
		return []ysfreflector.Status{{ID: "0123456789ab", Name: "GO-SALA", Running: true}}
	})
	service.processRoot = testReflectorProcess(t, "YSFReflector", "S")
	e := echo.New()
	request := func(header string) DashboardStatusResponse {
		t.Helper()
		req := httptest.NewRequest("GET", "/", nil)
		if header != "" {
			req.Header.Set("X-Ameriboard-Monitoring", header)
		}
		rec := httptest.NewRecorder()
		if err := service.GetStatus(e.NewContext(req, rec)); err != nil {
			t.Fatal(err)
		}
		var response DashboardStatusResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		return response
	}

	got := request("")
	if got.YSFAvailable || got.YSFTrafficAvailable || got.DMRAvailable || got.EchoLinkAvailable ||
		got.NXDNReflector.Available || got.PYSFReflector.Available || len(got.Warnings) != 0 {
		t.Fatalf("disabled sources were collected: %+v", got)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("disabled EchoLink command was executed: %v", err)
	}

	service.SetDashboardSettings("", "", "", "", "", &monitoring.Options{YSF: true, DVSwitch: true, EchoLink: true})
	got = request(`{"ysf":true,"nxdn":false,"echolink":false,"dvSwitch":false}`)
	if !got.YSFAvailable || got.Stats.YSFConnectedNow != 1 || got.DMRAvailable || len(got.DVSwitchLastTX) != 0 || got.EchoLinkAvailable {
		t.Fatalf("remote restriction not applied: %+v", got)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("remotely disabled EchoLink command was executed: %v", err)
	}
	got = request(`{"ysf":false,"nxdn":false,"echolink":true,"dvSwitch":true}`)
	if got.YSFAvailable || got.YSFTrafficAvailable || len(got.YSFConnectedList) != 0 || !got.DMRAvailable ||
		len(got.DVSwitchLastTX) != 1 || !got.EchoLinkAvailable ||
		len(got.OwnReflectors) != 1 || got.OwnReflectors[0].ID != "0123456789ab" {
		t.Fatalf("enabled sources not collected independently: %+v", got)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("enabled EchoLink command was not executed: %v", err)
	}
}

func TestYSFReflectorInfoFromIni(t *testing.T) {
	path := filepath.Join(t.TempDir(), "YSFReflector.ini")
	if err := os.WriteFile(path, []byte("[Info]\n#Id=31645\n#Name=US EAGLES\n#Description=Florida Eagles\nId=74002\nName=EC ECUADOR\nDescription=C4FM\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	info := readYSFReflectorInfo(path)
	if info.ID != "74002" || info.Name != "EC ECUADOR" || info.Description != "C4FM" {
		t.Fatalf("unexpected YSF reflector info: %+v", info)
	}
	output := "udp 0 0 0.0.0.0:42001 0.0.0.0:* 160708/python3\n" +
		"udp 0 0 0.0.0.0:42000 0.0.0.0:* 13792/./YSFReflecto\n"
	if got := parseYSFActivePortOutput(output); got != "42000" {
		t.Fatalf("active YSF port = %q, want 42000", got)
	}
	if got := parseYSFActivePortOutput("UNCONN 0 0 0.0.0.0:42002 0.0.0.0:* users:((\"YSFReflecto\",pid=4,fd=5))"); got != "42002" {
		t.Fatalf("active YSF port from ss = %q, want 42002", got)
	}
	if got := parseYSFActivePortOutput("udp 0 0 0.0.0.0:42001 0.0.0.0:* 160708/python3\n"); got != "" {
		t.Fatalf("python port mistaken for YSF port: %q", got)
	}
}

func TestNXDNReflectorConnectionsAndTraffic(t *testing.T) {
	dir := t.TempDir()
	ini := filepath.Join(dir, "NXDNReflector.ini")
	if err := os.WriteFile(ini, []byte("[General]\nTG=8465\n[Network]\nPort=41400\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	log := `M: 2026-11-24 23:01:56.434 Currently linked repeaters:
M: 2026-11-24 23:01:56.435     TEST1     : 192.0.2.1:57910 3/120
M: 2026-11-24 23:01:56.435     TEST1     : 192.0.2.1:57278 4/120
M: 2026-11-24 23:02:04.776 Adding HC1LNM     (192.0.2.2:57910)
M: 2026-11-24 23:02:09.058 Removing HC1LNM     (192.0.2.2:57910) unlinked
M: 2026-11-24 23:02:09.063 Adding HC1LNM     (192.0.2.2:57910)
M: 2026-11-24 23:02:17.127 Transmission from HC1LNM at HC1LNM     to TG 8465
M: 2026-11-24 23:02:20.529 Received end of transmission
M: 2026-11-24 23:02:23.834 Transmission from HC1LNM at HC1LNM     to TG 8465
M: 2026-11-24 23:02:25.832 Received end of transmission
M: 2026-11-24 23:02:28.000 Removing TEST1     (192.0.2.1:57910) disappeared
`
	if err := os.WriteFile(filepath.Join(dir, "NXDNReflector-2026-11-24.log"), []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 24, 23, 2, 39, 0, time.UTC)
	got, err := readNXDNReflectorStatus(ini, dir, now)
	if err != nil || !got.Available || got.TG != "8465" || got.Port != "41400" {
		t.Fatalf("NXDN status: %+v, %v", got, err)
	}
	if len(got.Connected) != 2 || got.Connected[0].Callsign != "HC1LNM" ||
		got.Connected[1].Callsign != "TEST1" || got.Connected[1].IP != "192.0.2.1:57278" {
		t.Fatalf("NXDN connections: %+v", got.Connected)
	}
	if len(got.LastHeard) != 1 || got.LastHeard[0].Callsign != "HC1LNM" ||
		got.LastHeard[0].Gateway != "HC1LNM" || got.LastHeard[0].Target != "TG 8465" ||
		got.LastHeard[0].Duration != "2s" || got.LastHeard[0].Ago != "hace 13s" {
		t.Fatalf("NXDN last heard: %+v", got.LastHeard)
	}
}

func TestNXDNReflectorSnapshotsAndIncompleteTraffic(t *testing.T) {
	dir := t.TempDir()
	ini := filepath.Join(dir, "NXDNReflector.ini")
	if err := os.WriteFile(ini, []byte("[General]\nTG=8465\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	log := `M: 2026-11-23 23:59:58.000 Adding OLD (192.0.2.1:1000)
M: 2026-11-24 00:00:00.000 Currently linked repeaters:
M: 2026-11-24 00:00:00.001 NEW : 192.0.2.2:2000 0/120
M: 2026-11-24 00:00:01.000 Transmission from NEW at NEW to TG 8465
`
	if err := os.WriteFile(filepath.Join(dir, "NXDNReflector.log"), []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := readNXDNReflectorStatus(ini, dir, time.Date(2026, 11, 24, 0, 0, 3, 0, time.UTC))
	if err != nil || len(got.Connected) != 1 || got.Connected[0].Callsign != "NEW" ||
		len(got.LastHeard) != 1 || got.LastHeard[0].Duration != "—" {
		t.Fatalf("NXDN snapshot or incomplete transmission: %+v, %v", got, err)
	}
	missing, err := readNXDNReflectorStatus(filepath.Join(dir, "missing.ini"), dir, time.Now())
	if err != nil || missing.Available {
		t.Fatalf("missing NXDN source: %+v, %v", missing, err)
	}
}

func TestYSFReflectorConfigCaseFallback(t *testing.T) {
	dir := t.TempDir()
	oldPath := filepath.Join(dir, "YSFreflector.ini")
	newPath := filepath.Join(dir, "YSFReflector.ini")
	if err := os.WriteFile(newPath, []byte("[Info]\nName=EC ECUADOR\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := openYSFReflectorConfig(oldPath, newPath)
	if err != nil {
		t.Fatal(err)
	}
	file.Close()
	if err := os.WriteFile(oldPath, []byte("[Info]\nName=Otro\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err = openYSFReflectorConfig(oldPath, newPath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if file.Name() != oldPath {
		t.Fatalf("configured file was not preferred: %q", file.Name())
	}
}

func TestPYSFReflectorINIAndUnitPaths(t *testing.T) {
	dir := t.TempDir()
	iniPath := filepath.Join(dir, "pysfreflector.ini")
	if err := os.WriteFile(iniPath, []byte(`[Info]
	# Id=5 digits only
	Id=74001
	# 16 characters max
	Name=EC QUITO
	# 14 characters max
	Description=YSF ROOM C4FM
	[Network]
	Port=42001
	[Log]
	FilePath=`+dir+`
	FileRoot=YSFReflector
	`), 0o600); err != nil {
		t.Fatal(err)
	}
	ini := readPYSFReflectorINI(iniPath)
	if ini.ID != "74001" || ini.Name != "EC QUITO" || ini.Description != "YSF ROOM C4FM" || ini.Port != "42001" ||
		ini.LogDir != dir || ini.LogRoot != "YSFReflector" {
		t.Fatalf("unexpected pYSF INI: %+v", ini)
	}
	unitPath := filepath.Join(dir, "ysfreflector.service")
	if err := os.WriteFile(unitPath, []byte("[Service]\nExecStart=/opt/pysfreflector/YSFReflector "+iniPath+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := readPYSFReflectorUnitIni(unitPath); got != iniPath {
		t.Fatalf("pYSF INI from unit = %q, want %q", got, iniPath)
	}
	if got := pysfReflectorINIPath(unitPath, "/other.ini"); got != iniPath {
		t.Fatalf("unit INI precedence: got %q", got)
	}
	if got := pysfReflectorINIPath("", iniPath); got != iniPath {
		t.Fatalf("configured INI fallback: got %q", got)
	}
	if port, err := ReadPYSFPort(iniPath, "ameriboard-test-pysf-no-such-service"); err != nil || port != "42001" {
		t.Fatalf("pYSF port = %q, error = %v", port, err)
	}
	if m := pysfDataStartRe.FindStringSubmatch("M: 2024-08-16 21:16:54.636 <1077555> Received data from HC1LNM to ALL at HC1LNM-DVS"); len(m) != 6 ||
		m[2] != "1077555" || m[3] != "HC1LNM" || m[5] != "HC1LNM-DVS" {
		t.Fatalf("pYSF traffic line was not parsed: %v", m)
	}
}

func TestUniqueGatewayActivity(t *testing.T) {
	entries := []TXEntry{
		{Callsign: "HC1LNM", Gateway: "WB4TWQ", Ago: "newest"},
		{Callsign: "WT2D", Gateway: "WB4TWQ"},
		{Callsign: "HC1LNM", Gateway: "OTHER"},
		{Callsign: "hc1lnm", Gateway: "wb4twq", Ago: "older"},
	}
	got := uniqueGatewayActivity(entries)
	if len(got) != 3 || got[0].Ago != "newest" || got[1].Callsign != "WT2D" || got[2].Gateway != "OTHER" {
		t.Fatalf("unexpected gateway activity: %+v", got)
	}
}

func TestPYSFReflectorLogsUseLatestTransmission(t *testing.T) {
	dir := t.TempDir()
	logs := []struct {
		name string
		data string
	}{
		{"YSFReflector.log", `M: 2026-11-23 17:00:00.000 Currently linked repeaters/gateways:
M: 2026-11-23 17:00:00.001 HC1LNM : 192.0.2.1:42000 1/60
M: 2026-11-23 17:00:00.001 WB4LA : 192.0.2.2:42000 1/60
M: 2026-11-23 17:00:01.000 <1> Received data from HC1LNM to ALL at HC1LNM
M: 2026-11-23 17:00:05.000 <1> Received end of transmission
M: 2026-11-23 17:00:10.000 <6> Received data from HC1LNM to ALL at WB4LA
M: 2026-11-23 17:00:15.000 <6> Received end of transmission
M: 2026-11-23 17:01:00.000 <2> Received data from WB4LA to *****EB2qn at WB4LA
M: 2026-11-23 17:01:05.000 <2> Received end of transmission
M: 2026-11-23 17:02:00.000 <3> Received data from HC1LNM to ALL at HC1LNM
M: 2026-11-23 17:02:05.000 <3> Received end of transmission
M: 2026-11-23 17:03:00.000 <4> Received data from WB4LA to *****EB2qn at WB4LA
M: 2026-11-23 17:03:05.000 <4> Received end of transmission
`},
		{"YSFReflector-2026-11-23.log", `M: 2026-11-23 16:00:00.000 <5> Received data from WB4LA to ALL at WB4LA
M: 2026-11-23 16:00:05.000 <5> Received end of transmission
`},
	}
	var paths []string
	for _, log := range logs {
		path := filepath.Join(dir, log.name)
		if err := os.WriteFile(path, []byte(log.data), 0o600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	connected, heard, pairs := readPYSFReflectorLogs(paths, time.Date(2026, 11, 23, 18, 0, 0, 0, time.UTC))
	if len(heard) != 2 || heard[0].Callsign != "WB4LA" || heard[0].Target != "*****EB2qn" ||
		heard[0].RxTime != "23/11/2026 17:03:05" || heard[1].Callsign != "HC1LNM" ||
		heard[1].RxTime != "23/11/2026 17:02:05" {
		t.Fatalf("unexpected pYSF last heard: %+v", heard)
	}
	if len(pairs) != 3 || pairs[2].Callsign != "HC1LNM" || pairs[2].Gateway != "WB4LA" ||
		pairs[2].RxTime != "23/11/2026 17:00:15" {
		t.Fatalf("unexpected pYSF gateway activity: %+v", pairs)
	}
	if len(connected) != 2 || connected[0].LastActivity != "23/11/2026 17:02:05" ||
		connected[1].LastActivity != "23/11/2026 17:03:05" {
		t.Fatalf("unexpected pYSF connected activity: %+v", connected)
	}
}

func TestPYSFReflectorLogsParseTransmissionAcrossSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "YSFReflector.log")
	log := `M: 2026-12-01 23:52:29.970 <7553586> Received data from HC1LNM     to *****E0OCV at HC1LNM     FICH-Data: CS:2
M: 2026-12-01 23:52:58.586 Currently linked repeaters/gateways:
M: 2026-12-01 23:52:58.586      WB4LA     :     192.0.2.1:42000  3/60 : 2026-12-01 14:11:10 50  0  0      0      0
M: 2026-12-01 23:52:58.586      HC1LNM    :     192.0.2.2:3200   5/60 : 2026-12-01 19:35:15 50  0  0      0      0
M: 2026-12-01 23:52:58.587 No repeaters/gateways muted
M: 2026-12-01 23:54:06.043 <7553586> Received end of transmission coords: 999.000000, 999.000000
M: 2026-12-01 23:54:09.433 <7438770> Received data from WB4LA      to *****EB2qn at WB4LA      FICH-Data: CS:2
M: 2026-12-01 23:54:11.238 <7438770> Received end of transmission coords: 999.000000, 999.000000
M: 2026-12-01 23:54:21.300 <7138919> Received data from WB4LA      to *****EB2qn at WB4LA      FICH-Data: CS:2
M: 2026-12-01 23:54:21.387 <7138919> Received end of transmission coords: 999.000000, 999.000000
M: 2026-12-02 00:00:58.889 Currently linked repeaters/gateways:
M: 2026-12-02 00:00:58.890      WB4LA     :     192.0.2.1:42000  2/60 : 2026-12-01 14:11:10 50  0  0      0      0
M: 2026-12-02 00:00:58.890      HC1LNM    :     192.0.2.2:3200   4/60 : 2026-12-01 19:35:15 50  0  0      0      0
M: 2026-12-02 00:00:58.890 No repeaters/gateways muted
`
	if err := os.WriteFile(path, []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	connected, heard, _ := readPYSFReflectorLogs([]string{path}, time.Date(2026, 12, 2, 0, 2, 0, 0, time.UTC))
	if len(heard) != 2 || heard[0].Callsign != "WB4LA" || heard[0].RxTime != "01/12/2026 23:54:21" ||
		heard[1].Callsign != "HC1LNM" || heard[1].RxTime != "01/12/2026 23:54:06" {
		t.Fatalf("unexpected pYSF last heard: %+v", heard)
	}
	if len(connected) != 2 || connected[0].LastActivity != "01/12/2026 23:54:21" ||
		connected[1].LastActivity != "01/12/2026 23:54:06" {
		t.Fatalf("unexpected pYSF connected activity: %+v", connected)
	}
}

func TestPYSFReflectorLogsMatchConcurrentStreams(t *testing.T) {
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "YSFReflector-2026-12-01.log"), filepath.Join(dir, "YSFReflector-2026-12-02.log")}
	previous := `M: 2026-12-01 23:59:50.000 <1111111> Received data from TEST1 to ALL at TEST1
M: 2026-12-01 23:59:55.000 <2222222> Received data from TEST2 to ALL at TEST2
`
	current := `M: 2026-12-02 00:00:00.000 <1111111> Received end of transmission
M: 2026-12-02 00:00:01.000 <2222222> Network watchdog has expired coords: 999.000000, 999.000000
`
	for i, content := range []string{previous, current} {
		if err := os.WriteFile(paths[i], []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	_, heard, _ := readPYSFReflectorLogs(paths, time.Date(2026, 12, 2, 0, 1, 0, 0, time.UTC))
	if len(heard) != 2 || heard[0].Callsign != "TEST2" || heard[0].Duration != "6s" ||
		heard[1].Callsign != "TEST1" || heard[1].Duration != "10s" {
		t.Fatalf("unexpected pYSF concurrent transmissions: %+v", heard)
	}
}

func TestYSFGatewayType(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "127.1.2.3", "localhost", "::1"} {
		if got := ysfGatewayType(ip); got != "Puente" {
			t.Fatalf("YSF gateway type for %q = %q, want Puente", ip, got)
		}
	}
	if got := ysfGatewayType("192.0.2.1"); got != "Estación" {
		t.Fatalf("remote YSF gateway type = %q", got)
	}
}

func TestParseLogTimeFractionalSeconds(t *testing.T) {
	for _, value := range []string{
		"2026-11-22 12:34:56",
		"2026-11-22 12:34:56.1",
		"2026-11-22 12:34:56.12",
		"2026-11-22 12:34:56.123",
	} {
		if _, err := parseLogTime(value, time.UTC); err != nil {
			t.Errorf("parseLogTime(%q): %v", value, err)
		}
	}
}

func TestParseEchoLinkUsers(t *testing.T) {
	output := "tlbcmd Version 0.56 compiled May 27 2024 21:39:12\n0\n1. KQ4HPI-R CT\n2 12345 R\n1. KQ4HPI-R CT\n"
	got := parseEchoLinkUsers(output)
	if len(got) != 2 {
		t.Fatalf("expected 2 unique stations, got %d", len(got))
	}
	if got[0].Number != "1" || got[0].User != "KQ4HPI-R" || got[0].Attribute != "CT" {
		t.Fatalf("unexpected first station: %+v", got[0])
	}
	if got[1].Number != "2" || got[1].User != "12345" || got[1].Attribute != "R" {
		t.Fatalf("unexpected second station: %+v", got[1])
	}
}

func TestEchoLinkCommandOutput(t *testing.T) {
	command := filepath.Join(t.TempDir(), "tlbcmd")
	script := "#!/bin/sh\ncase \"$1\" in\n'users -T') printf 'tlbcmd Version 0.56\\n0\\n2. KQ4HPI-R CT\\n1. W1AW P\\n';;\nuptime) printf 'tlbcmd Version 0.56\\n0\\nUptime: 10 days\\n';;\n*) exit 1;;\nesac\n"
	if err := os.WriteFile(command, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	stations, uptime, available, err := readEchoLinkStatus(context.Background(), command)
	if err != nil || !available || len(stations) != 2 || stations[0].Number != "2" || stations[0].User != "KQ4HPI-R" || stations[0].Attribute != "CT" || stations[1].User != "W1AW" || uptime != "tlbcmd Version 0.56\nServer Uptime: 10 days" {
		t.Fatalf("stations=%+v uptime=%q available=%v err=%v", stations, uptime, available, err)
	}
}

func TestEchoLinkHistoryPersistsDisconnectAndDuration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "echolink-history.json")
	start := time.Date(2026, 11, 23, 9, 0, 0, 0, time.FixedZone("EST", -5*60*60))
	store := newEchoLinkHistoryStore(path)
	if rows, err := store.Observe([]EchoLinkStation{{User: "KQ4HPI-R"}}, start); err != nil || len(rows) != 0 {
		t.Fatalf("starting active session: rows=%+v err=%v", rows, err)
	}

	restartedStore := newEchoLinkHistoryStore(path)
	disconnectedAt := start.Add(3*time.Minute + 12*time.Second)
	rows, err := restartedStore.Observe(nil, disconnectedAt)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Callsign != "KQ4HPI-R" ||
		!rows[0].DisconnectedAt.Equal(disconnectedAt) || rows[0].Duration != "3m 12s" {
		t.Fatalf("unexpected last-heard history: %+v", rows)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("history file permissions = %04o, want 0600", info.Mode().Perm())
	}
}

func TestEchoLinkHistoryIsReturnedByStatusWhenDisconnected(t *testing.T) {
	dir := t.TempDir()
	historyPath := filepath.Join(dir, "echolink-history.json")
	start := time.Now().Add(-10 * time.Minute)
	store := newEchoLinkHistoryStore(historyPath)
	if _, err := store.Observe([]EchoLinkStation{{User: "KQ4HPI-R"}}, start); err != nil {
		t.Fatal(err)
	}
	command := filepath.Join(dir, "tlbcmd")
	script := "#!/bin/sh\nif [ \"$1\" = 'users -T' ]; then printf '0\\n'; else printf 'Uptime: 1 day\\n'; fi\n"
	if err := os.WriteFile(command, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}

	service := NewReflectorService(ReflectorConfig{
		YSFLogDir: dir, DMRLogDir: dir, EchoLinkCommand: command,
		EchoLinkHistoryFile: historyPath,
	})
	e := echo.New()
	rec := httptest.NewRecorder()
	if err := service.GetStatus(e.NewContext(httptest.NewRequest("GET", "/", nil), rec)); err != nil {
		t.Fatal(err)
	}
	var response DashboardStatusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.EchoLinkLastHeardList) != 1 {
		t.Fatalf("last-heard rows = %+v", response.EchoLinkLastHeardList)
	}
	entry := response.EchoLinkLastHeardList[0]
	if entry.Callsign != "KQ4HPI-R" || entry.Duration == "" || !strings.HasPrefix(entry.Duration, "10m ") {
		t.Fatalf("unexpected last-heard entry: %+v", entry)
	}
}

func TestBridgeTrafficAndLatestFirst(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC().Truncate(time.Second)
	stamp := func(d time.Duration) string { return now.Add(d).Format("2006-01-02 15:04:05.000") }
	log := fmt.Sprintf("I: %s DMR, Begin TX: src=100 rpt=0 dst=42 slot=2 cc=0 metadata=OLD1\n"+
		"M: %s DMR, TX state = OFF, DMR frame count was 20 frames\n"+
		"M: %s YSF, received network data from     OLD1 to        ALL at OLD1\n"+
		"M: %s YSF, received network end of transmission (expired), 0.1 seconds, 0%% packet loss, BER: 0.0%%\n"+
		"M: %s YSF, received network data from     KQ4HPI to        ALL at KQ4HPI\n"+
		"I: %s DMR, Begin TX: src=3201418 rpt=0 dst=37040 slot=2 cc=0 metadata=KQ4HPI\n"+
		"M: %s DMR, TX state = OFF, DMR frame count was 100 frames\n"+
		"M: %s YSF, received network end of transmission (expired), 0.2 seconds, 0%% packet loss, BER: 0.0%%\n",
		stamp(-25*time.Second), stamp(-23*time.Second), stamp(-20*time.Second), stamp(-19*time.Second), stamp(-10*time.Second),
		stamp(-10*time.Second), stamp(-5*time.Second), stamp(-5*time.Second))
	if err := os.WriteFile(filepath.Join(dir, "MMDVM_Bridge-"+now.Format("2006-01-02")+".log"), []byte(log), 0600); err != nil {
		t.Fatal(err)
	}
	service := NewReflectorService(ReflectorConfig{DMRLogDir: dir, EchoLinkCommand: "/nonexistent/tlbcmd"})
	e := echo.New()
	rec := httptest.NewRecorder()
	if err := service.GetStatus(e.NewContext(httptest.NewRequest("GET", "/", nil), rec)); err != nil {
		t.Fatal(err)
	}
	var response DashboardStatusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.YSFLastTX) != 2 || response.YSFLastTX[0].Callsign != "KQ4HPI" || response.YSFLastTX[1].Callsign != "OLD1" {
		t.Fatalf("YSF: %+v", response.YSFLastTX)
	}
	if len(response.DMRLastTX) != 2 || response.DMRLastTX[0].Callsign != "KQ4HPI" || response.DMRLastTX[1].Callsign != "OLD1" {
		t.Fatalf("DMR: %+v", response.DMRLastTX)
	}
	if response.DMRLastTX[0].DMRID != "3201418" || response.DMRLastTX[0].Talkgroup != "37040" ||
		response.YSFLastTX[0].Target != "ALL" || response.YSFLastTX[0].Gateway != "KQ4HPI" || response.YSFTrafficAvailable {
		t.Fatalf("missing traffic details: %+v %+v", response.DMRLastTX, response.YSFLastTX)
	}
	log += fmt.Sprintf("M: %s YSF, received network data from NEW1 to ALL at NEW1\nI: %s DMR, Begin TX: src=123 rpt=0 dst=42 slot=2 cc=0 metadata=NEW1\n",
		stamp(-2*time.Second), stamp(-2*time.Second))
	if err := os.WriteFile(filepath.Join(dir, "MMDVM_Bridge-"+now.Format("2006-01-02")+".log"), []byte(log), 0600); err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	if err := service.GetStatus(e.NewContext(httptest.NewRequest("GET", "/", nil), rec)); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.YSFLastTX[0].Callsign != "NEW1" || response.DMRLastTX[0].Callsign != "NEW1" {
		t.Fatalf("active traffic should be first: YSF=%+v DMR=%+v", response.YSFLastTX, response.DMRLastTX)
	}
}

func TestYSFTrafficAvailabilityRequiresReflector(t *testing.T) {
	dir := t.TempDir()
	ysfDir, bridgeDir, emptyDir := filepath.Join(dir, "ysf"), filepath.Join(dir, "bridge"), filepath.Join(dir, "empty")
	for _, path := range []string{ysfDir, bridgeDir, emptyDir} {
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	date := time.Now().Format("2006-01-02")
	for _, path := range []string{
		filepath.Join(ysfDir, "YSFReflector-"+date+".log"),
		filepath.Join(bridgeDir, "MMDVM_Bridge-"+date+".log"),
	} {
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct {
		name, ysfDir, bridgeDir     string
		enabled, reflector, traffic bool
	}{
		{"reflector only", ysfDir, emptyDir, true, true, true},
		{"bridge only", emptyDir, bridgeDir, true, false, false},
		{"neither", emptyDir, emptyDir, true, false, false},
		{"disabled", ysfDir, bridgeDir, false, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			options := monitoring.Options{YSF: tt.enabled}
			service := NewReflectorService(ReflectorConfig{YSFLogDir: tt.ysfDir, DMRLogDir: tt.bridgeDir, Monitoring: &options})
			service.processRoot = testReflectorProcess(t, "YSFReflector", "S")
			rec := httptest.NewRecorder()
			if err := service.GetStatus(echo.New().NewContext(httptest.NewRequest("GET", "/", nil), rec)); err != nil {
				t.Fatal(err)
			}
			var response DashboardStatusResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if response.YSFAvailable != tt.reflector || response.YSFTrafficAvailable != tt.traffic || response.DMRAvailable {
				t.Fatalf("reflector=%v traffic=%v DMR=%v", response.YSFAvailable, response.YSFTrafficAvailable, response.DMRAvailable)
			}
		})
	}
}

func TestReflectorAvailabilityRequiresMatchingRunningProcesses(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "YSFReflector-"+time.Now().Format("2006-01-02")+".log")
	if err := os.WriteFile(logPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	ini := filepath.Join(dir, "pysf.ini")
	if err := os.WriteFile(ini, []byte("[Info]\nId=74001\nName=Test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	binDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(binDir, "systemctl"),
		[]byte("#!/bin/sh\nprintf '%s\\n' \"$TEST_SYSTEMCTL_STATUS\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+":"+os.Getenv("PATH"))
	for _, tt := range []struct {
		name, cppState, pythonState, serviceState, pid, pythonName string
		wantCPP, wantPython                                        bool
	}{
		{"both running", "S", "S", "active", "456", "python3", true, true},
		{"C++ only", "S", "", "inactive", "0", "python3", true, false},
		{"pYSF only", "", "S", "active", "456", "python3", false, true},
		{"both stopped", "Z", "S", "inactive", "0", "python3", false, false},
		{"C++ service is not pYSF", "S", "", "active", "123", "python3", true, false},
		{"zombie pYSF", "", "Z", "active", "456", "python3", false, false},
		{"suspended C++", "T", "", "inactive", "0", "python3", false, false},
		{"suspended pYSF", "", "T", "active", "456", "python3", false, false},
		{"direct shebang launch", "", "S", "active", "456", "YSFReflector", false, true},
		{"both running with shebang", "S", "S", "active", "456", "YSFReflector", true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			for _, proc := range []struct{ pid, name, state, cmdline string }{
				{"123", "YSFReflector", tt.cppState, "/usr/local/bin/YSFReflector\x00"},
				{"456", tt.pythonName, tt.pythonState, "/usr/bin/python3\x00/opt/pysfreflector/YSFReflector\x00"},
			} {
				if proc.state == "" {
					continue
				}
				path := filepath.Join(root, proc.pid)
				if err := os.Mkdir(path, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(path, "status"), []byte("Name:\t"+proc.name+"\nState:\t"+proc.state+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(path, "cmdline"), []byte(proc.cmdline), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("TEST_SYSTEMCTL_STATUS", "ActiveState="+tt.serviceState+"\nMainPID="+tt.pid)
			options := monitoring.Options{YSF: true}
			service := NewReflectorService(ReflectorConfig{
				YSFLogDir: dir, DMRLogDir: dir, PYSFReflectorConfig: ini,
				PYSFReflectorService: "ameriboard-test-pysf", Monitoring: &options,
			})
			service.processRoot = root
			rec := httptest.NewRecorder()
			if err := service.GetStatus(echo.New().NewContext(httptest.NewRequest("GET", "/", nil), rec)); err != nil {
				t.Fatal(err)
			}
			var response DashboardStatusResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if response.YSFAvailable != tt.wantCPP || response.YSFTrafficAvailable != tt.wantCPP ||
				response.YSFReflectorInfo.Available != tt.wantCPP || response.PYSFReflector.Available != tt.wantPython {
				t.Fatalf("C++=%v traffic=%v info=%v pYSF=%v", response.YSFAvailable,
					response.YSFTrafficAvailable, response.YSFReflectorInfo.Available, response.PYSFReflector.Available)
			}
		})
	}
}

func TestStatusReturnsMoreThan25ActivityRows(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC().Truncate(time.Second)
	var log strings.Builder
	for i := 0; i < 30; i++ {
		start := now.Add(time.Duration(i-60) * time.Second).Format("2006-01-02 15:04:05.000")
		end := now.Add(time.Duration(i-59) * time.Second).Format("2006-01-02 15:04:05.000")
		fmt.Fprintf(&log, "M: %s YSF, received network data from CALL%02d to ALL at CALL%02d\n"+
			"M: %s YSF, received network end of transmission, 1.0 seconds\n", start, i, i, end)
	}
	if err := os.WriteFile(filepath.Join(dir, "MMDVM_Bridge-"+now.Format("2006-01-02")+".log"), []byte(log.String()), 0600); err != nil {
		t.Fatal(err)
	}
	service := NewReflectorService(ReflectorConfig{DMRLogDir: dir, EchoLinkCommand: "/nonexistent/tlbcmd"})
	e := echo.New()
	rec := httptest.NewRecorder()
	if err := service.GetStatus(e.NewContext(httptest.NewRequest("GET", "/", nil), rec)); err != nil {
		t.Fatal(err)
	}
	var response DashboardStatusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.YSFLastTX) != 30 || len(response.DVSwitchLastTX) != 30 {
		t.Fatalf("activity rows: YSF=%d DVSwitch=%d, want 30 each", len(response.YSFLastTX), len(response.DVSwitchLastTX))
	}
	if response.YSFLastTX[0].Callsign != "CALL29" || response.DVSwitchLastTX[29].Callsign != "CALL00" {
		t.Fatalf("activity rows are not ordered newest first")
	}
}

func TestDVSwitchActivityIncludesAllTransmissionModes(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC().Truncate(time.Second)
	stamp := func(d time.Duration) string { return now.Add(d).Format("2006-01-02 15:04:05.000") }
	log := fmt.Sprintf(
		"I: %s DMR, Begin TX: src=7400203 rpt=740020306 dst=9 slot=2 cc=1 metadata=HC1LNM\n"+
			"M: %s DMR, TX state = OFF, DMR frame count was 46 frames\n"+
			"I: %s NXDN, Begin TX: src=7400203 rpt=740020306 dst=8465 slot=2 cc=1 metadata=HC1LNM\n"+
			"M: %s NXDN, TX state = OFF\n"+
			"M: %s NXDN, received RF end of transmission, 2.6 seconds, BER: 0.0%%\n"+
			"I: %s YSF, Begin TX: src=7400203 rpt=740020306 dst=74001 slot=2 cc=1 metadata=HC1LNM\n"+
			"M: %s YSF, TX state = OFF\n"+
			"I: %s P25, Begin TX: src=7400203 rpt=740020306 dst=740 slot=2 cc=1 metadata=HC1LNM\n"+
			"M: %s P25, TX state = OFF\n"+
			"I: %s D-Star, Begin TX: src=7400203 rpt=740020306 dst=CQCQCQ slot=2 cc=1 metadata=HC1LNM\n"+
			"M: %s D-Star, TX state = OFF\n",
		stamp(-40*time.Second), stamp(-37*time.Second), stamp(-30*time.Second), stamp(-27*time.Second),
		stamp(-26*time.Second), stamp(-20*time.Second), stamp(-18*time.Second), stamp(-10*time.Second),
		stamp(-7*time.Second), stamp(-6*time.Second), stamp(-3*time.Second),
	)
	if err := os.WriteFile(filepath.Join(dir, "MMDVM_Bridge-"+now.Format("2006-01-02")+".log"), []byte(log), 0600); err != nil {
		t.Fatal(err)
	}
	service := NewReflectorService(ReflectorConfig{DMRLogDir: dir, EchoLinkCommand: "/nonexistent/tlbcmd"})
	e := echo.New()
	rec := httptest.NewRecorder()
	if err := service.GetStatus(e.NewContext(httptest.NewRequest("GET", "/", nil), rec)); err != nil {
		t.Fatal(err)
	}
	var response DashboardStatusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	wantModes := []string{"D-Star", "P25", "YSF", "NXDN", "DMR"}
	if len(response.DVSwitchLastTX) != len(wantModes) {
		t.Fatalf("DVSwitch rows = %+v", response.DVSwitchLastTX)
	}
	if want := now.Add(-3 * time.Second).In(time.Local).Format("02/01/2006 15:04:05"); response.DVSwitchLastTX[0].RxTime != want {
		t.Fatalf("DVSwitch local timestamp = %q, want %q", response.DVSwitchLastTX[0].RxTime, want)
	}
	for i, mode := range wantModes {
		entry := response.DVSwitchLastTX[i]
		if entry.Mode != mode || entry.DMRID != "7400203" || entry.Callsign != "HC1LNM" ||
			entry.Target == "" || entry.RxTime == "" || entry.Duration == "—" {
			t.Fatalf("DVSwitch row %d = %+v, want mode %s with timestamp, target, source ID and duration", i, entry, mode)
		}
	}
	if response.DVSwitchLastTX[3].Duration != "2.6" || response.DVSwitchLastTX[3].BER != "0.0%" ||
		response.DVSwitchLastTX[0].Target != "CQCQCQ" {
		t.Fatalf("DVSwitch detail columns were not extracted: %+v", response.DVSwitchLastTX)
	}
	if len(response.DMRLastTX) != 1 || response.DMRLastTX[0].Mode != "DMR" || response.Stats.DMRTx24h != 1 ||
		response.Stats.DVSwitchTx24h != len(wantModes) {
		t.Fatalf("DMR and DVSwitch statistics are inconsistent: rows=%+v stats=%+v", response.DMRLastTX, response.Stats)
	}
}

func TestDVSwitchNetworkRowsUseBridgeLogMetrics(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC().Truncate(time.Second)
	stamp := func(d time.Duration) string { return now.Add(d).Format("2006-01-02 15:04:05.000") }
	log := fmt.Sprintf(
		"M: %s D-Star, received network header from HC1LNM  /INFO to CQCQCQ\n"+
			"M: %s D-Star, received network end of transmission, 2.5 seconds, 0%% packet loss, BER: 0.0%%\n"+
			"M: %s NXDN, received network transmission from 9999 to TG 8465\n"+
			"M: %s NXDN, received network end of transmission, 4.3 seconds\n"+
			"M: %s YSF, received network data from HC1LNM-RPT to ALL at HC1LNM\n"+
			"M: %s YSF, received network end of transmission, 0.6 seconds, 0%% packet loss, BER: 0.0%%\n",
		stamp(-30*time.Second), stamp(-27*time.Second), stamp(-20*time.Second), stamp(-16*time.Second),
		stamp(-10*time.Second), stamp(-9*time.Second),
	)
	if err := os.WriteFile(filepath.Join(dir, "MMDVM_Bridge-"+now.Format("2006-01-02")+".log"), []byte(log), 0600); err != nil {
		t.Fatal(err)
	}
	service := NewReflectorService(ReflectorConfig{DMRLogDir: dir, EchoLinkCommand: "/nonexistent/tlbcmd"})
	e := echo.New()
	rec := httptest.NewRecorder()
	if err := service.GetStatus(e.NewContext(httptest.NewRequest("GET", "/", nil), rec)); err != nil {
		t.Fatal(err)
	}
	var response DashboardStatusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.DVSwitchLastTX) != 3 {
		t.Fatalf("DVSwitch network rows = %+v", response.DVSwitchLastTX)
	}
	if want := now.Add(-10 * time.Second).In(time.Local).Format("02/01/2006 15:04:05"); response.DVSwitchLastTX[0].RxTime != want {
		t.Fatalf("DVSwitch network timestamp = %q, want %q", response.DVSwitchLastTX[0].RxTime, want)
	}
	want := []struct {
		mode, callsign, target, duration, loss, ber string
	}{
		{"YSF", "HC1LNM-RPT", "ALL at HC1LNM", "0.6", "0%", "0.0%"},
		{"NXDN", "9999", "TG 8465", "4.3", "—", "—"},
		{"D-Star", "HC1LNM", "CQCQCQ", "2.5", "0%", "0.0%"},
	}
	for i, expected := range want {
		entry := response.DVSwitchLastTX[i]
		if entry.Mode != expected.mode || entry.Callsign != expected.callsign || entry.Target != expected.target ||
			entry.Duration != expected.duration || entry.Source != "Net" ||
			entry.Loss != expected.loss || entry.BER != expected.ber {
			t.Fatalf("DVSwitch row %d = %+v, want %+v", i, entry, expected)
		}
	}
	if response.Stats.DVSwitchTx24h != len(want) {
		t.Fatalf("DVSwitch 24h count = %d, want %d", response.Stats.DVSwitchTx24h, len(want))
	}
}

func TestDVSwitchParsesDMRSlotNetworkHeaderAndEnd(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC().Truncate(time.Second)
	stamp := func(d time.Duration) string { return now.Add(d).Format("2006-01-02 15:04:05.000") }
	log := fmt.Sprintf(
		"M: %s DMR Slot 2, received network voice header from WA2RAH to TG 37030\n"+
			"M: %s DMR Slot 2, network watchdog has expired, 23.6 seconds, 7%% packet loss, BER: 0.0%%\n"+
			"M: %s DMR Slot 2, received network late entry from WA2RAH to TG 37030\n"+
			"M: %s DMR Slot 2, received network end of voice transmission, 8.8 seconds, 4%% packet loss, BER: 0.0%%\n",
		stamp(-40*time.Second), stamp(-16*time.Second), stamp(-15*time.Second), stamp(-7*time.Second),
	)
	if err := os.WriteFile(filepath.Join(dir, "MMDVM_Bridge-"+now.Format("2006-01-02")+".log"), []byte(log), 0600); err != nil {
		t.Fatal(err)
	}

	service := NewReflectorService(ReflectorConfig{DMRLogDir: dir, EchoLinkCommand: "/nonexistent/tlbcmd"})
	e := echo.New()
	rec := httptest.NewRecorder()
	if err := service.GetStatus(e.NewContext(httptest.NewRequest("GET", "/", nil), rec)); err != nil {
		t.Fatal(err)
	}
	var response DashboardStatusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.DVSwitchLastTX) != 1 {
		t.Fatalf("DVSwitch DMR rows = %+v, want one network transmission", response.DVSwitchLastTX)
	}
	entry := response.DVSwitchLastTX[0]
	if entry.Mode != "DMR" || entry.Callsign != "WA2RAH" || entry.Target != "TG 37030" ||
		entry.Duration != "8.8" || entry.Source != "Net" || entry.Loss != "4%" || entry.BER != "0.0%" {
		t.Fatalf("DVSwitch DMR row = %+v, want parsed DMR Slot 2 network header and end", entry)
	}
}

func TestDVSwitchParsesDStarHeaderWithEmptyRepeaterField(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC().Truncate(time.Second)
	stamp := func(d time.Duration) string { return now.Add(d).Format("2006-01-02 15:04:05.000") }
	log := fmt.Sprintf(
		"M: %s D-Star, received network header from WB4LA   /     to CQCQCQ   via XLX173 C\n"+
			"M: %s D-Star, received network end of transmission, 12.3 seconds, 0%% packet loss, BER: 0.0%%\n",
		stamp(-20*time.Second), stamp(-8*time.Second),
	)
	if err := os.WriteFile(filepath.Join(dir, "MMDVM_Bridge-"+now.Format("2006-01-02")+".log"), []byte(log), 0600); err != nil {
		t.Fatal(err)
	}

	service := NewReflectorService(ReflectorConfig{DMRLogDir: dir, EchoLinkCommand: "/nonexistent/tlbcmd"})
	e := echo.New()
	rec := httptest.NewRecorder()
	if err := service.GetStatus(e.NewContext(httptest.NewRequest("GET", "/", nil), rec)); err != nil {
		t.Fatal(err)
	}
	var response DashboardStatusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.DVSwitchLastTX) != 1 {
		t.Fatalf("DVSwitch network rows = %+v, want the D-Star transmission", response.DVSwitchLastTX)
	}
	entry := response.DVSwitchLastTX[0]
	if entry.Mode != "D-Star" || entry.Callsign != "WB4LA" || entry.Target != "via XLX173 C" ||
		entry.Duration != "12.3" || entry.Source != "Net" || entry.Loss != "0%" || entry.BER != "0.0%" {
		t.Fatalf("DVSwitch D-Star row = %+v, want parsed network header and metrics", entry)
	}
}

func TestLogTimesAndFilesUseUTC(t *testing.T) {
	local := time.FixedZone("local", -5*60*60)
	ts, err := parseLogTime("2026-11-23 01:00:00.123", local)
	if err != nil || ts.Hour() != 20 || ts.Day() != 22 {
		t.Fatalf("unexpected local time: %v, %v", ts, err)
	}
	dir := t.TempDir()
	name := filepath.Join(dir, "MMDVM_Bridge-2026-11-23.log")
	if err := os.WriteFile(name, nil, 0600); err != nil {
		t.Fatal(err)
	}
	files, err := candidateLogFiles(dir, "MMDVM_Bridge", time.Date(2026, 11, 22, 20, 0, 0, 0, local))
	if err != nil || len(files) != 1 || files[0] != name {
		t.Fatalf("files = %v, error = %v", files, err)
	}
}

func TestYSFLinkedSnapshotWithPaddedAndFullWidthCallsigns(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC()
	oldStamp := now.Add(-2 * time.Minute).Format("2006-01-02 15:04:05.000")
	stamp := now.Format("2006-01-02 15:04:05.000")
	log := fmt.Sprintf("M: %s Currently linked repeaters/gateways:\nM: %s OLD1      : 192.0.2.1:1234 2/60\n"+
		"M: %s Currently linked repeaters/gateways:\n"+
		"M: %s WB4TWQ    : 127.0.0.1:32780 2/60\n"+
		"M: %s WB4TWQ_B  : 127.0.0.1:1437 2/60\n"+
		"M: %s WB4TWQ-DVS: 192.0.2.2:32780 0/60\n"+
		"M: %s KF0WSS/R  : 192.0.2.3:732 9/60\n"+
		"M: %s WD4KT     : 192.0.2.4:27791 1/60\n"+
		"M: %s KJ4GNU    : 192.0.2.5:4260 4/60\n"+
		"M: %s HC1LNM    : 192.0.2.6:12782 4/60\n"+
		"M: %s WB4TWQ    : 192.0.2.7:4260 1/60\n"+
		"M: %s WB4TWQ    : 192.0.2.7:45254 0/60\n",
		oldStamp, oldStamp, stamp, stamp, stamp, stamp, stamp, stamp, stamp, stamp, stamp, stamp)
	if err := os.WriteFile(filepath.Join(dir, "YSFReflector-"+now.Format("2006-01-02")+".log"), []byte(log), 0600); err != nil {
		t.Fatal(err)
	}
	service := NewReflectorService(ReflectorConfig{
		YSFLogDir: dir, DMRLogDir: dir, EchoLinkCommand: "/nonexistent/tlbcmd", BridgeCall: "HC1LNM",
	})
	service.processRoot = testReflectorProcess(t, "YSFReflector", "S")
	e := echo.New()
	rec := httptest.NewRecorder()
	if err := service.GetStatus(e.NewContext(httptest.NewRequest("GET", "/", nil), rec)); err != nil {
		t.Fatal(err)
	}
	var response DashboardStatusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	want := []string{"WB4TWQ", "WB4TWQ_B", "WB4TWQ-DVS", "KF0WSS/R", "WD4KT", "KJ4GNU", "HC1LNM", "WB4TWQ", "WB4TWQ"}
	if !response.YSFAvailable || response.Stats.YSFConnectedNow != len(want) || len(response.YSFConnectedList) != len(want) {
		t.Fatalf("unexpected YSF snapshot: available=%v count=%d list=%+v", response.YSFAvailable, response.Stats.YSFConnectedNow, response.YSFConnectedList)
	}
	for i, call := range want {
		if response.YSFConnectedList[i].Callsign != call {
			t.Errorf("entry %d: got %q, want %q", i, response.YSFConnectedList[i].Callsign, call)
		}
		wantType := ysfGatewayType(response.YSFConnectedList[i].IP)
		if response.YSFConnectedList[i].Type != wantType {
			t.Errorf("entry %d has inferred type %q", i, response.YSFConnectedList[i].Type)
		}
	}
	if response.Header.LocalBridgeStatus != "—" {
		t.Fatalf("local bridge status = %q, want unknown", response.Header.LocalBridgeStatus)
	}
}

func TestMMDVMPrefilterKeepsEveryParsedLine(t *testing.T) {
	const prefix = "M: 2026-01-01 10:00:00.000 "
	for _, rule := range []string{
		"DMR, Begin TX: src=1 rpt=2 dst=9 slot=2 cc=1 metadata=HC1AAA",
		"DMR, TX state = OFF, DMR frame count was 10 frames",
		"DMR Slot 2, received network voice header from HC1AAA to TG 9",
		"YSF, received network data from HC1AAA to ALL at HC1BBB",
		"YSF, received network end of transmission, 1.2 seconds",
		"P25, network watchdog, 1.2 seconds",
		"NXDN, lost RF, 3% packet loss",
		"D-Star, lost RF, BER: 0.1%",
	} {
		if !mmdvmLineHasActivity(prefix + rule) {
			t.Errorf("línea descartada: %s", rule)
		}
	}
	if mmdvmLineHasActivity(prefix + "DMR, Remote CMD: info") {
		t.Error("la orden remota debe descartarse")
	}
}

func TestLimitUniqueTXKeepsLatestPerCallsign(t *testing.T) {
	got := limitUniqueTX([]TXEntry{
		{Callsign: "HC1AAA", Ago: "hace 1m"},
		{Callsign: "HC1BBB", Ago: "hace 2m"},
		{Callsign: "HC1AAA", Ago: "hace 3m"},
	}, 25)
	if len(got) != 2 {
		t.Fatalf("expected 2 unique entries, got %d", len(got))
	}
	if got[0].Callsign != "HC1AAA" || got[1].Callsign != "HC1BBB" {
		t.Fatalf("unexpected entries: %+v", got)
	}
}
