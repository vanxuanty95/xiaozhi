# Acoustic Wave Testing
This GUI is used to test receiving PCM data from XiaoZhi devices via `udp` converted to time domain/frequency domain, can save audio of window length, used to judge noise frequency distribution and test the accuracy of acoustic wave transmission ASCII.

Firmware testing requires enabling `USE_AUDIO_DEBUGGER` and setting `AUDIO_DEBUG_UDP_SERVER` to the local address.
Acoustic wave `demod` can be output through `sonic_wifi_config.html` or uploaded to `PinMe`'s [XiaoZhi Acoustic Wave Network Config](https://iqf7jnhi.pinit.eth.limo) for acoustic wave testing

# Acoustic Wave Decoding Test Records

> `✓` means successful decoding when receiving raw PCM signal at I2S DIN, `△` means stable decoding requires noise reduction or additional operations, `X` means poor effect even after noise reduction (may decode partially but very unstable).
> Some ADCs require more fine-grained noise reduction adjustments during I2C configuration stage, due to device non-generality, only tested according to config provided in boards

| Device | ADC | MIC | Result | Notes |
| ---- | ---- | --- | --- | ---- |
| bread-compact | INMP441 | Integrated MEMEMIC | ✓ |
| atk-dnesp32s3-box | ES8311 | | ✓ |
| magiclick-2p5 | ES8311 | | ✓ |
| lichuang-dev  | ES7210 | | △ | Need to turn off INPUT_REFERENCE during testing
| kevin-box-2 | ES7210 | | △ | Need to turn off INPUT_REFERENCE during testing
| m5stack-core-s3 | ES7210 | | △ | Need to turn off INPUT_REFERENCE during testing
| xmini-c3 | ES8311 | | △ | Requires noise reduction
| atoms3r-echo-base | ES8311 | | △ | Requires noise reduction
| atk-dnesp32s3-box0 | ES8311 | | X | Can receive and decode, but packet loss rate is very high
| movecall-moji-esp32s3 | ES8311 | | X | Can receive and decode, but packet loss rate is very high