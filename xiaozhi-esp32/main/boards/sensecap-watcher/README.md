# Build Commands

## One-Click Build

```bash
python scripts/release.py sensecap-watcher
```

## Manual Configuration and Build

```bash
idf.py set-target esp32s3
```

**Configure**

```bash
idf.py menuconfig
```

Select board

```
Xiaozhi Assistant -> Board Type -> SenseCAP Watcher
```

Some additional configuration items in watcher are as follows, need to be selected in menuconfig.

```
CONFIG_BOARD_TYPE_SEEED_STUDIO_SENSECAP_WATCHER=y
CONFIG_ESPTOOLPY_FLASHSIZE_32MB=y
CONFIG_PARTITION_TABLE_CUSTOM_FILENAME="partitions/v2/32m.csv"
CONFIG_BOOTLOADER_CACHE_32BIT_ADDR_QUAD_FLASH=y
CONFIG_ESPTOOLPY_FLASH_MODE_AUTO_DETECT=n
CONFIG_IDF_EXPERIMENTAL_FEATURES=y
```

## Build and Flash

```bash
idf.py -DBOARD_NAME=sensecap-watcher build flash
```

Note: If the current device was shipped with SenseCAP firmware (non-Xiaozhi version), please be extra careful when handling flash firmware partition addresses to avoid accidentally erasing SenseCAP Watcher's own device information (EUI, etc.), otherwise the device will not be able to connect to the SenseCraft server correctly even if restored to SenseCAP firmware! Therefore, before flashing the firmware, please be sure to record the necessary information about the device to ensure a recovery method!

You can use the following command to back up production information

```bash
# firstly backup the factory information partition which contains the credentials for connecting the SenseCraft server
esptool.py --chip esp32s3 --baud 2000000 --before default_reset --after hard_reset --no-stub read_flash 0x9000 204800 nvsfactory.bin

```
