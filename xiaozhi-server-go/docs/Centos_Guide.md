# Xiaozhi Server Go Version Installation Process on CentOS 8


# 1. Download and install Go 1.24
```Bash
cd /tmp
wget https://go.dev/dl/go1.24.0.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.24.0.linux-amd64.tar.gz
```

Then set environment variables:
```Bash
echo 'export PATH=/usr/local/go/bin:$PATH' >> ~/.bashrc
source ~/.bashrc
```
The above is only temporarily effective. For permanent effect, you need to modify the /etc/profile file

```Shell
vim /etc/profile
```

Add at the end

```Bash
export GO111MODULE=on
export GOROOT=/usr/local/go
export GOPATH=/home/gopath
export PATH=$PATH:$GOROOT/bin:$GOPATH/bin
```

Make the environment variables effective

```Shell
source /etc/profile
```

Verify version:
```Shell
go version
```
Switch Go source to domestic proxy
```Shell
go env -w GOPROXY=https://goproxy.cn,direct
```


# 2. Download and install latest opus

### ✅ 1. Install opus and opus-devel packages
```
sudo dnf install opus opus-devel  # CentOS 8+
```
If you're on CentOS 7, use yum:
```
sudo yum install opus opus-devel
```
opus-devel includes .pc files (for pkg-config), header files, link libraries, etc.

### ✅ 2. Ensure pkg-config can find opus.pc

Usually after installation, it will automatically be placed in /usr/lib64/pkgconfig/opus.pc.

You can check:
```
pkg-config --cflags opus
```
If there's no error, it means it's found. If it's still not found, try setting the environment variable:
```
export PKG_CONFIG_PATH=/usr/lib64/pkgconfig
```
But the opus installed this way is not the latest and cannot be used,

## ✅ Cause Analysis

- OPUS_GET_IN_DTX_REQUEST is a relatively new macro in libopus, and older versions of libopus do not include it.

- The binding code in qrtc/opus-go references this macro, so if the system has an older version of libopus installed, an error will occur.

---

## ✅ Solution

### Method 1: Upgrade libopus (Recommended)
```
pkg-config --modversion opus
```
If it's lower than 1.3.1 (such as 1.1 or 1.2), the version is too old.

# Install dependencies
```
sudo dnf install gcc make autoconf automake libtool
```
# Download and build
```
cd /tmp
git clone https://github.com/xiph/opus.git
cd opus
./autogen.sh
./configure
make -j$(nproc)
sudo make install
export PKG_CONFIG_PATH=/usr/local/lib/pkgconfig
```
You can add it to .bashrc:
```
echo 'export PKG_CONFIG_PATH=/usr/local/lib/pkgconfig' >> ~/.bashrc
```
```
source ~/.bashrc
```
Then retry:
```
go clean -modcache
go run ./src/main.go
```
# 3. Get source code
```
git clone https://github.com/AnimeAIChat/xiaozhi-server-go
```
After downloading, copy a config.yaml to .config.yaml and fill in the corresponding keys and other information in the configuration to avoid key leakage

# 4. Run

Run

```
 go mod tidy
 go run ./src/main.go
```



