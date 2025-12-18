# DFRobot ESP32-S3 AI Smart Camera Module

## Introduction
ESP32-S3 AI CAM is an intelligent camera module designed based on ESP32-S3 chip, specifically for video image processing and voice interaction, suitable for AI projects such as video surveillance, edge image recognition, and voice conversation.
![](https://ws.dfrobot.com.cn/FsTrGbrX2NZAwzWS8OSQGOGikuYA)

[Click to view detailed introduction](https://wiki.dfrobot.com.cn/SKU_DFR1154_ESP32_S3_AI_CAM)

[Click to view vision function demo](https://www.bilibili.com/video/BV1ktjSzNEUU/)

# Features
* Uses PDM microphone
* On-board OV3660 camera

## Button Configuration
* BOOT: Short press - Interrupt/Wake

## Build Configuration Commands

**Set build target to ESP32S3:**

```bash
idf.py set-target esp32s3
```

**Open menuconfig:**

```bash
idf.py menuconfig
```

**Select board:**

```
Xiaozhi Assistant -> Board Type -> DFRobot ESP32-S3 AI Smart Camera Module
```

**Modify psram configuration:**

```
Component config -> ESP PSRAM -> SPI RAM config -> Mode (QUAD/OCT) -> Octal Mode PSRAM
```

**Modify WiFi TX power to 10:**

```
Component config -> PHY -> (10)Max WiFi TX power (dBm)
```

**Build:**

```bash
idf.py build
```