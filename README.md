# Helvionics Board Packages (`go.helvionics.tech/board`)

Out-of-tree TinyGo board definitions built on [go.helvionics.tech/soc](https://github.com/helvionics/soc). Every board exposes a standardized `package board` API (imported virtually as `import "board"` via TinyGo's `boardpackage` loader).

## Supported Boards

### RP2 (RP2040 / RP2350)
- `adafruit/feather-rp2040`
- `pimoroni/pico-plus2` (RP2350B + PSRAM)
- `pimoroni/tiny-2350` (RP2350A)
- `raspberrypi/pico` (RP2040)
- `raspberrypi/pico2` (RP2350A)
- `seeed/xiao-rp2040`
- `seeed/xiao-rp2350`

### ESP32
- `adafruit/feather-esp32s3-tft`
- `espressif/esp32-generic`
- `espressif/esp32c3-generic`
- `espressif/esp32c5-devkitc-1`
- `espressif/esp32c6-generic`
- `espressif/esp32h2-devkitm-1`
- `espressif/esp32p4-nano`
- `espressif/esp32s3-generic`
- `espressif/esp32s3-n16r8-devkit` (ESP32-S3 + 8 MB Octal PSRAM)
- `guition/esp32-s3-4848s040` (ESP32-S3 + 8 MB Octal PSRAM + 480x480 ST7701S RGB LCD)
- `lilygo/t3-v1.6.1` (ESP32-PICO-D4 + SX1276/SX1278 LoRa + SSD1306 OLED)
- `seeed/xiao-esp32c3`
- `seeed/xiao-esp32c6`
- `seeed/xiao-esp32s3`
- `waveshare/esp32p4-module-devkit` (ESP32-P4 + 32 MB in-package PSRAM)

### nRF52
- `adafruit/feather-nrf52840` (nRF52840)
- `bbc/microbit-v2` (nRF52833)
- `nordic/nrf52-dk` (nRF52832)
- `seeed/xiao-nrf52840` (nRF52840)

### STM32
- `st/bluepill` (STM32F103)
- `st/nucleo-g0b1re` (STM32G0B1)
- `st/nucleo-h753zi` (STM32H753)
- `st/nucleo-l432kc` (STM32L432)
- `st/nucleo-wl55jc` (STM32WL55)
- `st/stm32f4disco` (STM32F407)

### AVR
- `arduino/uno` (ATmega328P)

### SAM (Microchip SAMD21 / SAMD51)
- `adafruit/feather-m0` (ATSAMD21G18A)
- `adafruit/feather-m4` (ATSAMD51J19A)

### NXP (i.MX RT1062)
- `pjrc/teensy40` (MIMXRT1062)
- `pjrc/teensy41` (MIMXRT1062)

### Broadcom BCM (Baremetal Raspberry Pi)
- `raspberrypi/pi-1b` (BCM2835, PL011 UART)
- `raspberrypi/pi-2b` (BCM2836, PL011 UART)
- `raspberrypi/pi-3b` (BCM2837, mini UART + firmware GPIO expander)
- `raspberrypi/pi-zero-w` (BCM2835, mini UART)

## Standard `board` API

Each board package exports:
- Identification & LED: `Name`, `InitLED()`, `SetLED(bool)`, `ToggleLED()`
- Console & Input: `Serial() Console` (honors `-serial={usb,uart,none}`), `Button() hal.InputPin`
- Storage & Memory: `Flash() hal.BlockDevice`, `FlashDataStart() uintptr`, `FlashDataEnd() uintptr`, `PSRAM() []byte`
- System & Peripherals: `GetRNG() (uint32, error)`, `ResetReason() hal.ResetCause`, `ResetReasonRaw() uint32`, `CPUReset()`, `Watchdog() hal.Watchdog`, `DeepSleep() hal.DeepSleep`, `InitUSB()`, `DefaultI2C() (hal.I2C, error)`

Boards also own the peripheral instances of their chip, such as `UART0`, `SPI0`, `I2C0`, `PWM0`, `I2S0`, `TCC0` or `TIM1`; `soc` only provides the driver types and constructors. STM32 boards choose the timer behind the runtime clock with `stm32.SetTickTimer(reg.TIMx)` in `platformInit0`. Do not use that timer for anything else.

## Board Settings

The SoC targets have no defaults for these, so a board sets them in its `target.json` or `platformInit0`:

| SoC | Setting |
| :--- | :--- |
| RP2040, RP2350, RT1062 | `--defsym=__flash_size=<size>` |
| RP2040 | Second stage bootloader: inherit `soc/target/raspberrypi/rp2040/boot2` and define the flash chip parameters with `-DBOARD_...` in `cflags` |
| RT1062 | `.flash_config` section with the FlexSPI configuration block, see `pjrc/teensy4` |
| SAMD21, SAMD51 | `--defsym=_bootloader_size=<size>`, 0 without a bootloader |
| RP2350, ESP32, ESP32-S3, ESP32-P4 with PSRAM | `soc.psram` build tag and `--defsym=__psram_size=<size>` |
| RP2350 with PSRAM | `rp2.SetPSRAMCSPin(pin)` before `rp2.InitPlatform0()` |

## Usage

Select any board with `-target=pkg:go.helvionics.tech/board/<vendor>/<board>`:

```bash
tinygo build -o firmware.uf2 -target=pkg:go.helvionics.tech/board/pimoroni/tiny-2350 ./blinky
```
