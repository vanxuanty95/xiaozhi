# XiaoZhi YunLiao S3

## Introduction
XiaoZhi YunLiao S3 is a modified version of XiaoZhi AI project. It is the first mass-produced product with a 2.8-inch eye-friendly large screen, large fonts, and a 2000mAh large battery, with many innovations and optimizations.

## Merged Version
The merged version code is maintained in the main XiaoZhi AI project, following the main project's version updates, making it easy for users to extend and for third-party firmware extensions. Supports voice wake-up, voice interruption, OTA, 4G free switching and other functions.

>### Button Operations
>- **Power On**: In power-off state, long press for 1 second then release the button, it will automatically power on
>- **Power Off**: In power-on state, long press for 1 second then release the button, the title bar will display 'Please wait', then wait 2 seconds for automatic shutdown  
>- **Wake/Interrupt**: In normal conversation environment, single click the button
>- **Switch 4G/Wifi**: During startup or network configuration interface, double click the button within 1 second (requires 4G module installation)
>- **Reconfigure Network**: In power-on state, triple click the button within 1 second, it will automatically restart and enter network configuration interface

## Modified Version
The modified version has too many underlying changes, so the code is maintained separately and periodically merged with the main project code.

>### Why Modified Version
>- First to implement WeChat QR code network configuration
>- First to support single phone network configuration
>- First to support scanning QR code to access console
>- First to support Traditional Chinese, Japanese, and English interfaces
>- First full voice control mode
>- Exclusive one-click flashing script and other flashing methods

## Version Differences
>| Feature | Merged Version | Modified Version |
>| --- | --- | --- |
>| Voice Interruption | ✓ | ✓ |
>| 4G Function | ✓ | ✓ |
>| Auto Firmware Update | ✓ | X |
>| Third-party Firmware Support | ✓ | X |
>| Weather Standby Interface | X | ✓  |
>| Alarm Reminder | X | ✓  |
>| Network Music Playback | X | ✓  |
>| WeChat QR Code Network Config | X | ✓  |
>| Single Phone Network Config | X | ✓  |
>| QR Code Access Console | X | ✓  |
>| Traditional Chinese/Japanese/English Interface | X | ✓  |
>| Multi-language Support | X | ✓  |
>| External Bluetooth Speaker | X | ✓  |


# Build Configuration Commands

**Clone Project**

```bash
git clone https://github.com/78/xiaozhi-esp32.git
```

**Enter Project**

```bash
cd xiaozhi-esp32
```

**Set Build Target to ESP32S3**

```bash
idf.py set-target esp32s3
```

**Open menuconfig**

```bash
idf.py menuconfig
```

**Select Board**

```bash
- `Xiaozhi Assistant` → `Board Type` → Select `XiaoZhi YunLiao-S3` → Select `Enable Device-Side AEC`
```

**Build**

```bash
idf.py build
```

**Download and Open Serial Terminal**

```bash
idf.py build flash monitor
```

