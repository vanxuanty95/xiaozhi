#!/usr/bin/env python3
"""
Bulk translate Chinese comments in board files to English
"""
import re
import os
from pathlib import Path

# Comprehensive Chinese to English translations
translations = [
    # Common patterns
    (r'液晶屏控制IO初始化', 'LCD control IO initialization'),
    (r'初始化液晶屏驱动芯片', 'Initialize LCD driver chip'),
    (r'启用保持功能，确保睡眠期间电平不变', 'Enable hold function to ensure level remains unchanged during sleep'),
    (r'关闭显示', 'Turn off display'),
    (r'初始时，拉高.*引脚，保证.*模块正常工作', 'Initially pull GPIO high to ensure module works normally'),
    (r'启动按键监听', 'Start button monitoring'),
    (r'初始化工具', 'Initialize tools'),
    (r'设置屏幕亮度', 'Set screen brightness'),
    (r'重新配网', 'Reconfigure network'),
    (r'墨水屏初始化', 'E-paper initialization'),
    (r'清空屏幕', 'Clear screen'),
    (r'刷buffer到墨水屏', 'Flush buffer to e-paper'),
    (r'局部刷新初始化', 'Partial refresh initialization'),
    (r'不需要频繁闪烁，间隔指示效果更好', 'No need to flash frequently, interval indication works better'),
    (r'打印引脚状态', 'Print pin status'),
    (r'设置引脚.*模式为输出', 'Set pin mode to output'),
    (r'设置引脚.*模式为输入', 'Set pin mode to input'),
    (r'复位 LCD 与 TouchPad', 'Reset LCD and TouchPad'),
    (r'启用喇叭功放', 'Enable speaker amplifier'),
    (r'复位摄像头', 'Reset camera'),
    (r'不初始化新的 SCCB，使用现有的 I2C 总线', 'Do not initialize new SCCB, use existing I2C bus'),
    (r'使用现有的 I2C 总线句柄', 'Use existing I2C bus handle'),
    (r'获取引脚.*的电平状态', 'Get pin level status'),
    (r'将引脚电平设置为', 'Set pin level to'),
    (r'长按无处理', 'Long press no action'),
    (r'短按无处理', 'Short press no action'),
    (r'解决部分开机黑屏的问题', 'Fix some boot black screen issues'),
    (r'前.*按钮采用.*adc按钮', 'Buttons use ADC buttons'),
    (r'是否双工', 'Whether duplex'),
    (r'是否使用参考输入，实现回声消除', 'Whether to use reference input for echo cancellation'),
    (r'启用参考输入通道', 'Enable reference input channel'),
    (r'输入通道数', 'Number of input channels'),
    (r'麦克风增益解决收音太小的问题', 'Microphone gain to fix low recording volume issue'),
    (r'物联网初始化，添加对 AI 可见设备', 'IoT initialization, add AI-visible devices'),
    (r'基础动作控制', 'Basic action control'),
    (r'机器人的基础动作', "Robot's basic actions"),
    (r'向前移动', 'Move forward'),
    (r'向后移动', 'Move backward'),
    (r'向左转', 'Turn left'),
    (r'向右转', 'Turn right'),
    (r'立即停止当前动作', 'Immediately stop current action'),
    (r'扩展动作控制', 'Advanced action control'),
    (r'机器人的扩展动作', "Robot's advanced actions"),
    (r'前后摇摆', 'Sway back and forth'),
    (r'趴下', 'Lie down'),
    (r'左右摇摆', 'Sway left and right'),
    (r'收回腿部', 'Retract legs'),
    (r'握手', 'Shake hand'),
    (r'伸懒腰', 'Stretch back legs'),
    (r'向前跳跃', 'Jump forward'),
    (r'灯光控制', 'Light control'),
    (r'获取灯是否打开', 'Get whether the light is on'),
    (r'复用 I2C 总线', 'Reuse I2C bus'),
    (r'考虑到部分复刻使用了不可动摄像头的设计，默认启用翻转', 'Considering some replicas use fixed camera design, enable flip by default'),
    (r'定义设备的属性', 'Define device properties'),
    (r'获取灯光效果编号', 'Get light effect number'),
    (r'前进', 'Move forward'),
    (r'后退', 'Move backward'),
    (r'SPI初始化', 'SPI initialization'),
    (r'在.*类之前添加新的显示类', 'Add new display class before'),
    (r'如果电池电量数据不足，则读取电池电量数据', 'If battery data is insufficient, read battery data'),
    (r'如果电池电量数据充足，则每.*个 tick 读取一次电池电量数据', 'If battery data is sufficient, read battery data every N ticks'),
    (r'将 ADC 值添加到队列中', 'Add ADC value to queue'),
    (r'定义电池电量区间', 'Define battery level ranges'),
    (r'低于最低值时', 'Below minimum value'),
    (r'高于最高值时', 'Above maximum value'),
    (r'线性插值计算中间值', 'Linear interpolation to calculate intermediate values'),
    (r'如果电量已经满了，则不再显示充电中', 'If battery is full, no longer show charging'),
    (r'没有区分充电和放电，所以直接返回相反状态', 'No distinction between charging and discharging, so directly return opposite state'),
    (r'初始化充电引脚', 'Initialize charging pin'),
    (r'创建电池电量检查定时器', 'Create battery level check timer'),
    (r'初始化 ADC', 'Initialize ADC'),
    (r'电池电量', 'Battery level'),
    (r'检测.*是否插入', 'Detect.*insertion'),
    (r'检测.*电池指示', 'Detect.*battery indicator'),
    (r'检测.*秒数', 'Detection.*seconds'),
    (r'5V升压输出', '5V boost output'),
    (r'4G模块使能', '4G module enable'),
    (r'电源控制引脚', 'Power control pin'),
    (r'电源键检测引脚', 'Power button detection pin'),
    (r'adc检测公共unit', 'ADC detection common unit'),
    (r'音频', 'Audio'),
    (r'按键', 'Button'),
    (r'屏幕', 'Screen'),
    (r'电源管理', 'Power management'),
    # Additional patterns
    (r'Battery level区间.*分压电阻', 'Battery level range - voltage divider resistor'),
    (r'静态标志：是否暂停电量更新', 'Static flag: whether to pause battery update'),
    (r'如果电量更新被暂停.*则跳过更新', 'If battery update is paused, skip update'),
    (r'ADC值.*平均值.*电量', 'ADC value.*average.*battery level'),
    (r'充电检测引脚配置完成', 'Charging detection pin configuration completed'),
    (r'充电检测引脚未配置，不进行充电状态检测', 'Charging detection pin not configured, charging status detection disabled'),
    (r'暂停/恢复电量更新.*用于动作执行时屏蔽更新', 'Pause/resume battery update - used to mask updates during action execution'),
    (r'Otto机器人控制器.*MCP协议版本', 'Otto robot controller - MCP protocol version'),
    (r'用于存储舵机序列的JSON字符串', 'JSON string for storing servo sequence'),
    (r'坐下', 'Sit down'),
    (r'广播体操', 'Radio calisthenics'),
    (r'爱的魔力转圈圈', 'Magic circle of love'),
    (r'大风车', 'Windmill'),
    (r'起飞', 'Take off'),
    (r'健身', 'Fitness'),
    (r'针对圆形Screen调整位置', 'Adjust position for circular Screen'),
    (r'针对圆形Screen调整底部对话框位置，避免被圆角遮挡', 'Adjust bottom dialog position for circular Screen to avoid being blocked by rounded corners'),
    (r'限制宽度，避免文字贴边', 'Limit width to avoid text touching edge'),
    (r'确保音量在有效范围内', 'Ensure volume is within valid range'),
    (r'显示通知前检查实际变化', 'Check actual change before showing notification'),
    (r'设置静态实例指针', 'Set static instance pointer'),
    (r'watcher 是通过长按滚轮进行开机的.*需要等待滚轮释放', 'Watcher is powered on by long pressing the knob, need to wait for knob release'),
    (r'每隔.*加一', 'Increment every.*'),
    (r'长按.*恢复出厂设置', 'Long press.*to restore factory settings'),
    (r'使每次刷新的起始列数索引是.*的倍数.*以满足.*的要求', 'Make the starting column index of each refresh a multiple of.*to meet.*requirements'),
    (r'工厂生产测试使用', 'For factory production testing'),
    (r'对于不带摄像头的版本.*所以先恢复背光亮度', 'For versions without camera.*so restore backlight brightness first'),
    (r'Electron Bot机器人控制器.*MCP协议版本', 'Electron Bot robot controller - MCP protocol version'),
    (r'手部动作', 'Hand actions'),
    (r'举左手', 'Raise left hand'),
    (r'举右手', 'Raise right hand'),
    (r'举双手', 'Raise both hands'),
    (r'放左手', 'Lower left hand'),
    (r'放右手', 'Lower right hand'),
    (r'放双手', 'Lower both hands'),
    (r'挥左手', 'Wave left hand'),
    (r'挥右手', 'Wave right hand'),
    (r'挥双手', 'Wave both hands'),
    (r'拍打左手', 'Flap left hand'),
    (r'拍打右手', 'Flap right hand'),
    (r'拍打双手', 'Flap both hands'),
    (r'身体动作', 'Body actions'),
    (r'左转', 'Turn left'),
    (r'右转', 'Turn right'),
    (r'回中心', 'Return to center'),
    (r'头部动作', 'Head actions'),
    (r'抬头', 'Look up'),
    (r'低头', 'Look down'),
    (r'点头一次', 'Nod once'),
    (r'连续点头', 'Continuous nod'),
    (r'系统动作', 'System actions'),
    (r'复位到初始位置', 'Reset to initial position'),
    (r'触摸时长阈值.*超过.*视为长按', 'Touch duration threshold.*exceed.*considered as long press'),
    (r'检测触摸开始', 'Detect touch start'),
    (r'转换为毫秒', 'Convert to milliseconds'),
    (r'检测触摸释放', 'Detect touch release'),
    (r'只有短触才触发', 'Only short touch triggers'),
    (r'创建定时器.*间隔', 'Create timer.*interval'),
    (r'如果使用自定义初始化命令，请取消注释这些行', 'If using custom initialization commands, uncomment these lines'),
    (r'低电平静音', 'Low level mute'),
    (r'电量已满，不再显示充电中', 'Battery full, no longer show charging'),
    (r'注册电源状态变更回调函数', 'Register power state change callback function'),
    (r'关机', 'Shutdown'),
    (r'取消 PWR_EN 使能', 'Disable PWR_EN'),
    (r'防止关机后误唤醒', 'Prevent accidental wakeup after shutdown'),
    (r'内部下拉', 'Internal pull-down'),
    (r'关闭电源使能', 'Disable power enable'),
    (r'确保所有外设已关闭', 'Ensure all peripherals are closed'),
    (r'自定义LCD显示器类，用于圆形Screen适配', 'Custom LCD display class for circular Screen adaptation'),
]

def translate_file(file_path):
    """Translate Chinese text in a single file"""
    try:
        with open(file_path, 'r', encoding='utf-8') as f:
            content = f.read()
        
        original_content = content
        
        # Apply all translations
        for pattern, replacement in translations:
            content = re.sub(pattern, replacement, content, flags=re.IGNORECASE)
        
        # Only write if content changed
        if content != original_content:
            with open(file_path, 'w', encoding='utf-8') as f:
                f.write(content)
            return True
        return False
    except Exception as e:
        print(f'Error processing {file_path}: {e}')
        return False

def main():
    """Main function to translate all board files"""
    board_dir = Path('main/boards')
    if not board_dir.exists():
        print(f"Error: {board_dir} does not exist")
        return
    
    # Find all board files
    board_files = []
    for ext in ['*.cc', '*.h', '*.c']:
        board_files.extend(board_dir.rglob(ext))
    
    print(f"Found {len(board_files)} board files to process")
    
    translated_count = 0
    for file_path in board_files:
        if translate_file(file_path):
            translated_count += 1
            print(f"Translated: {file_path}")
    
    print(f"\nTranslation complete! Translated {translated_count} files")

if __name__ == '__main__':
    main()

