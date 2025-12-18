# Usage Instructions

* [M5Stack Tab5 docs](https://docs.m5stack.com/zh_CN/core/Tab5)

## Quick Experience

Go to [M5Burner](https://docs.m5stack.com/zh_CN/uiflow/m5burner/intro) and select Tab5, search for Xiaozhi to download firmware

## Basic Usage

* idf version: v6.0-dev

1. Adjust idf_component.yml

Change
```yaml
  espressif/esp_video:
    version: ==1.3.1   # for compatibility. update version may need to modify this project code.
    rules:
    - if: target not in [esp32]
```
to
```yaml
  espressif/esp_video:
    version: '==0.7.0'
    rules:
    - if: target not in [esp32]
  espressif/esp_ipa: '==0.1.0'
```

2. Use release.py to build

```shell
python ./scripts/release.py m5stack-tab5
```

For manual compilation, please refer to `m5stack-tab5/config.json` to modify corresponding menuconfig options.

3. Build and flash program

```shell
idf.py flash monitor
```

> [!NOTE]
> Enter download mode: Long press reset button (about 2 seconds) until internal green LED indicator starts flashing rapidly, then release button.


## log

@2025/05/17 Test Issues

1. listening... needs to wait a few seconds to get voice input???
2. Brightness adjustment incorrect
3. Volume adjustment incorrect
 
## TODO
