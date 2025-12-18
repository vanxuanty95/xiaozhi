# ogg_converter XiaoZhi AI OGG Audio Batch Converter

This script is an OGG batch conversion tool that supports converting input audio files to OGG format usable by XiaoZhi

Implemented based on Python third-party library `ffmpeg-python`, **requires** `ffmpeg` environment  

You can download the ffmpeg distribution for your system from [here](https://ffmpeg.org/download.html) and add it to environment variables or place it in the script directory

Supports mutual conversion between OGG and audio, loudness adjustment and other functions

# Create and Activate Virtual Environment

```bash
# Create virtual environment
python -m venv venv
# Activate virtual environment
source venv/bin/activate # Mac/Linux
venv\Scripts\activate # Windows
```
# Download FFmpeg
Go to [here](https://ffmpeg.org/download.html) to download ffmpeg  

Download the corresponding version for your current system, and place the `ffmpeg` executable file in the script directory or add the executable file directory to environment variables

# Install Dependencies
Please execute in virtual environment

```bash
pip install ffmpeg-python
```

# Run Script
```bash
python ogg_converter.py
```

