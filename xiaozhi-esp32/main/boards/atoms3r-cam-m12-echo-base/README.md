# AtomS3R CAM/M12 + Echo Base

## Introduction

<div align="center">
    <a href="https://docs.m5stack.com/zh_CN/core/AtomS3R%20Cam"><b> AtomS3R CAM Product Page </b></a>
    |
    <a href="https://docs.m5stack.com/zh_CN/core/AtomS3R-M12"><b> AtomS3R M12 Product Page </b></a>
    |
    <a href="https://docs.m5stack.com/zh_CN/atom/Atomic%20Echo%20Base"><b> Echo Base Product Page </b></a>
</div>

AtomS3R CAM and AtomS3R M12 are IoT programmable controllers launched by M5Stack based on ESP32-S3-PICO-1-N8R8, equipped with cameras. Atomic Echo Base is a voice recognition base designed specifically for M5 Atom series hosts, using an integrated solution of ES8311 mono audio decoder, MEMS microphone and NS4150B power amplifier.

Both development boards **have no screen and no additional buttons**, requiring voice wake-up. When necessary, use `idf.py monitor` to view logs to determine running status.

> ![NOTE]
>
> Starting from version [TBD], due to dependency library not supporting OV3660 sensor, AtomS3R M12 cannot use camera recognition functionality.
>
> AtomS3R CAM is not affected; AtomS3R M12 using older XiaoZhi firmware is not affected.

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

- `Xiaozhi Assistant` → `Board Type` → Select `AtomS3R CAM/M12 + Echo Base`
- `Xiaozhi Assistant` → `IoT Protocol` → Select `MCP Protocol` to enable camera recognition functionality
- `Partition Table` → `Custom partition CSV file` → Delete original content, enter `partitions/v2/8m.csv`
- `Serial flasher config` → `Flash size` → Select `8 MB`

Press `S` to save, press `Q` to exit.

**Build**

```bash
idf.py build
```

**Flash**

Connect AtomS3R CAM/M12 to computer, hold the side RESET button until the green light below the RESET button flashes.

```bash
idf.py flash
```

After flashing is complete, press the RESET button once to restart.
