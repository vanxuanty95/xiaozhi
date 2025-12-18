
#ifndef _BOARD_CONFIG_H_
#define _BOARD_CONFIG_H_

#include <driver/gpio.h>


#define BOARD_DISPLAY_280X240   1 //1.83寸屏,分辨率284x240


#define AUDIO_INPUT_SAMPLE_RATE  24000
#define AUDIO_OUTPUT_SAMPLE_RATE 24000
#define AUDIO_INPUT_REFERENCE    false  // Set to true if using reference input for AEC

#define AUDIO_I2S_MIC_GPIO_WS   GPIO_NUM_4
#define AUDIO_I2S_MIC_GPIO_SCK  GPIO_NUM_5
#define AUDIO_I2S_MIC_GPIO_DIN  GPIO_NUM_6
#define AUDIO_I2S_SPK_GPIO_DOUT GPIO_NUM_7
#define AUDIO_I2S_SPK_GPIO_BCLK GPIO_NUM_15
#define AUDIO_I2S_SPK_GPIO_LRCK GPIO_NUM_16

#define BUILTIN_LED_GPIO        GPIO_NUM_48
#define BOOT_BUTTON_GPIO        GPIO_NUM_0
#define VOLUME_UP_BUTTON_GPIO   GPIO_NUM_39
#define VOLUME_DOWN_BUTTON_GPIO GPIO_NUM_40

#define DISPLAY_SDA GPIO_NUM_10
#define DISPLAY_SCL GPIO_NUM_9
#define DISPLAY_DC GPIO_NUM_8
#define DISPLAY_CS GPIO_NUM_14
#define DISPLAY_RES GPIO_NUM_18
#if BOARD_DISPLAY_280X240
#define DISPLAY_WIDTH   284
#define DISPLAY_HEIGHT  240
#define DISPLAY_OFFSET_X  36
#define DISPLAY_OFFSET_Y  0
#else
#define DISPLAY_WIDTH   320
#define DISPLAY_HEIGHT  240
#define DISPLAY_OFFSET_X  0
#define DISPLAY_OFFSET_Y  0
#endif
#define DISPLAY_SWAP_XY  true
#define DISPLAY_MIRROR_X false
#define DISPLAY_MIRROR_Y true
#define BACKLIGHT_INVERT false
#define DISPLAY_BACKLIGHT_PIN GPIO_NUM_13
#define DISPLAY_BACKLIGHT_OUTPUT_INVERT false

// LIS2DH12
#define DEGREE_CAL                  (180.0/3.1416)
#define I2C_MASTER_SCL_IO           GPIO_NUM_11         /*!< gpio number for I2C master clock */
#define I2C_MASTER_SDA_IO           GPIO_NUM_12         /*!< gpio number for I2C master data  */
#define I2C_MASTER_NUM              I2C_NUM_0           /*!< I2C port number for master dev */
#define I2C_MASTER_TX_BUF_DISABLE   0                   /*!< I2C master do not need buffer */
#define I2C_MASTER_RX_BUF_DISABLE   0                   /*!< I2C master do not need buffer */
#define I2C_MASTER_FREQ_HZ          100000              /*!< I2C master clock frequency */

// switch
#define OSTB_XIAOZHI_RAW    1

#define OSTB_STRING      "ostb_set"
#define OSTB_STRING_LANG "ostb_set_lang"


#define AUDIO_I2S_GPIO_MCLK     GPIO_NUM_5
#define AUDIO_I2S_GPIO_WS       GPIO_NUM_16
#define AUDIO_I2S_GPIO_BCLK     GPIO_NUM_15
#define AUDIO_I2S_GPIO_DIN      GPIO_NUM_7
#define AUDIO_I2S_GPIO_DOUT     GPIO_NUM_6

#define AUDIO_CODEC_PA_PIN       GPIO_NUM_4
#define AUDIO_CODEC_I2C_SDA_PIN  GPIO_NUM_12
#define AUDIO_CODEC_I2C_SCL_PIN  GPIO_NUM_11
#define AUDIO_CODEC_ES8311_ADDR  ES8311_CODEC_DEFAULT_ADDR
#define AUDIO_CODEC_ES7210_ADDR  ES7210_CODEC_DEFAULT_ADDR


#endif // _BOARD_CONFIG_H_
