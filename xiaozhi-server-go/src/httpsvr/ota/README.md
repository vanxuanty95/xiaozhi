# OTA Module

## Directory Structure
- `ota.go`: OTA service default implementation
- `interfaces.go`: OTA service interface definition
- `server.go`: OTA HTTP service implementation
- `README.md`: Module documentation

## Usage Instructions
1. Import OTA service module in the main program.
2. Initialize OTA service.
3. Configure `UpdateURL` parameter to specify WebSocket address.

## OTA Interface Description
- `GET /api/ota/`: Returns OTA interface running status and WebSocket address.
- `POST /api/ota/`: Receives device requests, returns server time, firmware information and WebSocket address.

## OTA Interface Testing (Apifox)

You can use [Apifox](https://apifox.com/) to test the OTA interface.

### 1. Test GET Interface
- Method: GET
- URL: `http://localhost:8080/api/ota/`
- Expected return:
```json
{
  "status": "ok",
  "ws": "ws://localhost:8080/ws"
}
```

### 2. Test POST Interface
- Method: POST
- URL: `http://localhost:8080/api/ota/`
- Body type: JSON
- Sample request body:
```json
{
  "device_id": "your_device_id"
}
```
- Expected return:
```json
{
  "server_time": "2024-01-01T12:00:00Z",
  "firmware": "v1.0.0",
  "ws": "ws://localhost:8080/ws"
}
```

### 3. Download 
- URL: `http://localhost:8080/ota_bin/{*.bin}`

### 4. CORS Description
OTA service already supports CORS for easy frontend or third-party tool direct calling.

If you need to further customize the interface or return content, please modify `server.go` according to actual needs.
