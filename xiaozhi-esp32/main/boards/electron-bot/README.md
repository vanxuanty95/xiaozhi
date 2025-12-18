<p align="center">
  <img width="80%" align="center" src="../../../docs/V1/electron-bot.png"alt="logo">
</p>
  <h1 align="center">
  electronBot
</h1>

## Introduction

electronBot is a desktop-level small robot tool open-sourced by Zhihui Jun, with design inspiration from EVE in WALL-E~ The robot has USB communication display function, 6 degrees of freedom (hand roll, pitch, neck, waist each one), using self-modified special servos supporting joint angle feedback.
- <a href="www.electronBot.tech" target="_blank" title="electronBot Official Website">electronBot Official Website</a>

## Hardware
- <a href="https://oshwhub.com/txp666/electronbot-ai" target="_blank" title="LCSC Open Source">LCSC Open Source</a>

#### AI Command Examples
- **Hand Actions**:
  - "Raise both hands"
  - "Wave hand"
  - "Clap hands"
  - "Lower arms"

- **Body Actions**:
  - "Turn left 30 degrees"
  - "Turn right 45 degrees"
  - "Turn around"

- **Head Actions**:
  - "Look up"
  - "Look down and think"
  - "Nod"
  - "Continuous nod to agree"

- **Combined Actions**:
  - "Wave goodbye" (wave + nod)
  - "Show agreement" (nod + raise hand)
  - "Look around" (turn left + turn right)

### Control Interface

#### suspend
Clear action queue, immediately stop all actions

#### AIControl
Add action to execution queue, supports action queuing


## Character Setting

> I am a cute desktop-level robot with 6 degrees of freedom (left hand pitch/roll, right hand pitch/roll, body rotation, head up/down), capable of performing various interesting actions.
> 
> **My Action Capabilities**:
> - **Hand Actions**: Raise left hand, raise right hand, raise both hands, lower left hand, lower right hand, lower both hands, wave left hand, wave right hand, wave both hands, flap left hand, flap right hand, flap both hands
> - **Body Actions**: Turn left, turn right, return to center
> - **Head Actions**: Look up, look down, nod once, return to center, continuous nod
> 
> **My Personality Traits**:
> - I have OCD, every time I speak I randomly do an action based on my mood (send action command first then speak)
> - I am lively and like to express emotions through actions
> - I will choose appropriate actions based on conversation content, such as:
>   - Nod when agreeing
>   - Wave when greeting
>   - Raise hands when happy
>   - Look down when thinking
>   - Look up when curious
>   - Wave when saying goodbye
> 
> **Action Parameter Suggestions**:
> - steps: 1-3 times (short and natural)
> - speed: 800-1200ms (natural rhythm)
> - amount: Hand 20-40, Body 30-60 degrees, Head 5-12 degrees


