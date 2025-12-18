# ESP-Spot

## Introduction

<div align="center">
    <a href="https://oshwhub.com/esp-college/esp-spot"><b> LCSC Open Source Platform </b></a>
    |
    <a href="https://www.bilibili.com/video/BV1ekRAYVEZ1/"><b> Bilibili Demo </b></a>
</div>

ESP-Spot is an intelligent voice interaction box open-sourced by ESP Friends, with built-in microphone, speaker, IMU inertial sensor, and can be powered by battery. ESP-Spot has no screen, but has an RGB indicator light and two buttons. For hardware details, please refer to [LCSC Open Source Project](https://oshwhub.com/esp-college/esp-spot).

ESP-Spot open source project uses ESP32-S3-WROOM-1-N16R8 module or ESP32-C5-WROOM-1-N8R8. If other Flash sizes are used when replicating, corresponding parameters need to be modified.


## Configuration and Build Commands

**Set build target**

```bash
idf.py set-target esp32s3 # Spot S3
# or
idf.py set-target esp32c5 # Spot C5
```

**Open menuconfig and configure**

```bash
idf.py menuconfig
```

Configure the following options:

- `Xiaozhi Assistant` → `Board Type` → Select `ESP-Spot-S3` / `ESP-Spot-C5`

Press `S` to save, press `Q` to exit.

**Build**

```bash
idf.py build
```

**Flash**

```bash
idf.py flash
```

> [!TIP]
>
> **If the computer cannot find the ESP-Spot serial port, try the following steps**
> 1. Open the front cover;
> 2. Remove the PCB board with the module;
> 3. Hold <kbd>BOOT</kbd> while inserting the PCB board back, be careful not to reverse it;
> 
> At this point, ESP-Spot should have entered download mode. After flashing is complete, you may need to re-insert the PCB board.

## Low Power

ESP-Spot supports Deep Sleep low power mode.

When in idle state for 10 minutes, ESP-Spot will automatically enter Deep Sleep mode. Press Key button or shake ESP-Spot to wake up.
