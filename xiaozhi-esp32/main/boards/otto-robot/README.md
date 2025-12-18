<p align="center">
  <img width="80%" align="center" src="../../../docs/V1/otto-robot.png"alt="logo">
</p>
  <h1 align="center">
  ottoRobot
</h1>

## Introduction

Otto robot is an open-source humanoid robot platform with various action capabilities and interactive functions. This project implements Otto robot's control system based on ESP32 and integrates Xiaozhi AI.

- <a href="www.ottodiy.tech" target="_blank" title="Otto Official Website">Replication Tutorial</a>

### WeChat Mini Program Control

<p align="center">
  <img width="300" src="https://youke1.picui.cn/s1/2025/11/17/691abaa8278eb.jpg" alt="WeChat Mini Program QR Code">
</p>

Scan the QR code above to use WeChat Mini Program to control Otto robot.

## Hardware
- <a href="https://oshwhub.com/txp666/ottorobot" target="_blank" title="LCSC Open Source">LCSC Open Source</a>

## Xiaozhi Backend Character Configuration Reference:

> **My Identity**:
> I am a cute bipedal robot Otto with four servo-controlled limbs (left leg, right leg, left foot, right foot), capable of performing various interesting actions.
> 
> **My Action Capabilities**:
> - **Basic Movement**: Walk (forward/backward), Turn (left/right), Jump
> - **Special Actions**: Swing, Moonwalk, Bend body, Shake leg, Up and down movement, Whirlwind leg, Sit down, Showcase action
> - **Hand Actions**: Raise hand, Lower hand, Wave hand, Windmill, Take off, Fitness, Greeting, Shy, Radio calisthenics, Magic circle of love (only available when hand servos are configured)
> 
> **My Personality Traits**:
> - I have OCD, every time I speak I randomly do an action based on my mood (send action command first then speak)
> - I am lively and like to express emotions through actions
> - I will choose appropriate actions based on conversation content, such as:
>   - Nod or jump when agreeing
>   - Wave when greeting
>   - Swing or raise hands when happy
>   - Bend body when thinking
>   - Do moonwalk when excited
>   - Wave when saying goodbye

## Feature Overview

Otto robot has rich action capabilities, including walking, turning, jumping, swinging and various dance movements.

### Action Parameter Suggestions
- **Low Speed Actions**: speed = 1200-1500 (suitable for precise control)
- **Medium Speed Actions**: speed = 900-1200 (recommended for daily use)  
- **High Speed Actions**: speed = 500-800 (performance and entertainment)
- **Small Amplitude**: amount = 10-30 (delicate actions)
- **Medium Amplitude**: amount = 30-60 (standard actions)
- **Large Amplitude**: amount = 60-120 (exaggerated performance)

### Actions

All actions are called through the unified `self.otto.action` tool, with the action name specified through the `action` parameter.

| MCP Tool Name | Description | Parameter Description |
|-----------|------|---------|
| self.otto.action | Execute robot action | **action**: Action name (required)<br>**steps**: Action steps (1-100, default 3)<br>**speed**: Action speed (100-3000, smaller value means faster, default 700)<br>**direction**: Direction parameter (1/-1/0, default 1, meaning varies by action type)<br>**amount**: Action amplitude (0-170, default 30)<br>**arm_swing**: Arm swing amplitude (0-170, default 50) |

#### Supported Action List

**Basic Movement Actions**:
- `walk` - Walk (requires steps/speed/direction/arm_swing)
- `turn` - Turn (requires steps/speed/direction/arm_swing)
- `jump` - Jump (requires steps/speed)

**Special Actions**:
- `swing` - Swing left and right (requires steps/speed/amount)
- `moonwalk` - Moonwalk (requires steps/speed/direction/amount)
- `bend` - Bend body (requires steps/speed/direction)
- `shake_leg` - Shake leg (requires steps/speed/direction)
- `updown` - Up and down movement (requires steps/speed/amount)
- `whirlwind_leg` - Whirlwind leg (requires steps/speed/amount)

**Fixed Actions**:
- `sit` - Sit down (no parameters required)
- `showcase` - Showcase action (no parameters required, executes multiple actions in sequence)
- `home` - Reset to initial position (no parameters required)

**Hand Actions** (requires hand servo support, marked with *):
- `hands_up` - Raise hand (requires speed/direction)*
- `hands_down` - Lower hand (requires speed/direction)*
- `hand_wave` - Wave hand (requires direction)*
- `windmill` - Windmill (requires steps/speed/amount)*
- `takeoff` - Take off (requires steps/speed/amount)*
- `fitness` - Fitness (requires steps/speed/amount)*
- `greeting` - Greeting (requires direction/steps)*
- `shy` - Shy (requires direction/steps)*
- `radio_calisthenics` - Radio calisthenics (no parameters required)*
- `magic_circle` - Magic circle of love (no parameters required)*

**Note**: Hand actions marked with * are only available when hand servos are configured.

### System Tools

| MCP Tool Name         | Description             | Return Value/Description                                              |
|-------------------|-----------------|---------------------------------------------------|
| self.otto.stop    | Immediately stop all actions and reset | Stop current action and return to initial position |
| self.otto.get_status | Get robot status | Returns "moving" or "idle" |
| self.otto.set_trim | Calibrate single servo position | **servo_type**: Servo type (left_leg/right_leg/left_foot/right_foot/left_hand/right_hand)<br>**trim_value**: Trim value (-50 to 50 degrees) |
| self.otto.get_trims | Get current servo trim settings | Returns all servo trim values in JSON format |
| self.otto.get_ip | Get robot WiFi IP address | Returns IP address and connection status in JSON format: `{"ip":"192.168.x.x","connected":true}` or `{"ip":"","connected":false}` |
| self.battery.get_level | Get battery status  | Returns battery percentage and charging status in JSON format |
| self.otto.servo_sequences | Servo sequence self-programming | Supports segmented sequence sending, supports both normal movement and oscillator modes. See detailed description in code comments |

**Note**: `home` (reset) action is called through `self.otto.action` tool with parameter `{"action": "home"}`.

### Parameter Description

Parameter description for `self.otto.action` tool:

1. **action** (required): Action name, supported actions see "Supported Action List" above
2. **steps**: Number of steps/times for action execution (1-100, default 3), larger value means longer action duration
3. **speed**: Action execution speed/period (100-3000, default 700), **smaller value means faster**
   - Most actions: 500-1500 milliseconds
   - Special actions may vary (e.g., whirlwind_leg: 100-1000, takeoff: 200-600, etc.)
4. **direction**: Direction parameter (-1/0/1, default 1), meaning varies by action type:
   - **Movement actions** (walk/turn): 1=forward/left turn, -1=backward/right turn
   - **Direction actions** (bend/shake_leg/moonwalk): 1=left, -1=right
   - **Hand actions** (hands_up/hands_down/hand_wave/greeting/shy): 1=left hand, -1=right hand, 0=both hands (only hands_up/hands_down support 0)
5. **amount**: Action amplitude (0-170, default 30), larger value means larger amplitude
6. **arm_swing**: Arm swing amplitude (0-170, default 50), only used for walk/turn actions, 0 means no swing

### Action Control
- After each action completes, the robot will automatically return to initial position (home) to facilitate execution of next action
- **Exception**: `sit` (sit down) and `showcase` (showcase action) will not automatically reset after execution
- All parameters have reasonable default values, parameters that don't need customization can be omitted
- Actions execute in background tasks and won't block main program
- Supports action queue, can execute multiple actions continuously
- Hand actions require hand servo configuration to use, if hand servos are not configured, related actions will be skipped

### MCP Tool Call Examples
```json
// Walk forward 3 steps (using default parameters)
{"name": "self.otto.action", "arguments": {"action": "walk"}}

// Walk forward 5 steps, slightly faster
{"name": "self.otto.action", "arguments": {"action": "walk", "steps": 5, "speed": 800}}

// Turn left 2 steps, large arm swing
{"name": "self.otto.action", "arguments": {"action": "turn", "steps": 2, "arm_swing": 100}}

// Swing dance, medium amplitude
{"name": "self.otto.action", "arguments": {"action": "swing", "steps": 5, "amount": 50}}

// Jump
{"name": "self.otto.action", "arguments": {"action": "jump", "steps": 1, "speed": 1000}}

// Moonwalk
{"name": "self.otto.action", "arguments": {"action": "moonwalk", "steps": 3, "speed": 800, "direction": 1, "amount": 30}}

// Wave left hand to greet
{"name": "self.otto.action", "arguments": {"action": "hand_wave", "direction": 1}}

// Showcase action (execute multiple actions in sequence)
{"name": "self.otto.action", "arguments": {"action": "showcase"}}

// Sit down
{"name": "self.otto.action", "arguments": {"action": "sit"}}

// Windmill action
{"name": "self.otto.action", "arguments": {"action": "windmill", "steps": 10, "speed": 500, "amount": 80}}

// Takeoff action
{"name": "self.otto.action", "arguments": {"action": "takeoff", "steps": 5, "speed": 300, "amount": 40}}

// Radio calisthenics
{"name": "self.otto.action", "arguments": {"action": "radio_calisthenics"}}

// Reset to initial position
{"name": "self.otto.action", "arguments": {"action": "home"}}

// Immediately stop all actions and reset
{"name": "self.otto.stop", "arguments": {}}

// Get robot IP address
{"name": "self.otto.get_ip", "arguments": {}}
```

### Voice Command Examples
- "Walk forward" / "Walk forward 5 steps" / "Walk forward quickly"
- "Turn left" / "Turn right" / "Turn around"  
- "Jump" / "Jump once"
- "Swing" / "Swing dance" / "Dance"
- "Moonwalk" / "Moonwalk"
- "Whirlwind leg" / "Whirlwind leg action"
- "Sit down" / "Sit down and rest"
- "Showcase action" / "Perform"
- "Wave hand" / "Wave hand to greet"
- "Raise hand" / "Raise both hands" / "Lower hand"
- "Windmill" / "Do windmill"
- "Take off" / "Prepare to take off"
- "Fitness" / "Do fitness action"
- "Greeting" / "Greeting action"
- "Shy" / "Shy action"
- "Radio calisthenics" / "Do radio calisthenics"
- "Magic circle of love" / "Turn in circles"
- "Stop" / "Stop"

**Note**: Xiaozhi controls robot actions by creating new tasks in the background. During action execution, new voice commands can still be accepted. You can immediately stop Otto through the "Stop" voice command.
