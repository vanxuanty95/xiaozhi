## LCSC Practical ESP32-C3 Development Board

1. Development board information: https://wiki.lckfb.com/zh-hans/szpi-esp32c3

2. This development board has 8MB flash, pay attention to selecting the appropriate partition table when compiling:

```
Partition Table  --->
  Partition Table (Custom partition table CSV)  --->
  (partitions/v2/8m.csv) Custom partition CSV file
```
