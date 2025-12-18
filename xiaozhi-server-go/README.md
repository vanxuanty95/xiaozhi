# ✨ Xiaozhi AI Chatbot Backend Service (Commercial Version)

Xiaozhi AI is a voice interaction robot that combines powerful large models such as Qwen and DeepSeek, connecting multi-terminal devices (ESP32, Android, Python, etc.) through the MCP protocol to achieve efficient and natural human-computer dialogue.

This project is its backend service, aiming to provide a **commercial-grade deployment solution** - high concurrency, low cost, feature-complete, and ready to use out of the box.

<p align="center">
  <img src="https://github.com/user-attachments/assets/aa1e2f26-92d3-4d16-a74a-68232f34cca3" alt="Xiaozhi Architecture" width="600">
</p>

The project was initially based on [Xiage's ESP32 open source project](https://github.com/78/xiaozhi-esp32?tab=readme-ov-file), and has now formed a complete ecosystem supporting multiple client protocol-compatible access.

---

## ✨ Core Advantages

| Advantage | Description |
| ---------- | ---------------------------------------------------- |
| 🚀 High Concurrency | Single machine supports 3000+ online, distributed scalable to millions of users |
| 👥 User System | Complete user registration, login, and permission management capabilities |
| 💰 Payment Integration | Access payment systems to facilitate commercial closed loop |
| 🛠️ Flexible Model Access | Supports calling multiple large models through API, simplifies deployment, supports customized local deployment |
| 📈 Commercial Support | Provides 7×24 technical support and operation and maintenance guarantee |
| 🧠 Model Compatibility | Supports ASR (Doubao), TTS (EdgeTTS), LLM (OpenAI, Ollama), image-text explanation (Zhipu), etc. |

---

## ✅ Community Edition Feature List

* [x] Support websocket connection
* [x] Support PCM / Opus format voice dialogue
* [x] Support large models: ASR (Doubao streaming), TTS (EdgeTTS/Doubao), LLM (OpenAI API, Ollama)
* [x] Support voice control to call camera to recognize images (Zhipu API)
* [x] Support auto/manual/realtime three dialogue modes, support real-time dialogue interruption
* [x] Support ESP32 Xiaozhi client, Python client, Android client access without verification
* [x] OTA firmware distribution
* [x] Support MCP protocol (client / local / server), can access Amap, weather query, etc.
* [x] Support voice control to switch role sounds
* [x] Support voice control to switch preset roles
* [x] Support voice control to play music
* [x] Support standalone deployment service
* [x] Support local database sqlite
* [x] Support Coze workflow 
* [x] Support Docker deployment
## ✅Commercial Edition Feature List
* [x] All community edition features
* [x] Development team technical support
* [x] Free updates for subsequent core features
* [x] Commercial edition management backend with more functional options
* [x] Support multi-user management
* [x] Customizable welcome interface
* [x] Customizable copyright logo, use your own company's business logo
* [x] Customizable Agent role templates
* [x] Support more models
* [x] Support websocket and MQTT+UDP two communication protocols
* [x] Support TTS streaming generation and sending
* [x] Support voice cloning
* [x] Support knowledge base
* [x] Support customized tones (cosyvoice2, indextts)
* [x] Support OTA firmware upgrades
* [x] Support Coze workflow
* [x] Support Dify workflow
* [x] Deeply optimized response speed
* [x] Support user authentication, activation binding device
* [x] Support device management: unbind/disable
* [x] Support backend unbind device
* [x] Support user-defined Agent
* [x] Internationalization multi-language support: Chinese, English, Japanese, Spanish, Indonesian, etc.
* [x] Support MCP access points
* [x] Support network database
* [x] Support distributed deployment
* [x] Support local deployment of large models

Commercial edition test/experience address:

https://xiaozhi.xf.bj.cn/login

---

## 🚀 Quick Start

### 1. Download Release Version

> It is recommended to directly download the Release version, no need to configure the development environment:

👉 [Click to go to Releases page](https://github.com/AnimeAIChat/xiaozhi-server-go/releases)

* Select the version corresponding to your platform (such as Windows: `windows-amd64-server.exe`)
* `.upx.exe` is the compressed version with the same functionality but smaller size, suitable for remote deployment

---


### 2. Configure `.config.yaml`

* It is recommended to copy `config.yaml` and rename it to `.config.yaml`
* Configure fields such as model, WebSocket, OTA address as needed
* It is not recommended to delete field structures on your own

#### WebSocket Address Configuration (Required)

```yaml
web:
  websocket: ws://your-server-ip:8000
```

Used for OTA service to distribute connection address to clients. ESP32 clients will automatically connect to WS from this address, no need to manually configure.

Note: If debugging on a local network, your-server-ip should be configured as **the computer's IP on the local network**, and the terminal device and the computer are on the same network segment, so that the device can connect to the service on the computer through this IP address.

#### OTA Address Configuration (Required)

```text
http://your-server-ip:8080/api/ota/
```

> ESP32 firmware has built-in OTA address, make sure this service address is available. **After the service runs, you can enter this address in the browser to confirm that the service can be accessed**.

ESP32 devices can modify the OTA address in the network interface to switch backend services without re-flashing firmware.

#### Configure ASR, LLM, TTS

Configure related model services according to the format of the configuration file, try not to add or remove fields

---

## 💬 MCP Protocol Configuration

Reference: `src/core/mcp/README.md`

---

## 🧪 Source Code Installation and Running

### Prerequisites

* Go 1.24.2+
* Windows users need to install CGO and Opus library (see below)

```bash
git clone https://github.com/AnimeAIChat/xiaozhi-server-go.git
cd xiaozhi-server-go
cp config.yaml .config.yaml
```
---

### MacOS Install Opus Compilation Environment

```bash
brew install pkg-config
```
---

### Windows Install Opus Compilation Environment

Install [MSYS2](https://www.msys2.org/), open MSYS2 MINGW64 console, then enter the following commands:

```bash
pacman -Syu
pacman -S mingw-w64-x86_64-gcc mingw-w64-x86_64-go mingw-w64-x86_64-opus
pacman -S mingw-w64-x86_64-pkg-config
```

Set environment variables (for PowerShell or system variables):

```bash
set PKG_CONFIG_PATH=C:\msys64\mingw64\lib\pkgconfig
set CGO_ENABLED=1
```

Try to run "go run ./src/main.go" once in the MINGW64 environment to ensure the service runs normally

If GO mod updates slowly, consider setting go proxy to switch to domestic mirror source.

---

### Run Project

```bash
go mod tidy
go run ./src/main.go
```

### Compile Release Version

```bash
go build -o xiaozhi-server.exe src/main.go
```

### Testing
* It is recommended to use ESP32 hardware devices for testing to maximize avoidance of compatibility issues
* It is recommended to use Xuanfeng Xiaozhi Android client, add the OTA address of the local service in the settings interface. The Android version is released on the Release page, you can choose the latest version
  <img width="221" height="470" alt="image" src="https://github.com/user-attachments/assets/145a6612-8397-439b-9429-325855a99101" />

  [xiaozhi-0.0.6.apk](https://github.com/AnimeAIChat/xiaozhi-server-go/releases/download/v0.1.0/xiaozhi-0.0.6.apk)
* You can use other clients compatible with Xiaozhi protocol for testing
---

## 📚 Swagger Documentation

* Open browser and visit: `http://localhost:8080/swagger/index.html`

### Update Swagger Documentation (must run after each API modification)

```bash
cd src
swag init -g main.go
```

---

## ☁️ CentOS Source Code Deployment Guide

> Documentation see: [CentOS 8 Installation Guide](Centos_Guide.md)

---

## Docker Environment Deployment

1. Prepare `docker-compose.yml`, `.config.yaml`, binary program file

👉 [Click to go to Releases page](https://github.com/AnimeAIChat/xiaozhi-server-go/releases) to download binary program file

* Select the version corresponding to your platform (default use Linux: `linux-amd64-server-upx`, if using other versions, need to modify docker-compose.yml)

2. Put the three files in the same directory, configure `docker-compose.yml`, `.config.yaml`

3. Run `docker compose up -d`

---

## ☸️ K3s/Kubernetes Deployment

### Automated Deployment with GitHub Actions

This project includes automated deployment to K3s clusters using GitHub Actions. When you push a tag with pattern `vX.Y.Z`, it will automatically:

1. ✅ Build the Go application
2. ✅ Create and push Docker image to GitHub Container Registry
3. ✅ Deploy to your K3s cluster
4. ✅ Verify deployment success

### For Homelab with Cloudflare Tunnel

If your K3s cluster is in a homelab behind Cloudflare Tunnel, use a **self-hosted GitHub Actions runner** (recommended for security and performance):

#### Quick Setup

1. **Install K3s on your Ubuntu server:**
   ```bash
   curl -sfL https://get.k3s.io | sh -
   ```

2. **Setup self-hosted GitHub Actions runner:**
   ```bash
   cd k8s
   sudo bash setup-github-runner.sh
   ```

3. **Configure the runner with GitHub:**
   - Get registration token from: `https://github.com/YOUR_USERNAME/xiaozhi-server-go/settings/actions/runners/new`
   - Configure runner:
     ```bash
     sudo su - runner
     cd ~/actions-runner
     ./config.sh --url https://github.com/YOUR_USERNAME/xiaozhi-server-go --token YOUR_TOKEN
     exit
     ```

4. **Start the runner service:**
   ```bash
   cd /home/runner/actions-runner
   sudo ./svc.sh install runner
   sudo ./svc.sh start
   ```

5. **Initial K3s deployment:**
   ```bash
   cd k8s
   sudo bash setup.sh
   ```

6. **Deploy with GitHub Actions:**
   ```bash
   git tag v1.0.0
   git push origin v1.0.0
   ```

✅ The self-hosted runner will automatically build and deploy to your homelab!

📚 **Detailed guides:** 
- [Self-Hosted Runner Setup](docs/SELF_HOSTED_RUNNER.md)
- [K3s Deployment Documentation](docs/K3S_DEPLOYMENT.md)

---

## 💬 Community Support


Welcome to submit Issues, PRs or new feature suggestions!

<img src="https://github.com/Eric0308/assert/blob/main/xiaozhi/qr.jpg" width="450" alt="WeChat group QR code"> 
<img src="https://github.com/user-attachments/assets/074c6aec-cfb5-4a68-8fc2-2d08679e366b" width="450" alt="QQ group QR code">
---

## 🛠️ Custom Development

We accept various customized development projects. If you have specific needs, please contact us via WeChat.

<img src="https://github.com/user-attachments/assets/e2639bc3-a58a-472f-9e72-b9363f9e79a3" width="450" alt="Group owner QR code">

## 📄 License

This repository follows `Xiaozhi-server-go Open Source License` (based on Apache 2.0 enhanced version)
