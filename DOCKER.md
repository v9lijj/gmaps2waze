# 🐳 Docker Guide

## Quick Start

### Using Pre-built Image from GitHub Container Registry

```bash
# Create .env file with your token
echo "TELEGRAM_BOT_TOKEN=your_token" > .env

# Run container
docker run -d \
  --name gmaps2waze \
  --env-file .env \
  --restart unless-stopped \
  ghcr.io/v9lijj/gmaps2waze:latest
```

### Build Locally

```bash
# Clone repository
git clone https://github.com/v9lijj/gmaps2waze.git
cd gmaps2waze

# Create .env from example
cp .env.example .env
# Edit .env and add your token

# Build image
docker build -t gmaps2waze:local .

# Run
docker run -d \
  --name gmaps2waze \
  --env-file .env \
  --restart unless-stopped \
  gmaps2waze:local
```

## Docker Compose (Recommended)

```bash
# Create .env file
cp .env.example .env
# Edit .env

# Start
docker-compose up -d

# View logs
docker-compose logs -f

# Stop
docker-compose down
```

## Available Tags

| Tag | Description |
|-----|-------------|
| `latest` | Latest stable version |
| `v1.2.1` | Specific version |
| `1.2` | Major.minor version |
| `1` | Major version |
| `main` | Latest commit on main branch |
| `main-abc1234` | Specific commit |

## Usage Examples

### Basic Run

```bash
docker run -d \
  --name gmaps2waze \
  -e TELEGRAM_BOT_TOKEN=your_token \
  ghcr.io/v9lijj/gmaps2waze:latest
```

### With Resource Limits

```bash
docker run -d \
  --name gmaps2waze \
  -e TELEGRAM_BOT_TOKEN=your_token \
  --memory="128m" \
  --cpus="0.5" \
  ghcr.io/v9lijj/gmaps2waze:latest
```

### With Auto-restart

```bash
docker run -d \
  --name gmaps2waze \
  -e TELEGRAM_BOT_TOKEN=your_token \
  --restart unless-stopped \
  ghcr.io/v9lijj/gmaps2waze:latest
```

### With Volume for Logs (if added)

```bash
docker run -d \
  --name gmaps2waze \
  -e TELEGRAM_BOT_TOKEN=your_token \
  -v $(pwd)/logs:/app/logs \
  ghcr.io/v9lijj/gmaps2waze:latest
```

## Container Management

```bash
# View logs
docker logs gmaps2waze
docker logs -f gmaps2waze  # follow mode

# Restart
docker restart gmaps2waze

# Stop
docker stop gmaps2waze

# Remove
docker rm gmaps2waze

# Update to new version
docker pull ghcr.io/v9lijj/gmaps2waze:latest
docker stop gmaps2waze
docker rm gmaps2waze
docker run -d --name gmaps2waze ... (with your parameters)
```

## Multi-platform Support

Images are built for:
- `linux/amd64` (x86_64)
- `linux/arm64` (ARM64, Raspberry Pi 4+)

Docker automatically selects the correct platform.

## Image Size

Thanks to multi-stage build:
- ~25-30 MB (compressed)
- ~80-100 MB (uncompressed)

## Security

✅ Runs as non-privileged user
✅ No root privileges inside container
✅ Minimal attack surface (alpine base)
✅ CA certificates included for HTTPS
✅ Verified dependencies

## Monitoring

### Automatic Updates with Watchtower

```yaml
version: '3.8'

services:
  gmaps2waze:
    image: ghcr.io/v9lijj/gmaps2waze:latest
    env_file: .env
    restart: unless-stopped

  watchtower:
    image: containrrr/watchtower
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
    command: --interval 3600 gmaps2waze
    restart: unless-stopped
```

## Troubleshooting

### Problem: Bot not starting

```bash
# Check logs
docker logs gmaps2waze

# Check environment variables
docker exec gmaps2waze env | grep TELEGRAM
```

### Problem: Connection error

```bash
# Check network
docker exec gmaps2waze ping -c 3 api.telegram.org
```

### Problem: High memory usage

```bash
# Set limits
docker update --memory="128m" gmaps2waze
```

## Development

### Local Build for Development

```bash
# Build
docker build -t gmaps2waze:dev .

# Run in interactive mode
docker run -it --rm \
  -e TELEGRAM_BOT_TOKEN=your_token \
  gmaps2waze:dev
```

### Run Tests in Docker

```bash
# Create test Dockerfile
docker build --target builder -t gmaps2waze:test .

# Run tests
docker run --rm gmaps2waze:test go test ./...
```

## Additional Information

- GitHub: https://github.com/v9lijj/gmaps2waze
- Container Registry: https://ghcr.io/v9lijj/gmaps2waze
- Issues: https://github.com/v9lijj/gmaps2waze/issues
