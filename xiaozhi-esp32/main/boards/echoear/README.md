# EchoEar MiaoBan

## Introduction

<div align="center">
    <a href="https://oshwhub.com/esp-college/echoear"><b> LCSC Open Source Platform </b></a>
</div>

EchoEar MiaoBan is an intelligent AI development kit, equipped with ESP32-S3-WROOM-1 module, 1.85-inch QSPI circular touch screen, dual microphone array, supporting offline voice wake-up and sound source localization algorithms. For hardware details, please refer to [LCSC Open Source Project](https://oshwhub.com/esp-college/echoear).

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

### Basic Configuration
- `Xiaozhi Assistant` → `Board Type` → Select `EchoEar`

### UI Style Selection

EchoEar supports multiple different UI display styles, selectable via menuconfig:

- `Xiaozhi Assistant` → `Select display style` → Select display style

#### Available Styles

##### Emote Animation Style - Recommended
- **Configuration Option**: `USE_EMOTE_MESSAGE_STYLE`
- **Features**: Uses custom `EmoteDisplay` emote display system
- **Functions**: Supports rich emote animations, eye animations, status icon display
- **Applicable**: Smart assistant scenarios, providing more vivid human-computer interaction experience
- **Class**: `emote::EmoteDisplay`

**⚠️ Important**: Selecting this style requires additional custom resource file configuration:
1. `Xiaozhi Assistant` → `Flash Assets` → Select `Flash Custom Assets`
2. `Xiaozhi Assistant` → `Custom Assets File` → Enter resource file address:
   ```
   https://dl.espressif.com/AE/wn9_nihaoxiaozhi_tts-font_puhui_common_20_4-echoear.bin
   ```

##### Default Message Style
- **Configuration Option**: `USE_DEFAULT_MESSAGE_STYLE` (default)
- **Features**: Uses standard message display interface
- **Functions**: Traditional text and icon display interface
- **Applicable**: Standard conversation scenarios
- **Class**: `SpiLcdDisplay`

##### WeChat Message Style
- **Configuration Option**: `USE_WECHAT_MESSAGE_STYLE`
- **Features**: WeChat-like chat interface style
- **Functions**: WeChat-like message bubble display
- **Applicable**: Users who prefer WeChat style
- **Class**: `SpiLcdDisplay`

> **Note**: EchoEar uses 16MB Flash, requires dedicated partition table configuration to properly allocate storage space for applications, OTA updates, resource files, etc.

Press `S` to save, press `Q` to exit.

**Build**

```bash
idf.py build
```

**Flash**

Connect EchoEar to computer, **note to turn on power**, and run:

```bash
idf.py flash
```