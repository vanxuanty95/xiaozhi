# OSTB 1st WIFI 2 Board Configuration

This is the board configuration for the OSTB 1st WIFI 2 development board.

## Hardware Specifications

- **MCU**: ESP32-S3
- **Display**: NV3023 TFT (1.83" 284x240 or 320x240)
- **Audio**: I2S speaker and microphone
- **Sensors**: LIS2DH12 accelerometer (optional, for auto-rotation)
- **Buttons**: Boot button, Volume Up/Down buttons

## Build Configuration Commands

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
Xiaozhi Assistant -> Board Type -> OSTB 1st WIFI 2
```

**Optional: Enable LIS2DH12 sensor (for auto-rotation):**

```
Xiaozhi Assistant -> Enable LIS2DH12 sensor support for OSTB boards
```

**Build:**

```bash
idf.py build
```

**Build and Flash:**

```bash
idf.py -DBOARD_NAME=ostb-1st-wifi_2 build flash
```

**Build, Flash and Monitor:**

```bash
idf.py -DBOARD_NAME=ostb-1st-wifi_2 build flash monitor
```

**Generate firmware:**

```bash
idf.py merge-bin
```

## One-Click Build

```bash
python scripts/release.py ostb-1st-wifi_2
```

## GPIO Pin Configuration

- **Audio**: MIC_WS=GPIO4, MIC_SCK=GPIO5, MIC_DIN=GPIO6, SPK_DOUT=GPIO7, SPK_BCLK=GPIO15, SPK_LRCK=GPIO16
- **Display**: SDA=GPIO10, SCL=GPIO9, DC=GPIO8, CS=GPIO14, RES=GPIO18
- **Backlight**: GPIO13
- **Buttons**: Boot=GPIO0, Volume Up=GPIO39, Volume Down=GPIO40
- **I2C**: SDA=GPIO12, SCL=GPIO11 (for LIS2DH12)
- **Power**: Charging detect=GPIO38

## Display Configuration

The board supports two display sizes:
- **1.83" screen**: 284x240 resolution with offset X=36
- **320x240 screen**: Standard resolution

## Features

- NV3023 display driver with custom initialization
- Optional LIS2DH12 accelerometer for auto-rotation
- Power management with battery monitoring
- Volume control buttons
- Acoustic WiFi provisioning support

## Notes

- LIS2DH12 sensor support is optional and disabled by default
- The board uses acoustic WiFi provisioning by default
- Display auto-rotation requires LIS2DH12 sensor to be enabled

## Microphone Configuration

The microphone settings have been optimized for stability, sensitivity, and noise reduction. The default configuration uses:

- **Hardware Gain**: 37.5 dB (balanced for stable operation)
- **Software Amplification**: 1.3x (configurable)
- **Noise Suppression**: Enabled (for better noise handling)

### Tuning Microphone Settings

To adjust microphone sensitivity and stability, edit `main/audio/codecs/box_audio_codec.cc`:

1. **Hardware Gain** (line ~24): Adjust `input_gain_` value
   - Lower values (30.0-35.0 dB): More stable, less sensitive, less noise
   - Default (37.5 dB): Balanced for most environments
   - Higher values (40.0-45.0 dB): More sensitive, may introduce noise/distortion

2. **Software Amplification** (line ~15): Adjust `MIC_SOFTWARE_AMPLIFICATION` define
   - Lower values (1.0-1.3): Better stability and noise reduction (recommended)
   - Default (1.3): Balanced amplification
   - Higher values (1.5-2.0): More sensitivity, may cause distortion

3. **Gain Test Mode**: Enable `ENABLE_MIC_GAIN_TEST_MODE` (set to 1) to automatically test gain values from 20.0 to 50.0 dB. Monitor the logs to find the optimal gain value for your environment.

### Troubleshooting

- **Too sensitive / Picking up background noise**: Reduce `input_gain_` (e.g., 35.0 dB) or `MIC_SOFTWARE_AMPLIFICATION` (e.g., 1.2)
- **Not sensitive enough / Missing speech**: Increase `input_gain_` (e.g., 40.0 dB) or `MIC_SOFTWARE_AMPLIFICATION` (e.g., 1.5)
- **Distortion or clipping**: Reduce both gain and amplification
- **Unstable behavior**: Ensure noise suppression is enabled (default) and reduce amplification

## Font Support

The board uses `font_puhui_basic_20_4` by default. For better support of Vietnamese characters (with diacritics like ẹ, ẵ, etc.) and other extended Unicode characters, you can:

1. Use the [Custom Assets Generator](https://github.com/78/xiaozhi-assets-generator) to create a custom font file with Vietnamese character support
2. The custom font will automatically replace the built-in font when loaded via the assets system

