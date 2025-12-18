# AtomEchoS3R
## Introduction

AtomEchoS3R is an IoT programmable controller launched by M5Stack based on ESP32-S3-PICO-1-N8R8, using an integrated solution of ES8311 mono audio decoder, MEMS microphone and NS4150B power amplifier.

The development board **has no screen and no additional buttons**, requiring voice wake-up. When necessary, use `idf.py monitor` to view logs to determine running status.

## Configuration and Build Commands

**Set build target to ESP32S3**

```bash
idf.py set-target esp32s3
```

**Open menuconfig and configure**

```bash
idf.py menuconfig
```

Configure the following options:

- `Xiaozhi Assistant` → `Board Type` → Select `AtomEchoS3R`
- `Partition Table` → `Custom partition CSV file` → Delete original content, enter `partitions/v2/8m.csv`
- `Serial flasher config` → `Flash size` → Select `8 MB`
- `Component config` → `ESP PSRAM` → `Support for external, SPI-connected RAM` → `SPI RAM config` → Select `Octal Mode PSRAM`

Press `S` to save, press `Q` to exit.

**Build**

```bash
idf.py build
```

**Flash**

Connect AtomEchoS3R to computer, hold the side RESET button until the green light below the RESET button flashes.

```bash
idf.py flash
```

After flashing is complete, press the RESET button once to restart the device.
