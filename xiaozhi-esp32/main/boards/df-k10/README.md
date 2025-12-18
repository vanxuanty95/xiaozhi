# DFRobot Xingkong Board K10

## Button Configuration
* A: Short press - Interrupt/Wake, Long press 1s - Volume up
* B: Short press - Interrupt/Wake, Long press 1s - Volume down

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
Xiaozhi Assistant -> Board Type -> DFRobot Xingkong Board K10
```

**Modify psram configuration:**

```
Component config -> ESP PSRAM -> SPI RAM config -> Mode (QUAD/OCT) -> Octal Mode PSRAM
```

**Build:**

```bash
idf.py build
```
