package echobridge

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

var errAudioClosed = errors.New("se cerró el audio de EchoLink")

type config struct {
	dir                  string
	paths                Paths
	usrpIn, usrpOut      int
	ambeFromAB, ambeToAB int
	mmdvmLocal, gateway  int
}

// iniValues lee las claves de un INI de DVSwitch; gana la primera aparición.
func iniValues(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line, _, _ := strings.Cut(scanner.Text(), ";")
		key, value, ok := strings.Cut(line, "=")
		if key = strings.ToLower(strings.TrimSpace(key)); ok && values[key] == "" {
			values[key] = strings.TrimSpace(value)
		}
	}
	return values, scanner.Err()
}

// write genera la configuración con la identidad DMR del Analog_Bridge instalado.
func (c config) write() error {
	installed, err := iniValues(c.paths.AnalogBridgeINI)
	if err != nil {
		return err
	}
	id, repeater := installed["gatewaydmrid"], installed["repeaterid"]
	if id == "" || repeater == "" {
		return fmt.Errorf("faltan gatewayDmrId o repeaterID en %s", c.paths.AnalogBridgeINI)
	}
	emulator := installed["emulatoraddress"]
	if emulator == "" {
		emulator = "127.0.0.1:2470"
	}
	files := map[string]string{
		"Analog_Bridge.ini": fmt.Sprintf(`[GENERAL]
logLevel = 4
exportMetadata = true
decoderFallBack = true
useEmulator = true
emulatorAddress = %s
subscriberFile = %s

[AMBE_AUDIO]
address = 127.0.0.1
txPort = %d
rxPort = %d
ambeMode = YSFN
minTxTimeMS = 0
gatewayDmrId = %s
repeaterID = %s
txTg = 9
txTs = 2
colorCode = 1

[USRP]
address = 127.0.0.1
txPort = %d
rxPort = %d
usrpAudio = AUDIO_USE_GAIN
usrpGain = 1.70
tlvAudio = AUDIO_USE_GAIN
tlvGain = 0.35

[DV3000]
address = 127.0.0.1
rxPort = 2460
`, emulator, c.paths.Subscribers, c.ambeFromAB, c.ambeToAB, id, repeater, c.usrpOut, c.usrpIn),
		"MMDVM_Bridge.ini": fmt.Sprintf(`[General]
Callsign=%s
Id=%s
Timeout=180
Duplex=0

[Info]
RXFrequency=145000000
TXFrequency=145000000
Power=1
Latitude=0.0
Longitude=0.0
Height=0
Location=Ameriboard
Description=EchoLink
URL=

[Log]
DisplayLevel=2
FileLevel=0
FilePath=%s
FileRoot=MMDVM_Bridge

[DMR Id Lookup]
File=%s
Time=24

[Modem]
Port=/dev/null
RSSIMappingFile=/dev/null
Trace=0
Debug=0

[System Fusion]
Enable=1

[System Fusion Network]
Enable=1
LocalAddress=0
LocalPort=%d
GatewayAddress=127.0.0.1
GatewayPort=%d
Debug=0
`, Gateway, repeater, c.dir, c.paths.DMRIds, c.mmdvmLocal, c.gateway),
		// MMDVM_Bridge lee este archivo desde su directorio de trabajo.
		"DVSwitch.ini": fmt.Sprintf(`[YSF]
address = 127.0.0.1
txPort = %d
rxPort = %d
fallbackID = %s
exportTG = 9
slot = 2
`, c.ambeToAB, c.ambeFromAB, id),
	}
	if err := os.MkdirAll(c.dir, 0o700); err != nil {
		return err
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(c.dir, name), []byte(content), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func (c config) processes(ctx context.Context) []*exec.Cmd {
	var commands []*exec.Cmd
	for _, spec := range [][2]string{{c.paths.MMDVMBridge, "MMDVM_Bridge.ini"}, {c.paths.AnalogBridge, "Analog_Bridge.ini"}} {
		cmd := exec.CommandContext(ctx, spec[0], spec[1])
		cmd.Dir = c.dir
		cmd.Env = append(os.Environ(), "AnalogBridgeLogDir="+c.dir)
		cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
		cmd.WaitDelay = 3 * time.Second
		commands = append(commands, cmd)
	}
	return commands
}
