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
Xiaozhi Assistant -> Board Type -> AtomS3R + Echo Base
```

**Modify flash size:**

```
Serial flasher config -> Flash size -> 8 MB
```

**Modify partition table:**

```
Partition Table -> Custom partition CSV file -> partitions/v2/8m.csv
```

**Modify psram configuration:**

```
Component config -> ESP PSRAM -> SPI RAM config -> Mode (QUAD/OCT) -> Octal Mode PSRAM
```

**Build:**

```bash
idf.py build
```