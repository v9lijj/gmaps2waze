# CI/CD Documentation

## GitHub Actions Workflows

### 1. Tests Workflow (`test.yml`)

**Triggers on:**
- Push to `main`/`master`
- Pull Request to `main`/`master`

**Steps:**
1. Checkout code
2. Set up Go 1.21
3. Download dependencies
4. Run tests with coverage
5. Upload coverage to Codecov
6. Run golangci-lint
7. Build binary

### 2. Docker Build and Push Workflow (`docker-publish.yml`)

**Triggers on:**
- Push to `main`/`master`
- Tag creation `v*.*.*`
- Pull Request (build only, no push)

**Steps:**
1. Checkout code
2. Set up Docker Buildx for multi-platform builds
3. Login to GitHub Container Registry
4. Extract metadata (tags, labels)
5. Build and push image
6. Generate attestation for security

## Docker Image Tags

### Automatic Tags

| Git Event | Docker Tags |
|-----------|-------------|
| Push to `main` | `main`, `main-{sha}` |
| Tag `v1.2.3` | `1.2.3`, `1.2`, `1`, `latest` |
| Tag `v2.0.0` | `2.0.0`, `2.0`, `2`, `latest` |
| PR | Build only, no push |

### Examples

```bash
# Latest version
docker pull ghcr.io/v9lijj/gmaps2waze:latest

# Specific version
docker pull ghcr.io/v9lijj/gmaps2waze:1.2.1

# Major.minor
docker pull ghcr.io/v9lijj/gmaps2waze:1.2

# Latest commit in main
docker pull ghcr.io/v9lijj/gmaps2waze:main
```

## Creating a New Release

### Step 1: Preparation

```bash
# Make sure all tests pass
go test ./...

# Update CHANGELOG.md
vim CHANGELOG.md

# Commit changes
git add .
git commit -m "chore: prepare release v1.2.2"
git push
```

### Step 2: Create Tag

```bash
# Create and push tag
git tag -a v1.2.2 -m "Release v1.2.2"
git push origin v1.2.2
```

### Step 3: GitHub Actions Automatically

1. Runs tests
2. Builds Docker image for `linux/amd64` and `linux/arm64`
3. Publishes image to GHCR with tags:
   - `ghcr.io/v9lijj/gmaps2waze:1.2.2`
   - `ghcr.io/v9lijj/gmaps2waze:1.2`
   - `ghcr.io/v9lijj/gmaps2waze:1`
   - `ghcr.io/v9lijj/gmaps2waze:latest`

### Step 4: GitHub Release (Optional)

Create a release in GitHub UI:
1. Go to https://github.com/v9lijj/gmaps2waze/releases/new
2. Select tag `v1.2.2`
3. Add description from CHANGELOG
4. Publish release

## Setting Up in a New Repository

### 1. Enable GitHub Container Registry

In repository settings:
1. Settings → Actions → General
2. Workflow permissions → Read and write permissions
3. Allow GitHub Actions to create and approve pull requests ✓

### 2. Make Image Public (Optional)

1. Go to https://github.com/users/v9lijj/packages/container/gmaps2waze
2. Package settings → Change visibility → Public

### 3. Add Codecov (Optional)

1. Sign up at https://codecov.io
2. Add repository
3. Copy token
4. Settings → Secrets → New repository secret
5. Name: `CODECOV_TOKEN`, Value: your token

## Local Docker Image Build

```bash
# Build for current platform
docker build -t gmaps2waze:local .

# Multi-platform build (requires buildx)
docker buildx build \
  --platform linux/amd64,linux/arm64 \
  -t gmaps2waze:multi \
  .

# Build with cache
docker build \
  --cache-from ghcr.io/v9lijj/gmaps2waze:latest \
  -t gmaps2waze:local \
  .
```

## CI/CD Debugging

### View Actions Logs

1. Go to GitHub → Actions
2. Select workflow run
3. Click on job to view logs

### Run Actions Locally

Use [act](https://github.com/nektos/act):

```bash
# Installation
brew install act  # macOS
# or
curl https://raw.githubusercontent.com/nektos/act/master/install.sh | sudo bash

# Run workflow
act push

# Run specific job
act -j test

# With secrets
act -s GITHUB_TOKEN=your_token
```

### Check Dockerfile

```bash
# Hadolint for best practices check
docker run --rm -i hadolint/hadolint < Dockerfile

# Dive for layer analysis
docker run --rm -it \
  -v /var/run/docker.sock:/var/run/docker.sock \
  wagoodman/dive:latest gmaps2waze:local
```

## Security

### Secrets

Never store tokens in code!

```bash
# Wrong ❌
TELEGRAM_BOT_TOKEN=123456:ABC...

# Correct ✅
# In GitHub: Settings → Secrets → Actions
# Use: ${{ secrets.TELEGRAM_BOT_TOKEN }}
```

### Vulnerability Scanning

Add to workflow:

```yaml
- name: Run Trivy vulnerability scanner
  uses: aquasecurity/trivy-action@master
  with:
    image-ref: ghcr.io/v9lijj/gmaps2waze:${{ github.sha }}
    format: 'sarif'
    output: 'trivy-results.sarif'

- name: Upload Trivy results to GitHub Security
  uses: github/codeql-action/upload-sarif@v3
  with:
    sarif_file: 'trivy-results.sarif'
```

## Monitoring

### Badge in README

Add to README.md:

```markdown
![Tests](https://github.com/v9lijj/gmaps2waze/workflows/Tests/badge.svg)
![Docker](https://github.com/v9lijj/gmaps2waze/workflows/Docker%20Build%20and%20Push/badge.svg)
[![codecov](https://codecov.io/gh/v9lijj/gmaps2waze/branch/main/graph/badge.svg)](https://codecov.io/gh/v9lijj/gmaps2waze)
```

### Notifications

Set up notifications in GitHub:
1. Watch → Custom → Workflows
2. Notifications → Email notifications ✓

## Best Practices

✅ **Always run tests before building**
✅ **Use multi-stage builds**
✅ **Cache dependencies**
✅ **Tag images with semver**
✅ **Scan for vulnerabilities**
✅ **Use attestation for security**
✅ **Build for multiple platforms**
✅ **Minimize image size**
✅ **Run as non-privileged user**
✅ **Document the process**

## Troubleshooting

### Error: denied: permission_denied

**Solution:** Check Workflow permissions in Settings → Actions → General

### Error: failed to push manifest

**Solution:** Make sure the package exists and is public

### Slow Build

**Solution:** Use cache in workflow:

```yaml
cache-from: type=gha
cache-to: type=gha,mode=max
```

## Links

- [GitHub Actions Documentation](https://docs.github.com/en/actions)
- [Docker Build Push Action](https://github.com/docker/build-push-action)
- [GitHub Container Registry](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry)
- [Semantic Versioning](https://semver.org/)
