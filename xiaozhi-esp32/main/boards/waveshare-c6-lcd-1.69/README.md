# Product Link

[Waveshare ESP32-C6-Touch-LCD-1.69](https://www.waveshare.net/shop/ESP32-C6-Touch-LCD-1.69.htm)
[Waveshare ESP32-C6-LCD-1.69](https://www.waveshare.net/shop/ESP32-C6-LCD-1.69.htm)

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
Xiaozhi Assistant -> Board Type -> Waveshare ESP32-C6-LCD-1.69
```

**Build**

```bash
idf.py build
```

**Download and Open Serial Terminal**

```bash
idf.py build flash monitor
```
# Button Operations
## BOOT Button
**Single click before connecting to server: Enter network configuration mode**
**Single click after connecting to server: Wake up, interrupt**

## PWR Button
**Double click: Screen off/on**
**Long press: Power on/off**