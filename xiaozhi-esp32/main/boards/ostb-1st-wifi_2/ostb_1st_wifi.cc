#include "wifi_board.h"
#include "codecs/box_audio_codec.h"
#include "display/lcd_display.h"
#include "system_reset.h"
#include "application.h"
#include "button.h"
#include "config.h"
#include "power_save_timer.h"
#include "led/single_led.h"
#include "assets/lang_config.h"
#include "power_manager.h"

#include <esp_log.h>
#include <esp_lcd_panel_vendor.h>
#include <wifi_station.h>
#include <driver/i2c_master.h>

#include <driver/rtc_io.h>
#include <driver/gpio.h>
#include <esp_sleep.h>

#include <esp_lcd_nv3023.h>
#include "settings.h"

#include <math.h>
#include "ssid_manager.h"

#if CONFIG_OSTB_SENSORS_LIS2DH12
#include "lis2dh12.h"
#endif

#define TAG "OSTB_1ST_WIFI"
#define TAG2 "LedStripControl"

LV_FONT_DECLARE(font_puhui_basic_20_4);
LV_FONT_DECLARE(font_awesome_20_4);

#if CONFIG_OSTB_SENSORS_LIS2DH12
// LIS2DH12
static i2c_bus_handle_t i2c_bus = nullptr;
static lis2dh12_handle_t lis2dh12 = nullptr;
#endif

static const nv3023_lcd_init_cmd_t lcd_init_cmds[] = {
    {0xfd,(const uint8_t[]){0x06,0x08},2,0},
	{0x61,(const uint8_t[]){0x07,0x04},2,0},
	{0x62,(const uint8_t[]){0x00,0x44,0x45},3,0},
	{0x63,(const uint8_t[]){0x41,0x07,0x12,0x12},4,0},
	{0x64,(const uint8_t[]){0x37},1,0},
	{0x65,(const uint8_t[]){0x09,0x10,0x21},3,0},
	{0x66,(const uint8_t[]){0x09,0x10,0x21},3,0},
	{0x67,(const uint8_t[]){0x20,0x40},2,0},
	{0x68,(const uint8_t[]){0x90,0x4c,0x7C,0x66},4,0},
	{0xb1,(const uint8_t[]){0x0F,0x02,0x01},3,0},
	{0xB4,(const uint8_t[]){0x01},1,0},
	{0xB5,(const uint8_t[]){0x02,0x02,0x0a,0x14},4,0},
	{0xB6,(const uint8_t[]){0x04,0x01,0x9f,0x00,0x02},5,0},
	{0xdf,(const uint8_t[]){0x11},1,0},
	{0xE2,(const uint8_t[]){0x13,0x00,0x00,0x30,0x33,0x3f},6,0},
	{0xE5,(const uint8_t[]){0x3f,0x33,0x30,0x00,0x00,0x13},6,0},
	{0xE1,(const uint8_t[]){0x00,0x57},2,0},
	{0xE4,(const uint8_t[]){0x58,0x00},2,0},
	{0xE0,(const uint8_t[]){0x01,0x03,0x0d,0x0e,0x0e,0x0c,0x15,0x19},8,0},
	{0xE3,(const uint8_t[]){0x1a,0x16,0x0C,0x0f,0x0e,0x0d,0x02,0x01},8,0},
	{0xE6,(const uint8_t[]){0x00,0xff},2,0},
	{0xE7,(const uint8_t[]){0x01,0x04,0x03,0x03,0x00,0x12},6,0},
	{0xE8,(const uint8_t[]){0x00,0x70,0x00},3,0},
	{0xEc,(const uint8_t[]){0x52},1,0},
	{0xF1,(const uint8_t[]){0x01,0x01,0x02},3,0},
	{0xF6,(const uint8_t[]){0x09,0x10,0x00,0x00},4,0},
	{0xfd,(const uint8_t[]){0xfa,0xfc},2,0},
	{0x3a,(const uint8_t[]){0x05},1,0},
	{0x35,(const uint8_t[]){0x00},1,0},
	{0x36,(const uint8_t[]){0x08},1,0},
	//{0x36,(const uint8_t[]){0xc8},1,0},
	//{0x36,(const uint8_t[]){0x78},1,0},
	//{0x36,(const uint8_t[]){0xa8},1,0},
	{0x21,(const uint8_t[]){0},0,0},
	{0x11,(const uint8_t[]){0},0,200},
	{0x29,(const uint8_t[]){0},0,10},
};

class OSTB_1ST_WIFI : public WifiBoard {
private:
    i2c_master_bus_handle_t i2c_bus_;
    Button boot_button_;
    Button volume_up_button_;
    Button volume_down_button_;
    SpiLcdDisplay* display_;
    PowerSaveTimer* power_save_timer_;
    PowerManager* power_manager_;
    esp_lcd_panel_io_handle_t panel_io_ = nullptr;
    esp_lcd_panel_handle_t panel_ = nullptr;
    
#if CONFIG_OSTB_SENSORS_LIS2DH12
    static void new_angle_calculate(lis2dh12_acce_value_t *sample)
    {
        int16_t new_angle_x;
        //int16_t new_angle_y;
        int16_t new_angle_z;
        new_angle_x = (int16_t)(atan2((float)sample->acce_x, (float)sample->acce_y) * DEGREE_CAL);
        //new_angle_y = (int16_t)(atan2((float)sample->acce_y, (float)sample->acce_x) * DEGREE_CAL);
        new_angle_z = (int16_t)(atan2((float)sample->acce_z, (float)sample->acce_x) * DEGREE_CAL);
        //printf("new_angle_x:%f, new_angle_y:%f, new_angle_z:%f \r\n", new_angle_x, new_angle_y, new_angle_z);
        
        lv_display_rotation_t cur_rotation = lv_display_get_rotation(NULL);
        // 水平放置时
        if(((new_angle_z >= -100) && ((new_angle_z <= -80))) ||\
           ((new_angle_z >= 100) && ((new_angle_z <= 80))))
        {
            //lv_display_set_rotation(NULL, LV_DISPLAY_ROTATION_0);
            //lv_display_send_event(lv_display_get_default(), LV_EVENT_RESOLUTION_CHANGED, NULL);
            return;
        }

        if(((new_angle_x >= -110) && (new_angle_x <= -70)) && (cur_rotation != LV_DISPLAY_ROTATION_0))
        {
            lv_display_set_rotation(NULL, LV_DISPLAY_ROTATION_0);
            lv_display_send_event(lv_display_get_default(), LV_EVENT_RESOLUTION_CHANGED, NULL);
            lv_display_set_offset(NULL, 40, 0);
        }
        else if((((new_angle_x >= -190) && (new_angle_x <= -150)) || ((new_angle_x >= 160) && (new_angle_x <= 180))) && (cur_rotation != LV_DISPLAY_ROTATION_90))
        {
            lv_display_set_rotation(NULL, LV_DISPLAY_ROTATION_90);
            lv_display_send_event(lv_display_get_default(), LV_EVENT_RESOLUTION_CHANGED, NULL);
            lv_display_set_offset(NULL, 0, 0);
        }
        else if(((new_angle_x >= 70) && (new_angle_x <= 110)) && (cur_rotation != LV_DISPLAY_ROTATION_180))
        {
            lv_display_set_rotation(NULL, LV_DISPLAY_ROTATION_180);
            lv_display_send_event(lv_display_get_default(), LV_EVENT_RESOLUTION_CHANGED, NULL);
            lv_display_set_offset(NULL, 0, 0);
        }
        else if(((new_angle_x >= -20) && (new_angle_x <= 20)) && (cur_rotation != LV_DISPLAY_ROTATION_270))
        {
            lv_display_set_rotation(NULL, LV_DISPLAY_ROTATION_270);
            lv_display_send_event(lv_display_get_default(), LV_EVENT_RESOLUTION_CHANGED, NULL);
            lv_display_set_offset(NULL, 0, 40);
        }
    }
#endif

#if CONFIG_OSTB_SENSORS_LIS2DH12
    static void lv_timer_lis2dh12_config(lv_timer_t * timer)
    {
        lis2dh12_config_t  lis2dh12_config;
        lis2dh12_get_config(lis2dh12, &lis2dh12_config);

        lis2dh12_config.temp_enable = LIS2DH12_TEMP_DISABLE;
        lis2dh12_config.odr = LIS2DH12_ODR_1HZ;
        lis2dh12_config.opt_mode = LIS2DH12_OPT_NORMAL;
        lis2dh12_config.z_enable = LIS2DH12_ENABLE;
        lis2dh12_config.y_enable = LIS2DH12_ENABLE;
        lis2dh12_config.x_enable = LIS2DH12_ENABLE;
        lis2dh12_config.bdu_status = LIS2DH12_DISABLE;
        lis2dh12_config.fs = LIS2DH12_FS_16G;
        lis2dh12_set_config(lis2dh12, &lis2dh12_config);
    }

    static void lv_timer_lis2dh12_get_data(lv_timer_t * timer)
    {
        uint16_t x_acc;
        uint16_t y_acc;
        uint16_t z_acc;
        lis2dh12_acce_value_t lis2dh12_acce_value = {0};

        lis2dh12_get_x_acc(lis2dh12, &x_acc);
        lis2dh12_get_y_acc(lis2dh12, &y_acc);
        lis2dh12_get_z_acc(lis2dh12, &z_acc);
        lis2dh12_get_acce(lis2dh12, &lis2dh12_acce_value);
        new_angle_calculate(&lis2dh12_acce_value);
    }
#endif
    
#if CONFIG_OSTB_SENSORS_LIS2DH12
    /**
     * @brief i2c master initialization
     */
    void lis2dh12_init()
    {
        i2c_config_t conf = {};
        conf.mode = I2C_MODE_MASTER;
        conf.sda_io_num = I2C_MASTER_SDA_IO;
        conf.sda_pullup_en = GPIO_PULLUP_ENABLE;
        conf.scl_io_num = I2C_MASTER_SCL_IO;
        conf.scl_pullup_en = GPIO_PULLUP_ENABLE;
        conf.master.clk_speed = I2C_MASTER_FREQ_HZ;
        i2c_bus = i2c_bus_create(I2C_MASTER_NUM, &conf);
        lis2dh12 = lis2dh12_create(i2c_bus, LIS2DH12_I2C_ADDRESS);

        if((lis2dh12 == nullptr) || (i2c_bus == nullptr)) return;
        if((lis2dh12 == NULL) || (i2c_bus == NULL)) return;

        esp_err_t err;
        lis2dh12_config_t  lis2dh12_config;
        err = lis2dh12_get_config(lis2dh12, &lis2dh12_config);
        if(err != ESP_OK)
        {
            lis2dh12_delete(&lis2dh12);
            i2c_bus_delete(&i2c_bus);
            return;
        }

        lis2dh12_config.temp_enable = LIS2DH12_TEMP_DISABLE;
        lis2dh12_config.odr = LIS2DH12_ODR_1HZ;
        lis2dh12_config.opt_mode = LIS2DH12_OPT_NORMAL;
        lis2dh12_config.z_enable = LIS2DH12_ENABLE;
        lis2dh12_config.y_enable = LIS2DH12_ENABLE;
        lis2dh12_config.x_enable = LIS2DH12_ENABLE;
        lis2dh12_config.bdu_status = LIS2DH12_DISABLE;
        lis2dh12_config.fs = LIS2DH12_FS_16G;
        lis2dh12_set_config(lis2dh12, &lis2dh12_config);

        //lv_timer_t * timer;
        //timer = lv_timer_create(lv_timer_lis2dh12_config, 1000,  nullptr);
        //lv_timer_set_repeat_count(timer, 1);
        lv_timer_create(lv_timer_lis2dh12_get_data, 1000,  nullptr);
    }
#endif

    void InitializePowerManager() {
        power_manager_ = new PowerManager(GPIO_NUM_38);
        power_manager_->OnChargingStatusChanged([this](bool is_charging) {
            if (is_charging) {
                //power_save_timer_->SetEnabled(false);
            } else {
                //power_save_timer_->SetEnabled(true);
            }
        });
    }

    void InitializeI2c() {
        // Initialize I2C bus for ES8311/ES7210 audio codecs
        i2c_master_bus_config_t i2c_bus_cfg = {
            .i2c_port = (i2c_port_t)1,
            .sda_io_num = AUDIO_CODEC_I2C_SDA_PIN,
            .scl_io_num = AUDIO_CODEC_I2C_SCL_PIN,
            .clk_source = I2C_CLK_SRC_DEFAULT,
            .glitch_ignore_cnt = 7,
            .intr_priority = 0,
            .trans_queue_depth = 0,
            .flags = {
                .enable_internal_pullup = 1,
            },
        };
        ESP_ERROR_CHECK(i2c_new_master_bus(&i2c_bus_cfg, &i2c_bus_));
        ESP_LOGI(TAG, "I2C bus initialized for audio codecs");
    }

    void InitializePowerSaveTimer() {
        rtc_gpio_init(GPIO_NUM_21);
        rtc_gpio_set_direction(GPIO_NUM_21, RTC_GPIO_MODE_OUTPUT_ONLY);
        rtc_gpio_set_level(GPIO_NUM_21, 1);
        
        power_save_timer_ = new PowerSaveTimer(-1, 60, 300);
        power_save_timer_->OnEnterSleepMode([this]() {
            ESP_LOGI(TAG, "Enabling sleep mode");
            display_->SetChatMessage("system", "");
            display_->SetEmotion("sleep_gif");
            GetBacklight()->SetBrightness(1);
        });
        power_save_timer_->OnExitSleepMode([this]() {
            display_->SetChatMessage("system", "");
            display_->SetEmotion("neutral");
            GetBacklight()->RestoreBrightness();
        });
        power_save_timer_->OnShutdownRequest([this]() {
            ESP_LOGI(TAG, "Shutting down");
            rtc_gpio_set_level(GPIO_NUM_21, 0);
            // Enable hold function to ensure constant levels during sleep
            rtc_gpio_hold_en(GPIO_NUM_21);
            esp_lcd_panel_disp_on_off(panel_, false); //Turn off display
            esp_deep_sleep_start();
        });
        power_save_timer_->SetEnabled(true);
    }


    void InitializeSpi() {
        spi_bus_config_t buscfg = {};
        buscfg.mosi_io_num = DISPLAY_SDA;
        buscfg.miso_io_num = GPIO_NUM_NC;
        buscfg.sclk_io_num = DISPLAY_SCL;
        buscfg.quadwp_io_num = GPIO_NUM_NC;
        buscfg.quadhd_io_num = GPIO_NUM_NC;
        buscfg.max_transfer_sz = DISPLAY_HEIGHT * 80 *sizeof(uint16_t);
        ESP_ERROR_CHECK(spi_bus_initialize(SPI3_HOST, &buscfg, SPI_DMA_CH_AUTO));
    }
    

    void InitializeButtons() {
        // Click multiple times to perform a factory reset
        boot_button_.OnMultipleClick([this]() {
            Settings settings(OSTB_STRING, true);
            settings.EraseAll();
            SsidManager::GetInstance().Clear();
            ResetWifiConfiguration();
        }, 6);

        boot_button_.OnClick([this]() {
            //display_->sys_unlock_screen_timer();
            power_save_timer_->WakeUp();
            auto& app = Application::GetInstance();
            if (app.GetDeviceState() == kDeviceStateStarting && !WifiStation::GetInstance().IsConnected()) {
                ResetWifiConfiguration();
            }
            app.ToggleChatState();
        });

        volume_up_button_.OnClick([this]() {
            power_save_timer_->WakeUp();
            auto codec = GetAudioCodec();
            auto volume = codec->output_volume() + 10;
            if (volume > 100) {
                volume = 100;
            }
            codec->SetOutputVolume(volume);
            GetDisplay()->ShowNotification(Lang::Strings::VOLUME + std::to_string(volume));
        });

        volume_up_button_.OnLongPress([this]() {
            power_save_timer_->WakeUp();
            GetAudioCodec()->SetOutputVolume(100);
            GetDisplay()->ShowNotification(Lang::Strings::MAX_VOLUME);
        });

        volume_down_button_.OnClick([this]() {
            power_save_timer_->WakeUp();
            auto codec = GetAudioCodec();
            auto volume = codec->output_volume() - 10;
            if (volume < 0) {
                volume = 0;
            }
#if 0            
            char lang_list[][12] = {"en-us","ja","zh-cn","zh-hk"};
            static int lang_index = 0;
            if(lang_index > 3) lang_index = 0;

            lv_i18n_set_locale(lang_list[lang_index]);

            Settings settings(OSTB_STRING, true);
            settings.SetString(OSTB_STRING_LANG, lang_list[lang_index]);
            ESP_LOGI(TAG, "lv_i18n_set_locale: %s, index: %d", lang_list[lang_index], lang_index);
            lang_index++;
#endif
            codec->SetOutputVolume(volume);
            GetDisplay()->ShowNotification(Lang::Strings::VOLUME + std::to_string(volume));
        });

        volume_down_button_.OnLongPress([this]() {
            power_save_timer_->WakeUp();
            GetAudioCodec()->SetOutputVolume(0);
            GetDisplay()->ShowNotification(Lang::Strings::MUTED);
        });
    } 

    void InitializeNv3023Display() {
        ESP_LOGD(TAG, "Install panel IO");
        esp_lcd_panel_io_spi_config_t io_config = NV3023_PANEL_IO_SPI_CONFIG(DISPLAY_CS, DISPLAY_DC, NULL, NULL);
        ESP_ERROR_CHECK(esp_lcd_new_panel_io_spi((esp_lcd_spi_bus_handle_t)SPI3_HOST, &io_config, &panel_io_));

        ESP_LOGD(TAG, "Install LCD driver");
        esp_lcd_panel_dev_config_t panel_config = {};
        nv3023_vendor_config_t vendor_config = {  // Uncomment these lines if use custom initialization commands
            .init_cmds = lcd_init_cmds,
            .init_cmds_size = sizeof(lcd_init_cmds) / sizeof(nv3023_lcd_init_cmd_t),
        };
        panel_config.reset_gpio_num = DISPLAY_RES;
        panel_config.rgb_ele_order = LCD_RGB_ELEMENT_ORDER_BGR;
        panel_config.bits_per_pixel = 16;
        panel_config.vendor_config = &vendor_config;

        ESP_ERROR_CHECK(esp_lcd_new_panel_nv3023(panel_io_, &panel_config, &panel_));
        ESP_ERROR_CHECK(esp_lcd_panel_reset(panel_));
        ESP_ERROR_CHECK(esp_lcd_panel_init(panel_));
        ESP_ERROR_CHECK(esp_lcd_panel_swap_xy(panel_, DISPLAY_SWAP_XY));
        ESP_ERROR_CHECK(esp_lcd_panel_mirror(panel_, DISPLAY_MIRROR_X, DISPLAY_MIRROR_Y));
        ESP_ERROR_CHECK(esp_lcd_panel_invert_color(panel_, true));
        ESP_ERROR_CHECK(esp_lcd_panel_disp_on_off(panel_, true));

        //extern const uint8_t HarmonyOS_Sans_SC_Regular[];
        //extern const int HarmonyOS_Sans_SC_Regular_size;
        ////fonts.text_font = lv_tiny_ttf_create_data(HarmonyOS_Sans_SC_Regular, HarmonyOS_Sans_SC_Regular_size, 20);

        display_ = new SpiLcdDisplay(panel_io_, panel_, DISPLAY_WIDTH, DISPLAY_HEIGHT, DISPLAY_OFFSET_X, DISPLAY_OFFSET_Y, 
            DISPLAY_MIRROR_X, DISPLAY_MIRROR_Y, DISPLAY_SWAP_XY);


    }

    void ShowLogo() {
        // 创建图片对象
        lv_obj_t * img = lv_img_create(lv_layer_top());
        if (img == NULL) {
            ESP_LOGE(TAG, "Failed to create LVGL image object");
            return;
        }

        LV_IMG_DECLARE(lv_img_ostb_logo);       //声明一个外部定义的图像资源
        lv_img_set_src(img, &lv_img_ostb_logo); // 设置图片源
        // 检查图片是否加载成功
        if (lv_img_get_src(img) == NULL) {
            ESP_LOGE("LVGL", "Failed to load image from /spiffs/logo.png");
            lv_obj_del(img);
            return;
        }

        // 居中显示图片
        lv_obj_center(img);
        ESP_LOGI("LVGL", "load image from logo.png");

        lv_obj_delete_delayed(img, 1000);
    }

public:
    OSTB_1ST_WIFI():
        boot_button_(BOOT_BUTTON_GPIO),
        volume_up_button_(VOLUME_UP_BUTTON_GPIO),
        volume_down_button_(VOLUME_DOWN_BUTTON_GPIO) {
        InitializePowerManager();
        InitializePowerSaveTimer();
        InitializeI2c();
        InitializeSpi();
        InitializeButtons();
        InitializeNv3023Display();
        GetBacklight()->RestoreBrightness();
#if CONFIG_OSTB_SENSORS_LIS2DH12
        lis2dh12_init();
#endif
        //ShowLogo();
        display_->SetEmotion("sleep_gif");
        vTaskDelay(pdMS_TO_TICKS(4000));
    }

    virtual AudioCodec* GetAudioCodec() override {
        static BoxAudioCodec audio_codec(
            i2c_bus_,
            AUDIO_INPUT_SAMPLE_RATE,
            AUDIO_OUTPUT_SAMPLE_RATE,
            AUDIO_I2S_GPIO_MCLK,
            AUDIO_I2S_GPIO_BCLK,
            AUDIO_I2S_GPIO_WS,
            AUDIO_I2S_GPIO_DOUT,
            AUDIO_I2S_GPIO_DIN,
            AUDIO_CODEC_PA_PIN,
            AUDIO_CODEC_ES8311_ADDR,
            AUDIO_CODEC_ES7210_ADDR,
#ifdef AUDIO_INPUT_REFERENCE
            AUDIO_INPUT_REFERENCE
#else
            false
#endif
        );
        return &audio_codec;
    }

    virtual Display* GetDisplay() override {
        return display_;
    }
    
    virtual Backlight* GetBacklight() override {
        static PwmBacklight backlight(DISPLAY_BACKLIGHT_PIN, DISPLAY_BACKLIGHT_OUTPUT_INVERT);
        return &backlight;
    }

    virtual bool GetBatteryLevel(int& level, bool& charging, bool& discharging) override {
        static bool last_discharging = false;
        charging = power_manager_->IsCharging();
        discharging = power_manager_->IsDischarging();
        if (discharging != last_discharging) {
            power_save_timer_->SetEnabled(discharging);
            last_discharging = discharging;
        }
        level = power_manager_->GetBatteryLevel();
        return true;
    }

    virtual void SetPowerSaveMode(bool enabled) override {
        if (!enabled) {
            power_save_timer_->WakeUp();
        }
        WifiBoard::SetPowerSaveMode(enabled);
    }
};

DECLARE_BOARD(OSTB_1ST_WIFI);
