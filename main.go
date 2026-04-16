package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/AlecAivazis/survey/v2"
	"go.bug.st/serial"
)

// ─── Tipos ───────────────────────────────────────────────────────────────────

type lineEndingOption struct {
	label string
	value string
}

// ─── Datos de configuración ───────────────────────────────────────────────────

var baudRates = []int{
	1200, 2400, 4800, 9600, 14400, 19200, 38400, 57600, 115200, 230400, 460800, 921600,
}

var lineEndings = []lineEndingOption{
	{"Ninguno         (sin terminador)", ""},
	{`CR              (\r — Mac clásico)`, "\r"},
	{`LF              (\n — Unix/Linux)`, "\n"},
	{`CR+LF           (\r\n — Windows / mayoría de terminales)`, "\r\n"},
}

// ─── Selección de puerto ──────────────────────────────────────────────────────

func selectPort() (string, PortInfo) {
	for {
		ports, err := serial.GetPortsList()
		if err != nil {
			fmt.Println("Error al listar puertos:", err)
			os.Exit(1)
		}
		if len(ports) == 0 {
			fmt.Println("\n  No se encontraron puertos seriales. Conecta un dispositivo y presiona Enter...")
			bufio.NewReader(os.Stdin).ReadString('\n')
			continue
		}

		descriptions := GetPortDescriptions()

		// Construir opciones para survey con descripción alineada
		options := make([]string, len(ports))
		for i, p := range ports {
			info, ok := descriptions[p]
			if !ok {
				info = PortInfo{Name: p, FriendlyName: "Puerto serial"}
			}

			// Nombre principal: chip conocido si existe, si no el nombre de Windows
			mainName := info.FriendlyName
			if info.ChipName != "" {
				mainName = info.ChipName
			}

			line := fmt.Sprintf("%-5s  ─  %-38s", p, mainName)

			// Añadir metadatos extra en orden de relevancia
			if info.ChipName != "" && info.FriendlyName != "" && info.FriendlyName != info.ChipName {
				line += fmt.Sprintf("  (%s)", info.FriendlyName)
			}
			if info.DeviceType != "" {
				line += fmt.Sprintf("  [%s]", info.DeviceType)
			}
			if info.VIDPID() != "" {
				line += fmt.Sprintf("  [%s]", info.VIDPID())
			}
			if info.Manufacturer != "" {
				line += fmt.Sprintf("  {%s}", info.Manufacturer)
			}
			if info.SerialNumber != "" {
				line += fmt.Sprintf("  S/N:%s", info.SerialNumber)
			}
			options[i] = line
		}

		var selected string
		err = survey.AskOne(&survey.Select{
			Message:  "Puerto serial:",
			Options:  options,
			PageSize: 12,
		}, &selected, survey.WithIcons(func(icons *survey.IconSet) {
			icons.SelectFocus.Text = "▶"
		}))
		if err != nil {
			// Ctrl+C
			fmt.Println("\nSaliendo...")
			os.Exit(0)
		}

		for i, opt := range options {
			if opt == selected {
				info := descriptions[ports[i]]
				info.Name = ports[i]
				return ports[i], info
			}
		}
	}
}

// ─── Selección de baud rate ───────────────────────────────────────────────────

func selectBaudRate() int {
	options := make([]string, len(baudRates))
	defaultOption := ""
	for i, b := range baudRates {
		label := fmt.Sprintf("%7d bps", b)
		switch b {
		case 9600:
			label += "   (común en GPS, Bluetooth clásico)"
		case 115200:
			label += "   (Arduino, ESP32, STM32 — ★ más usado)"
			defaultOption = label
		case 57600:
			label += "   (algunos módems y radios)"
		case 460800, 921600:
			label += "   (alta velocidad — requiere hardware compatible)"
		}
		options[i] = label
	}
	if defaultOption == "" {
		defaultOption = options[8] // 115200 por índice
	}

	var selected string
	err := survey.AskOne(&survey.Select{
		Message:  "Velocidad (Baud Rate):",
		Options:  options,
		Default:  defaultOption,
		PageSize: len(options),
	}, &selected, survey.WithIcons(func(icons *survey.IconSet) {
		icons.SelectFocus.Text = "▶"
	}))
	if err != nil {
		os.Exit(0)
	}

	for i, opt := range options {
		if opt == selected {
			return baudRates[i]
		}
	}
	return 115200
}

// ─── Selección de line ending ─────────────────────────────────────────────────

func selectLineEnding() lineEndingOption {
	options := make([]string, len(lineEndings))
	for i, le := range lineEndings {
		options[i] = le.label
	}

	var selected string
	err := survey.AskOne(&survey.Select{
		Message:  "Final de línea:",
		Options:  options,
		Default:  options[3], // CR+LF por defecto
		PageSize: len(options),
	}, &selected, survey.WithIcons(func(icons *survey.IconSet) {
		icons.SelectFocus.Text = "▶"
	}))
	if err != nil {
		os.Exit(0)
	}

	for i, opt := range options {
		if opt == selected {
			return lineEndings[i]
		}
	}
	return lineEndings[3]
}

// ─── Confirmación ─────────────────────────────────────────────────────────────

func confirmConnect(portName string, info PortInfo, baud int, le lineEndingOption) bool {
	fmt.Println()

	// Nombre del dispositivo: chip conocido tiene prioridad
	deviceName := info.FriendlyName
	if info.ChipName != "" {
		deviceName = info.ChipName
		if info.FriendlyName != "" && info.FriendlyName != info.ChipName {
			deviceName += "  (" + info.FriendlyName + ")"
		}
	}

	fmt.Printf("  Puerto      : %s\n", portName)
	if deviceName != "" {
		fmt.Printf("  Dispositivo : %s\n", deviceName)
	}
	if info.Manufacturer != "" {
		fmt.Printf("  Fabricante  : %s\n", info.Manufacturer)
	}
	if info.VIDPID() != "" {
		fmt.Printf("  USB ID      : %s\n", info.VIDPID())
	}
	if info.SerialNumber != "" {
		fmt.Printf("  S/N         : %s\n", info.SerialNumber)
	}
	if info.DeviceType != "" {
		fmt.Printf("  Bus         : %s\n", info.DeviceType)
	}
	fmt.Printf("  Baud Rate   : %d bps\n", baud)
	fmt.Printf("  Line End    : %s\n", strings.Split(le.label, " ")[0])
	fmt.Println()

	var ok bool
	survey.AskOne(&survey.Confirm{
		Message: "¿Conectar?",
		Default: true,
	}, &ok)
	return ok
}

// ─── Terminal activa ──────────────────────────────────────────────────────────

const (
	cyan   = "\033[36m"
	yellow = "\033[33m"
	green  = "\033[32m"
	red    = "\033[31m"
	gray   = "\033[90m"
	bold   = "\033[1m"
	reset  = "\033[0m"
)

func runTerminal(portName string, baud int, le lineEndingOption) {
	mode := &serial.Mode{
		BaudRate: baud,
		DataBits: 8,
		Parity:   serial.NoParity,
		StopBits: serial.OneStopBit,
	}

	sp, err := serial.Open(portName, mode)
	if err != nil {
		fmt.Printf(red+"\n  Error al abrir %s: %s\n"+reset, portName, err)
		fmt.Print(gray + "  Presiona Enter para volver al menú..." + reset)
		bufio.NewReader(os.Stdin).ReadString('\n')
		return
	}
	defer sp.Close()

	fmt.Println()
	fmt.Printf(green+bold+"  Conectado a %s @ %d bps"+reset+"\n", portName, baud)
	fmt.Println(gray + "  Escribe un mensaje y Enter para enviar. Escribe 'exit' o Ctrl+C para salir." + reset)
	fmt.Println(gray + "  ─────────────────────────────────────────────────────────────────" + reset)
	fmt.Println()

	quit := make(chan struct{})
	var once sync.Once
	closeQuit := func() { once.Do(func() { close(quit) }) }

	var wg sync.WaitGroup

	// Goroutine: leer del puerto → stdout (en cyan)
	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]byte, 256)
		for {
			select {
			case <-quit:
				return
			default:
			}
			sp.SetReadTimeout(100 * time.Millisecond)
			n, err := sp.Read(buf)
			if n > 0 {
				fmt.Print(cyan + string(buf[:n]) + reset)
			}
			if err != nil && err != io.EOF {
				select {
				case <-quit:
				default:
					fmt.Println(red + "\n  Error de lectura: " + err.Error() + reset)
					closeQuit()
				}
				return
			}
		}
	}()

	// Señal del SO (Ctrl+C)
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		closeQuit()
	}()

	// Leer stdin → enviar al puerto
	scanner := bufio.NewScanner(os.Stdin)
	for {
		select {
		case <-quit:
			goto disconnect
		default:
		}

		fmt.Print(yellow + "> " + reset)
		if !scanner.Scan() {
			break
		}
		line := scanner.Text()

		if strings.EqualFold(strings.TrimSpace(line), "exit") {
			break
		}

		_, err := sp.Write([]byte(line + le.value))
		if err != nil {
			fmt.Println(red + "  Error al enviar: " + err.Error() + reset)
			break
		}
	}

disconnect:
	closeQuit()
	signal.Stop(sigCh)
	wg.Wait()

	fmt.Println()
	fmt.Println(gray + "  ─────────────────────────────────────────────────────────────────" + reset)
	fmt.Printf(yellow+"  Desconectado de %s\n"+reset, portName)
	fmt.Print(gray + "  Presiona Enter para volver al menú..." + reset)
	bufio.NewReader(os.Stdin).ReadString('\n')
}

// ─── Main ─────────────────────────────────────────────────────────────────────

func main() {
	enableWindowsANSI()

	fmt.Println(cyan + bold)
	fmt.Println("  ╔══════════════════════════════════════╗")
	fmt.Println("  ║        TERMINAL SERIAL  v2.0         ║")
	fmt.Println("  ╚══════════════════════════════════════╝")
	fmt.Println(reset)

	for {
		portName, portInfo := selectPort()
		baud := selectBaudRate()
		le := selectLineEnding()

		if !confirmConnect(portName, portInfo, baud, le) {
			fmt.Println()
			continue
		}

		runTerminal(portName, baud, le)
	}
}
