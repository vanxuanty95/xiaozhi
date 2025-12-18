# Product Introduction URL

```http
https://e.tb.cn/h.6Gl2LC7rsrswQZp?tk=qFuaV9hzh0k CZ356
```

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
Xiaozhi Assistant -> Board Type -> zhengchen-1.54tft-ml307
```

**Build:**

```bash
idf.py build
```

**Download:**
```bash
idf.py build flash monitor
```

Download and display logs

**Generate firmware:**

```bash
idf.py merge-bin
```
