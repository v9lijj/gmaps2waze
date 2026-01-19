# 🚀 Deployment Guide

## First Deployment

### Step 1: Repository Preparation

```bash
# Ensure all files are committed
git add .
git commit -m "chore: add Docker and CI/CD configuration"
git push origin main
```

### Step 2: GitHub Configuration

1. **Enable GitHub Actions**
   - Settings → Actions → General
   - Workflow permissions → **Read and write permissions** ✓
   - Allow GitHub Actions to create and approve pull requests ✓

2. **Configure Container Registry (automatic)**
   - Package will be created automatically on first build
   - Images are private by default

3. **Make image public (optional)**
   - After first build go to Packages
   - Select `gmaps2waze` package
   - Package settings → Change visibility → Public

### Step 3: Create First Release

```bash
# Create release tag
git tag -a v1.2.1 -m "Release v1.2.1 - European format support"
git push origin v1.2.1
```

### Step 4: Monitor Build

1. Go to GitHub → Actions
2. Wait for workflows to complete:
   - ✅ Tests
   - ✅ Docker Build and Push

3. Check created image:
   - GitHub → Packages → `gmaps2waze`

### Step 5: Run on Server

#### Option A: Docker

```bash
# On your server
docker pull ghcr.io/v9lijj/gmaps2waze:1.2.1

docker run -d \
  --name gmaps2waze \
  -e TELEGRAM_BOT_TOKEN=your_token \
  --restart unless-stopped \
  ghcr.io/v9lijj/gmaps2waze:1.2.1
```

#### Option B: Docker Compose

```bash
# Create docker-compose.yml
curl -O https://raw.githubusercontent.com/v9lijj/gmaps2waze/main/docker-compose.yml

# Create .env
echo "TELEGRAM_BOT_TOKEN=your_token" > .env

# Start
docker-compose up -d

# Check logs
docker-compose logs -f
```

#### Option C: Systemd Service

```bash
# Download binary (if built for release)
# Or use Docker as above

# Create systemd service
sudo tee /etc/systemd/system/gmaps2waze.service << 'EOF'
[Unit]
Description=Google Maps to Waze Telegram Bot
After=network.target

[Service]
Type=simple
User=gmaps2waze
WorkingDirectory=/opt/gmaps2waze
Environment="TELEGRAM_BOT_TOKEN=your_token"
ExecStart=/opt/gmaps2waze/gmaps2waze
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
EOF

# Enable and start
sudo systemctl daemon-reload
sudo systemctl enable gmaps2waze
sudo systemctl start gmaps2waze
sudo systemctl status gmaps2waze
```

## Updating to New Version

### Automatic with Watchtower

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
    command: --cleanup --interval 3600
    restart: unless-stopped
```

Watchtower will check for updates every hour and automatically update the container.

### Manual Update

```bash
# Stop old container
docker stop gmaps2waze
docker rm gmaps2waze

# Pull new version
docker pull ghcr.io/v9lijj/gmaps2waze:latest

# Run new version
docker run -d \
  --name gmaps2waze \
  -e TELEGRAM_BOT_TOKEN=your_token \
  --restart unless-stopped \
  ghcr.io/v9lijj/gmaps2waze:latest
```

### With Docker Compose

```bash
docker-compose pull
docker-compose up -d
```

## Production Recommendations

### 1. Monitoring

```bash
# Health check
docker ps
docker logs gmaps2waze

# Resource usage
docker stats gmaps2waze
```

### 2. Logging

```yaml
# In docker-compose.yml
services:
  gmaps2waze:
    logging:
      driver: "json-file"
      options:
        max-size: "10m"
        max-file: "3"
```

### 3. Resource Limits

```yaml
# In docker-compose.yml
services:
  gmaps2waze:
    deploy:
      resources:
        limits:
          cpus: '0.5'
          memory: 128M
        reservations:
          cpus: '0.1'
          memory: 64M
```

### 4. Backup

```bash
# Backup environment variables
cp .env .env.backup

# Backup logs (if using volume)
tar -czf logs-backup-$(date +%Y%m%d).tar.gz logs/
```

### 5. Security

✅ Use **specific version** tag (not `latest`) in production
✅ Regularly update images
✅ Store tokens in **secrets** (not in git)
✅ Use **read-only** filesystem if possible
✅ Limit container resources

### 6. High Availability

For high availability:

```yaml
version: '3.8'

services:
  gmaps2waze:
    image: ghcr.io/v9lijj/gmaps2waze:1.2.1
    env_file: .env
    restart: always
    deploy:
      replicas: 1  # Telegram bot must be single instance
      restart_policy:
        condition: any
        delay: 5s
        max_attempts: 3
        window: 120s
```

## Different Environments

### Development

```bash
docker-compose -f docker-compose.dev.yml up
```

### Staging

```bash
docker-compose -f docker-compose.staging.yml up -d
```

### Production

```bash
docker-compose -f docker-compose.prod.yml up -d
```

## Rollback

### To Previous Version

```bash
# Stop current
docker stop gmaps2waze

# Run previous version
docker run -d \
  --name gmaps2waze \
  -e TELEGRAM_BOT_TOKEN=your_token \
  --restart unless-stopped \
  ghcr.io/v9lijj/gmaps2waze:1.2.0  # previous version
```

### With Docker Compose

```bash
# Change version in docker-compose.yml
image: ghcr.io/v9lijj/gmaps2waze:1.2.0

# Restart
docker-compose up -d
```

## Troubleshooting

### Bot Not Responding

```bash
# Check logs
docker logs gmaps2waze --tail 100 -f

# Check status
docker ps -a | grep gmaps2waze

# Restart
docker restart gmaps2waze
```

### High Memory Usage

```bash
# Check usage
docker stats gmaps2waze

# Set limits
docker update --memory="128m" --memory-swap="256m" gmaps2waze
```

### Network Issues

```bash
# Check Telegram API availability
docker exec gmaps2waze ping -c 3 api.telegram.org

# Check DNS
docker exec gmaps2waze nslookup api.telegram.org
```

## Production Monitoring

### Prometheus + Grafana

```yaml
# Add metrics (if implemented)
version: '3.8'

services:
  gmaps2waze:
    image: ghcr.io/v9lijj/gmaps2waze:latest
    env_file: .env
    ports:
      - "2112:2112"  # metrics endpoint

  prometheus:
    image: prom/prometheus
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml
    ports:
      - "9090:9090"

  grafana:
    image: grafana/grafana
    ports:
      - "3000:3000"
```

## Useful Commands

```bash
# View all image versions
docker images | grep gmaps2waze

# Clean old images
docker image prune -a

# Export logs
docker logs gmaps2waze > gmaps2waze.log

# Inspect container
docker inspect gmaps2waze

# Execute command in container
docker exec -it gmaps2waze sh
```

## Additional Resources

- [Docker Best Practices](https://docs.docker.com/develop/dev-best-practices/)
- [GitHub Container Registry](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry)
- [Docker Compose Documentation](https://docs.docker.com/compose/)
