# 🚀 Quick Start Guide

## For Developers

### Local Docker Build and Test

```bash
# 1. Build image
docker build -t gmaps2waze:test .

# 2. Create .env
echo "TELEGRAM_BOT_TOKEN=your_token" > .env

# 3. Run
docker run -d --name gmaps2waze-test --env-file .env gmaps2waze:test

# 4. Check logs
docker logs -f gmaps2waze-test

# 5. Stop
docker stop gmaps2waze-test && docker rm gmaps2waze-test
```

## For First Deployment

### 1. Configure GitHub

```bash
# Go to Settings → Actions → General
# Set: Workflow permissions → Read and write permissions ✓
```

### 2. Commit Changes

```bash
git add .
git commit -m "chore: add Docker and CI/CD configuration"
git push origin main
```

### 3. Create Release

```bash
# Create tag
git tag -a v1.2.1 -m "Release v1.2.1 - European format support + Docker"
git push origin v1.2.1
```

### 4. Monitor Build

- Go to GitHub → Actions
- Wait for completion: Tests ✅ and Docker Build ✅
- Check: GitHub → Packages → gmaps2waze

### 5. Run on Server

```bash
# Option A: Simple run
docker run -d \
  --name gmaps2waze \
  -e TELEGRAM_BOT_TOKEN=your_token \
  --restart unless-stopped \
  ghcr.io/v9lijj/gmaps2waze:latest

# Option B: Docker Compose
curl -O https://raw.githubusercontent.com/v9lijj/gmaps2waze/main/docker-compose.yml
echo "TELEGRAM_BOT_TOKEN=your_token" > .env
docker-compose up -d
```

## Useful Commands

```bash
# View logs
docker logs -f gmaps2waze

# Restart
docker restart gmaps2waze

# Update
docker pull ghcr.io/v9lijj/gmaps2waze:latest && docker-compose up -d

# Check status
docker ps | grep gmaps2waze
docker stats gmaps2waze
```

## Detailed Documentation

- 📖 [DOCKER.md](DOCKER.md) - Complete Docker guide
- 📖 [DEPLOYMENT.md](DEPLOYMENT.md) - Deployment and production
- 📖 [.github/CI.md](.github/CI.md) - CI/CD process
- 📖 [README.md](README.md) - General information
