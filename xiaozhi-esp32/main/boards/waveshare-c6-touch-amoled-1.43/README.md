# Product Link

[Waveshare ESP32-C6-Touch-AMOLED-1.43](https://www.waveshare.net/shop/ESP32-C6-Touch-AMOLED-1.43.htm)
[Waveshare ESP32-C6-Touch-AMOLED-1.43-B](https://www.waveshare.net/shop/ESP32-C6-Touch-AMOLED-1.43-B.htm)

# Build Configuration Commands

**Clone Project**

```bash
git clone https://github.com/78/xiaozhi-esp32.git
```

**Enter Project**

```bash
cd xiaozhi-esp32
```

**Set Build Target to ESP32C6**

```bash
idf.py set-target esp32c6
```

**Open menuconfig**

```bash
idf.py menuconfig
```

**Select Board**

```bash
Xiaozhi Assistant -> Board Type -> Waveshare ESP32-C6-Touch-AMOLED-1.43
```

**Build**

```bash
idf.py build
```

**Download and Open Serial Terminal**

```bash
idf.py build flash monitor
```

