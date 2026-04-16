# Terminal Serial

Terminal serial interactiva para Windows con detección automática de dispositivos USB.

## Características

- Detección y listado de puertos COM disponibles con información detallada
- Identificación automática de chips por VID/PID (CH340, CP210x, FTDI, Arduino, ESP32, RPi Pico, y más)
- Selección interactiva de baud rate con valores preseleccionados por defecto (115200)
- Selección de terminador de línea: Ninguno, CR, LF, o CR+LF
- Salida en colores ANSI con soporte nativo en Windows 10+
- Envío y recepción simultáneos (goroutines independientes)
- Vuelve al menú de selección al desconectarse o escribir `exit`

## Requisitos

- Windows 10 o superior
- Go 1.21+

## Instalación

```bash
git clone https://github.com/maxterjunior/terminal-serial.git
cd terminal-serial
go build -o terminal-serial.exe .
```

## Uso

```bash
./terminal-serial.exe
```

Al iniciar, el programa guía al usuario por tres pasos:

1. **Selección de puerto** — lista todos los puertos COM con chip, fabricante, VID/PID y número de serie cuando están disponibles
2. **Baud rate** — selección con descripciones de uso común (9600, 115200, etc.)
3. **Terminador de línea** — CR, LF, CR+LF o ninguno

Una vez conectado, cada línea ingresada se envía al dispositivo. Los datos recibidos se muestran en tiempo real en cyan. Para salir escribir `exit` o presionar `Ctrl+C`.

## Dispositivos reconocidos

| Fabricante | Chips |
|---|---|
| FTDI | FT232RL, FT2232H, FT4232H, FT232H, FT-X |
| Silicon Labs | CP2102, CP2104, CP2105, CP2108, CP2110 |
| WCH / Qinheng | CH340, CH341, CH340K, CH343, CH348L |
| Prolific | PL2303, PL2303GC/GB/GT |
| Arduino | Uno, Mega, Leonardo, Zero, Due, MKR, Yún |
| Espressif | ESP32-S2, ESP32-S3 |
| Raspberry Pi | Pico, Pico (MicroPython) |
| STMicroelectronics | STM32 Virtual COM, ST-LINK/V2-1 |
| Microchip | MCP2221, MCP2221A |
| Nordic | nRF52 DK, nRF52840 DK |
| Texas Instruments | MSP430 LaunchPad, CC Debugger |
| Adafruit | Feather M0, METRO M0, ItsyBitsy M0 |
| SEGGER | J-Link, J-Link Pro |
| BBC | micro:bit |

## Dependencias

| Paquete | Uso |
|---|---|
| `go.bug.st/serial` | Comunicación serial multiplataforma |
| `github.com/AlecAivazis/survey/v2` | Menús interactivos en terminal |
| `github.com/StackExchange/wmi` | Consulta WMI para información de dispositivos |
| `golang.org/x/sys/windows` | Habilitación de ANSI en consola de Windows |
