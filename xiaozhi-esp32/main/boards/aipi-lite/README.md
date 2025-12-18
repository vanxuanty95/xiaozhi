# Build Commands

## One-click Build

```bash
python scripts/release.py aipi-lite
```

## Manual Configuration Build

```bash
idf.py set-target esp32s3
```

**Configure**

```bash
idf.py menuconfig
```

Select board

```
Xiaozhi Assistant -> Board Type -> AIPI-Lite
```

## Build and Flash

```bash
idf.py -DBOARD_NAME=aipi-lite build flash
```

Note: If the current device was shipped with AiPi-Lite firmware (non-XiaoZhi version) before, please be especially careful when handling flash firmware partition addresses to avoid accidentally erasing AiPi-Lite's own device information (EUI, etc.), otherwise the device will not be able to connect to the server correctly even after restoring to Xorigin firmware! So before flashing firmware, please be sure to record the device's relevant necessary information to ensure there is a recovery method!

You can use the following command to backup production information

```bash
# firstly backup the factory information partition which contains the credentials for connecting the SenseCraft server
esptool.py --chip esp32s3 --baud 2000000 --before default_reset --after hard_reset --no-stub read_flash 0x9000 16384 nvsfactory.bin

```