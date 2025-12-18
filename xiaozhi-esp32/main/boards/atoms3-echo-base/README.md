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
Xiaozhi Assistant -> Board Type -> AtomS3 + Echo Base
```

**Disable voice wake-up:**

```
Xiaozhi Assistant -> [ ] Enable Voice Wake-up and Audio Processing -> Unselect
```

**Modify flash size:**

```
Serial flasher config -> Flash size -> 8 MB
```

**Modify partition table:**

```
Partition Table -> Custom partition CSV file -> partitions/v2/8m.csv
```

**Disable external PSRAM:**

```
Component config -> ESP PSRAM -> [ ] Support for external, SPI-connected RAM -> Unselect
```

**Build:**

```bash
idf.py build
```