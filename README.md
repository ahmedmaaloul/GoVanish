
```text
  _______  __   __  _______  __    _  ___   _______  __   __
 |       ||  | |  ||   _   ||  |  | ||   | |       ||  | |  |
 |    ___||  |_|  ||  |_|  ||   |_| ||   | |  _____||  |_|  |
 |   | __ |       ||       ||       ||   | | |_____ |       |
 |   ||  ||       ||       ||  _    ||   | |_____  ||       |
 |   |_| | |     | |   _   || | |   ||   |  _____| ||   _   |
 |_______|  |___|  |__| |__||_|  |__||___| |_______||__| |__|
                                               v1.0.0
```

# GoVanish

**Secure, Ephemeral, Gone.**

GoVanish is a secure, ephemeral file sharing API. Upload a file, get a link, and it vanishes after one download or 10 minutes.

## Features

- **Burn After Reading**: Files are deleted immediately after being downloaded once.
- **Auto-Expiration**: Files expire and are deleted after 10 minutes if not downloaded.
- **Secure IDs**: Uses UUIDs for file links.
- **Streaming Uploads/Downloads**: Handles large files efficiently without loading them into memory.
- **Clean Architecture**: Modular and testable codebase.

## Tech Stack

- **Language**: Go 1.22+
- **Framework**: Gin
- **Storage**: Local Redis (Metadata), Local Filesystem (Content)
- **Config**: Viper
- **Containerization**: Docker (for Redis)

## Getting Started

### Prerequisites

- Go 1.22 or higher
- Docker and Docker Compose (for Redis)
- Make (optional, for automation)

### Running the Application

1. **Start Redis**:
   ```bash
   make docker-run
   ```

2. **Run the API**:
   ```bash
   make run
   ```
   The server will start on port `8080`.

### API Usage

#### 1. Upload a File

**Endpoint**: `POST /upload`
**Content-Type**: `multipart/form-data`

```bash
curl -F "file=@/path/to/your/file.txt" http://localhost:8080/upload
```

**Response**:
```json
{
  "url": "http://localhost:8080/files/550e8400-e29b-41d4-a716-446655440000",
  "expires_in": "10m"
}
```

#### 2. Download a File

**Endpoint**: `GET /files/:uuid`

```bash
curl -O -J http://localhost:8080/files/550e8400-e29b-41d4-a716-446655440000
```

- If the file exists, it will be downloaded and immediately deleted from the server.
- If you try to download it again, you will get a `404 Not Found`.

## Configuration

Configuration is loaded from environment variables or defaults:

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | Port to run the server on |
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `REDIS_PASS` | (empty) | Redis password |
| `REDIS_DB` | `0` | Redis DB index |
| `UPLOAD_PATH` | `./uploads` | Directory to store uploaded files |

## Development

- **Clean Dependencies**: `make mod`
- **Stop Redis**: `make docker-down`
