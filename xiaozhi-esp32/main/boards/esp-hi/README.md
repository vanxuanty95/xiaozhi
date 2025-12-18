# ESP-Hi

## Introduction

<div align="center">
    <a href="https://oshwhub.com/esp-college/esp-hi"><b> LCSC Open Source Platform </b></a>
    |
    <a href="https://www.bilibili.com/video/BV1BHJtz6E2S"><b> Bilibili </b></a>
</div>

ESP-Hi is an ultra **low-cost** AI conversation robot based on ESP32C3 open-sourced by ESP Friends. ESP-Hi integrates a 0.96-inch color screen for displaying expressions, and **the robot dog has implemented dozens of actions**. Through full utilization of ESP32-C3 peripherals, only minimal board-level hardware is needed to achieve sound pickup and playback, while software is optimized to reduce memory and Flash usage, implementing **wake word detection** and multiple peripheral drivers under resource constraints. For hardware details, please refer to [LCSC Open Source Project](https://oshwhub.com/esp-college/esp-hi).

## WebUI

ESP-Hi x Xiaozhi has a built-in WebUI for controlling body movements. Please connect your phone and ESP-Hi to the same Wi-Fi network, and access `http://esp-hi.local/` on your phone to use it.

To disable, please uncheck `ESP_HI_WEB_CONTROL_ENABLED`, i.e., uncheck `Component config` → `Servo Dog Configuration` → `Web Control` → `Enable ESP-HI Web Control`.

## Configuration and Build Commands

Since ESP-Hi requires configuring many sdkconfig options, it is recommended to use the build script for compilation.

**Build**

```bash
python ./scripts/release.py esp-hi
```

For manual compilation, please refer to `esp-hi/config.json` to modify corresponding menuconfig options.

**Flash**

```bash
idf.py flash
```


> [!TIP]
>
> **Servo control will occupy ESP-Hi's USB Type-C interface**, preventing connection to computer (cannot flash/view running logs). If this happens, please follow these instructions:
>
> **Flash**
>
> 1. Disconnect ESP-Hi's power, keep only the head, do not connect the body.
> 2. Hold ESP-Hi's button and connect to computer.
> 
> At this point, ESP-Hi (ESP32C3) should be in flash mode and can be flashed from computer. After flashing is complete, you may need to reconnect power.
>
> **View log**
>
> Please set `CONFIG_ESP_CONSOLE_USB_SERIAL_JTAG=y`, i.e., `Component config` → `ESP System Settings` → `Channel for console output` select `USB Serial/JTAG Controller`. This will also disable servo control functionality.
