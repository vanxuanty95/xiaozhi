# Due to the original microphone model being discontinued, Taijipai (JC3636W518) after July 2025 has replaced the microphone and changed the screen glass, so users with batch number greater than 2528 on the product label should select I2S Type PDM,

# New Dual Channel Configuration

# Build Configuration Commands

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
Xiaozhi Assistant -> Board Type -> Taijipai S3

Xiaozhi Assistant -> TAIJIPAI_S3_CONFIG -> taiji-pi-S3 I2S Type -> I2S Type PDM
```

**If dual channel is needed:**
```

Xiaozhi Assistant -> TAIJIPAI_S3_CONFIG -> Enable use 2 slot
```


**Modify PSRAM configuration:**

```
component config -> ESP PSRAM -> SPI RAM config -> Try to allocate memories of WiFi and LWIP in SPIRAM firstly. If failed, allocate internal memory

```

**Build:**

```bash
idf.py build
```
