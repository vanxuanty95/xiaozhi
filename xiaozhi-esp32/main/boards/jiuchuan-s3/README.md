# Jiuchuan Xiaozhi AI Speaker

## 🛠️ Build Guide
**Development Environment**: ESP-IDF v5.4.1

### Build Steps:
> ⚠️ **Tip**: If accessing online libraries fails during compilation, try switching accelerator status, or modify the [idf_component.yml] file to replace with domestic mirror sources.

1. Open the project folder using VSCode;
2. Clean Project;
3. Set ESP-IDF version to `v5.4.1`;
4. Click the prompt in the bottom right corner of VSCode to generate [compile_commands.json] file;
5. Set target device to `[esp32s3] -> [JTAG]`;
6. Open **SDK Configuration Editor**;
7. Set **Board Type** to **Jiuchuan Technology**;
8. Save configuration and start compilation.

## 🔌 Flash Steps
1. Connect the speaker to the computer using a data cable;
2. After turning off the device power, long press the power button without releasing;
3. Select the corresponding serial port (COM Port) in the flashing tool;
4. Click the flash button and select UART mode;
5. Do not release the power button before flashing is complete.
