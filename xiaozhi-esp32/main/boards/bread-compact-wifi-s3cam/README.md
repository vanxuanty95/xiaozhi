Hardware is based on ESP32S3CAM development board, code is modified from bread-compact-wifi-lcd
The camera used is OV2640
Note: Because the camera occupies many IOs, it occupies two pins USB 19 and 20 of ESP32S3
For wiring method, refer to the pin definitions in config.h file

 
# Build Configuration Commands

**Set build target to ESP32S3:**

```bash
idf.py set-target esp32s3
```

**Open menuconfig:**

```bash
idf.py menuconfig
```

**Select board:**

```bash
Xiaozhi Assistant -> Board Type -> Breadboard New Wiring (WiFi) + LCD + Camera
```

**Configure camera sensor:**

> **Note:** Confirm the camera sensor model, ensure the model is within the support range of esp_cam_sensor. The current board uses OV2640, which is within the support range.

Enable support for the corresponding model in menuconfig by following these steps:

1. **Navigate to sensor configuration:**
   ```
   (Top) → Component config → Espressif Camera Sensors Configurations → Camera Sensor Configuration → Select and Set Camera Sensor
   ```

2. **Select sensor model:**
   - Select the required sensor model (OV2640)

3. **Configure sensor parameters:**
   - Press → to enter sensor detailed settings
   - Enable **Auto detect**
   - Recommended to adjust **default output format** to **YUV422** and appropriate resolution size
   - (Currently supports YUV422, RGB565, YUV422 saves more memory space)

**Build and flash:**

```bash
idf.py build flash
```
