# Xingzhi 1.54 METAL (wifi)

## Introduction
Xingzhi 1.54 METAL (wifi) is an upgraded version of Xingzhi 1.54, equipped with a 1.54-inch LCD screen and CST816 touch chip. It replaces physical buttons with touch interaction and upgrades the housing to aluminum alloy material, simultaneously optimizing the interaction experience and product quality and feel.

>### Button Operations
>- **Power On**: In power-off state, long press power button for 3 seconds to automatically power on (old hardware: long press power button for 1s to automatically power on)
>- **Power Off**: In power-on state, long press power button for 5 seconds to automatically power off (old hardware: will not automatically power off when USB is inserted)   
>- **Wake/Interrupt**: In normal conversation environment, click the middle touch button
>- **Reconfigure Network**: Within 1 second after power on, click the middle touch button to automatically restart and enter network configuration interface
>- **Increase Volume**: In power-on state, click the right touch button to increase volume. Long press the right touch button for 2s to continuously increase volume.
>- **Decrease Volume**: In power-on state, click the left touch button to decrease volume. Long press the left touch button for 2s to continuously decrease volume.

>### Sleep Operations
>- **Light Sleep**: After power on, maintain idle state for 60s, then enter light sleep (screen brightness adjusted to 1%)
>- **Deep Sleep**: After power on, maintain idle state for 300s, then enter deep sleep (automatic shutdown)
>- **Wake**: In light sleep state, click the middle touch button to wake the device (screen brightness restored)

# Compile Configuration Commands

**Clone Project**

```bash
git clone https://github.com/78/xiaozhi-esp32.git
```

**Enter Project**

```bash
cd xiaozhi-esp32
```

**Configure Compilation Target to ESP32S3**

```bash
idf.py set-target esp32s3
```

**Open menuconfig**

```bash
idf.py menuconfig
```

**Select Board**

```bash
- `Xiaozhi Assistant` → `Board Type` → Select `Xingzhi 1.54 METAL(wifi)`
```

**Compile**

```bash
idf.py build
```

**Download and Open Serial Terminal**

```bash
idf.py build flash monitor
```