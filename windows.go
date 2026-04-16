//go:build windows

package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/StackExchange/wmi"
	"golang.org/x/sys/windows"
)

// enableWindowsANSI habilita secuencias ANSI en la consola de Windows 10+.
func enableWindowsANSI() {
	stdout := windows.Handle(os.Stdout.Fd())
	var mode uint32
	windows.GetConsoleMode(stdout, &mode)
	windows.SetConsoleMode(stdout, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
}

// ─── Base de datos VID/PID ────────────────────────────────────────────────────
//
// Mapea "VID:PID" (mayúsculas, sin espacios) al nombre del chip o placa.
// Se usa para mostrar un nombre reconocible al usuario en lugar del número crudo.

var knownDevices = map[string]string{
	// ── FTDI ──────────────────────────────────────────────────────────────────
	"0403:6001": "FTDI FT232RL",
	"0403:6010": "FTDI FT2232H",
	"0403:6011": "FTDI FT4232H",
	"0403:6014": "FTDI FT232H",
	"0403:6015": "FTDI FT-X (FT231X/FT230X)",

	// ── Silicon Labs CP21xx ────────────────────────────────────────────────────
	"10C4:EA60": "Silicon Labs CP2102/CP2109",
	"10C4:EA61": "Silicon Labs CP210x",
	"10C4:EA63": "Silicon Labs CP2105",
	"10C4:EA70": "Silicon Labs CP2105",
	"10C4:EA71": "Silicon Labs CP2108",
	"10C4:EA7A": "Silicon Labs CP2110",

	// ── WCH / Nanjing Qinheng (CH34x) ─────────────────────────────────────────
	"1A86:7523": "WCH CH340 / CH341",
	"1A86:7522": "WCH CH340K",
	"1A86:55D4": "WCH CH343",
	"1A86:7584": "WCH CH348L",

	// ── Prolific PL230x ────────────────────────────────────────────────────────
	"067B:2303": "Prolific PL2303",
	"067B:23A3": "Prolific PL2303GC",
	"067B:23B3": "Prolific PL2303GB",
	"067B:23C3": "Prolific PL2303GT",

	// ── Arduino ───────────────────────────────────────────────────────────────
	"2341:0001": "Arduino Uno (bootloader antiguo)",
	"2341:0010": "Arduino Mega 2560",
	"2341:0036": "Arduino Leonardo (bootloader)",
	"2341:0037": "Arduino Mega ADK",
	"2341:0042": "Arduino Mega 2560 R3",
	"2341:0043": "Arduino Uno R3",
	"2341:0044": "Arduino Mega 2560 R3",
	"2341:0045": "Arduino Due (puerto programación)",
	"2341:0049": "Arduino Yún",
	"2341:004D": "Arduino Zero (puerto programación)",
	"2341:0058": "Arduino MKR WAN 1300",
	"2341:8036": "Arduino Leonardo",
	"2341:8037": "Arduino Mega ADK",
	"2341:804D": "Arduino Zero",
	"2A03:0043": "Arduino Uno R3 (clon)",
	"2A03:0044": "Arduino Mega 2560 R3 (clon)",

	// ── Espressif ─────────────────────────────────────────────────────────────
	"303A:0002": "Espressif ESP32-S2",
	"303A:1001": "Espressif ESP32-S2 (CDC)",
	"303A:1002": "Espressif ESP32-S2 (DFU)",
	"303A:4001": "Espressif ESP32-S3",
	"303A:8001": "Espressif ESP32-S3 (CDC)",

	// ── Raspberry Pi ──────────────────────────────────────────────────────────
	"2E8A:0003": "Raspberry Pi Pico (RP2 Boot)",
	"2E8A:0005": "Raspberry Pi Pico",
	"2E8A:000A": "Raspberry Pi Pico (MicroPython)",

	// ── BBC micro:bit ─────────────────────────────────────────────────────────
	"0D28:0204": "BBC micro:bit",

	// ── STMicroelectronics ────────────────────────────────────────────────────
	"0483:5740": "STM32 Virtual COM Port",
	"0483:374B": "STM32 ST-LINK/V2-1",

	// ── Microchip MCP2221 ─────────────────────────────────────────────────────
	"04D8:00DD": "Microchip MCP2221",
	"16D0:0753": "Microchip MCP2221A",

	// ── Nordic Semiconductor ──────────────────────────────────────────────────
	"1915:521F": "Nordic nRF52 DK",
	"1915:520F": "Nordic nRF52840 DK",

	// ── Texas Instruments ─────────────────────────────────────────────────────
	"0451:F432": "TI MSP430 LaunchPad",
	"0451:BEF3": "TI CC Debugger",

	// ── Adafruit ──────────────────────────────────────────────────────────────
	"239A:8019": "Adafruit Feather M0",
	"239A:800B": "Adafruit Feather M0 (bootloader)",
	"239A:800F": "Adafruit METRO M0",
	"239A:801B": "Adafruit Feather M0 Express",
	"239A:0022": "Adafruit ItsyBitsy M0",

	// ── SEGGER ────────────────────────────────────────────────────────────────
	"1366:0101": "SEGGER J-Link",
	"1366:0105": "SEGGER J-Link Pro",
}

// ─── PortInfo ─────────────────────────────────────────────────────────────────

// PortInfo contiene toda la información descriptiva de un puerto COM.
type PortInfo struct {
	Name         string // "COM3"
	FriendlyName string // "USB Serial Port" (del WMI)
	ChipName     string // "WCH CH340 / CH341" (de la base VID/PID)
	Manufacturer string // "QinHeng Electronics"
	VID          string // "1A86"
	PID          string // "7523"
	SerialNumber string // número de serie del dispositivo (si existe)
	DeviceType   string // "USB", "PCI", "ACPI / integrado"
}

// VIDPID devuelve el par formateado, ej: "VID:1A86 PID:7523"
func (p PortInfo) VIDPID() string {
	if p.VID != "" && p.PID != "" {
		return fmt.Sprintf("VID:%s PID:%s", p.VID, p.PID)
	}
	return ""
}

// ─── WMI ─────────────────────────────────────────────────────────────────────

type win32PnPEntity struct {
	Name         string
	Manufacturer string
	DeviceID     string
}

// parseDeviceID descompone un DeviceID de WMI y rellena VID, PID, serial y tipo de bus.
// Ejemplo: "USB\VID_2341&PID_0043\95430343637351B0E090"
func parseDeviceID(deviceID string, info *PortInfo) {
	upper := strings.ToUpper(deviceID)

	// Tipo de bus
	switch {
	case strings.HasPrefix(upper, "USB\\"):
		info.DeviceType = "USB"
	case strings.HasPrefix(upper, "FTDIBUS\\"):
		info.DeviceType = "USB (FTDI)"
	case strings.HasPrefix(upper, "PCI\\"):
		info.DeviceType = "PCI"
	case strings.HasPrefix(upper, "ACPI\\"):
		info.DeviceType = "ACPI / integrado"
	}

	// VID y PID
	vidIdx := strings.Index(upper, "VID_")
	pidIdx := strings.Index(upper, "PID_")
	if vidIdx >= 0 && vidIdx+8 <= len(deviceID) {
		info.VID = strings.ToUpper(deviceID[vidIdx+4 : vidIdx+8])
	}
	if pidIdx >= 0 && pidIdx+8 <= len(deviceID) {
		info.PID = strings.ToUpper(deviceID[pidIdx+4 : pidIdx+8])
	}

	// Número de serie: última sección del DeviceID separada por "\"
	// Ej: "USB\VID_2341&PID_0043\95430343637351B0E090"  →  "95430343637351B0E090"
	// Se omite si parece un índice genérico (solo dígitos cortos) o está vacío.
	parts := strings.Split(deviceID, "\\")
	if len(parts) >= 3 {
		sn := parts[len(parts)-1]
		// Filtrar valores genéricos como "0000", "0001", etc.
		if len(sn) > 4 && !isAllDigits(sn) {
			info.SerialNumber = sn
		} else if len(sn) > 8 {
			// Números largos sí son reales (ej. en FTDI)
			info.SerialNumber = sn
		}
	}

	// Buscar en la base de datos VID/PID
	if info.VID != "" && info.PID != "" {
		key := info.VID + ":" + info.PID
		if name, ok := knownDevices[key]; ok {
			info.ChipName = name
		}
	}
}

func isAllDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// GetPortDescriptions consulta WMI (Win32_PnPEntity) y devuelve
// un mapa port→PortInfo con toda la información disponible.
func GetPortDescriptions() map[string]PortInfo {
	result := make(map[string]PortInfo)

	var entities []win32PnPEntity
	q := wmi.CreateQuery(&entities, "WHERE Name LIKE '%(COM%)'")
	if err := wmi.Query(q, &entities); err != nil {
		return result
	}

	for _, e := range entities {
		// El campo Name tiene el formato "Descripción (COMx)"
		openIdx := strings.LastIndex(e.Name, "(COM")
		if openIdx < 0 {
			continue
		}
		closeIdx := strings.Index(e.Name[openIdx:], ")")
		if closeIdx < 0 {
			continue
		}

		port := e.Name[openIdx+1 : openIdx+closeIdx]    // "COMx"
		friendly := strings.TrimSpace(e.Name[:openIdx]) // "USB Serial Port"

		mfr := strings.TrimSpace(e.Manufacturer)
		if strings.HasPrefix(mfr, "(") { // "(Standard port types)" → ignorar
			mfr = ""
		}

		info := PortInfo{
			Name:         port,
			FriendlyName: friendly,
			Manufacturer: mfr,
		}
		parseDeviceID(e.DeviceID, &info)

		result[port] = info
	}
	return result
}
