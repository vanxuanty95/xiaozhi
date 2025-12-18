# Sibo Zhilian AI Companion Box

# Features
* Uses PDM microphone
* Uses common anode LED

## Button Configuration
* BUTTON3: Short press - Interrupt/Wake
* BUTTON1: Volume+
* BUTTON2: Volume-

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
Xiaozhi Assistant -> Board Type -> Sibo Zhilian AI Companion Box
```

**Modify psram configuration:**

```
Component config -> ESP PSRAM -> SPI RAM config -> Mode (QUAD/OCT) -> Octal Mode PSRAM
```

**Build:**

```bash
idf.py build
```