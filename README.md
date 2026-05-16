# Google Maps ↔️ Waze Telegram Bot

Telegram bot for working with coordinates and navigation links:
- 🔄 Convert Google Maps links → Waze
- 📍 Generate Google Maps and Waze links from coordinates

## Description

The bot accepts Google Maps links and automatically converts them to Waze links for navigation. All major Google Maps URL formats are supported.

## Supported Google Maps Formats

- ✅ Query parameter `q`: `https://www.google.com/maps?q=55.755826,37.617300`
- ✅ Query parameter `query`: `https://www.google.com/maps/search/?api=1&query=51.5074,-0.1278`
- ✅ Short links: `https://maps.app.goo.gl/xxxxx`
- ✅ Coordinates with @: `https://www.google.com/maps/@55.755826,37.617300,15z`
- ✅ Place with exact coordinates: `https://www.google.com/maps/place/Name/@lat,lon,...!8m2!3d!4d`
- ✅ Negative coordinates: `https://www.google.com/maps?q=-33.8688,151.2093`
- ✅ Various domains: `maps.google.com`, `www.google.com/maps`
- ✅ **Place links without coordinates** (e.g. `/maps/place/Bubble+Park`) — resolved via Google Geocoding API
- ✅ **Plain-text addresses** (e.g. `Sea Breeze 2, Alkinoou 14`) — resolved via Google Geocoding API

## Installation and Running

### Requirements

- Go 1.21+ (for building from source)
- Docker (for running in container)
- Telegram Bot Token (get from [@BotFather](https://t.me/botfather))

### 🐳 Running with Docker (recommended)

```bash
# Using pre-built image
docker run -d \
  --name gmaps2waze \
  -e TELEGRAM_BOT_TOKEN=your_token \
  --restart unless-stopped \
  ghcr.io/v9lijj/gmaps2waze:latest

# Or with Docker Compose
curl -O https://raw.githubusercontent.com/v9lijj/gmaps2waze/main/docker-compose.yml
echo "TELEGRAM_BOT_TOKEN=your_token" > .env
docker-compose up -d
```

📖 More details: [DOCKER.md](DOCKER.md)

### 🔨 Building from Source

1. Clone the repository:
```bash
git clone https://github.com/v9lijj/gmaps2waze.git
cd gmaps2waze
```

2. Create `.env` file with bot token:
```bash
echo "TELEGRAM_BOT_TOKEN=your_token_here" > .env
```

3. Install dependencies:
```bash
go mod download
```

4. Run the bot:
```bash
go run cmd/gmaps2waze/main.go
```

## Usage

### 🔄 Mode 1: Google Maps → Waze Conversion

Send a Google Maps link — get a Waze link.

**Example:**
```
You send: https://www.google.com/maps?q=55.755826,37.617300
You get: https://waze.com/ul?ll=55.755826,37.617300&navigate=yes
```

### 📍 Mode 2: Coordinates → Both Links (NEW!)

Send coordinates — get links for both Google Maps AND Waze.

**Example:**
```
You send: 34.7476624, 33.1588385

You get:
📍 Coordinates: 34.7476624, 33.1588385

🗺 Google Maps:
https://www.google.com/maps?q=34.7476624,33.1588385

🚗 Waze:
https://waze.com/ul?ll=34.7476624,33.1588385&navigate=yes
```

**Coordinate Formats:**
- With space: `34.7476624, 33.1588385` ✅
- Without space: `34.7476624,33.1588385` ✅
- Negative: `-33.8688, 151.2093` ✅
- **European format (comma as decimal separator):** ✅
  - `34,7476624, 33,1588385` ✅
  - `34,7476624; 33,1588385` ✅

### 🔍 Mode 3: Place Names & Addresses (NEW!)

If you send a Google Maps link that points to a place by name (e.g. `/maps/place/Bubble+Park`), or simply paste an address in chat, the bot uses the **Google Geocoding API** to resolve it into coordinates.

**Example:**

```text
You send: https://www.google.com/maps/place/Bubble+Park
You get:
🔍 Resolved: Bubble Park

🚗 Waze:
https://waze.com/ul?ll=34.6716,33.0354&navigate=yes
```

Requires `GOOGLE_API_KEY` to be configured. Without the key the bot still works for coordinate-bearing links — it just can't resolve names.

#### Setting up Google Geocoding API

1. Open [Google Cloud Console → Maps Platform](https://console.cloud.google.com/google/maps-apis)
2. Enable **Geocoding API**
3. Create an API key
4. **Restrict the key** (recommended): API → only Geocoding API; Application → your server's IP
5. Set `GOOGLE_API_KEY` in `.env`
6. (Optional) Set `GEOCODER_LANGUAGE` and `GEOCODER_REGION` to bias results

**Pricing:** Geocoding API gives 10 000 free requests per month. For personal use this is effectively free. The bot caches results in memory to minimize duplicate calls.

### 🔒 Restricting Access (NEW!)

For personal bots you almost certainly want to lock down who can use it — both for privacy and to protect your Geocoding API quota.

Set `ALLOWED_USER_IDS` in `.env` (comma-separated Telegram user IDs):

```env
ALLOWED_USER_IDS=41928771,123456789
```

Empty value means "anyone can use the bot" — fine for public bots, bad for personal ones.

**Finding your Telegram user ID:** message [@userinfobot](https://t.me/userinfobot).

Denied attempts are logged so you can see who tried and decide whether to whitelist them:

```text
denied: user_id=999888777 username="somebody" chat=999888777
```

## Testing

Run all tests:
```bash
go test ./... -v
```

Run tests for specific module:
```bash
go test ./internal/mapsparser -v
go test ./internal/bot -v
go test ./internal/waze -v
```

## Changelog

### Version 1.3 (2026-05-16) - Place-Name Resolution

#### New Features

1. **Resolve any Google Maps link** ⭐
   - Place URLs without coordinates (e.g. `/maps/place/Bubble+Park`) are now supported
   - Plain-text addresses (e.g. `Sea Breeze 2, Alkinoou 14`) are accepted in chat
   - Resolution uses the Google Geocoding API
2. **New `geocoder` package** with in-memory LRU-style cache to minimize API calls
3. **Refactored `mapsparser`**
   - `Parse(ctx, input) Result` returns either coordinates or a search query
   - Now context-aware with proper HTTP timeouts and User-Agent
4. **Graceful degradation**: if `GOOGLE_API_KEY` is not set, the bot still handles coordinate-bearing links

#### Config

- New env vars: `GOOGLE_API_KEY`, `GEOCODER_LANGUAGE`, `GEOCODER_REGION`

### Version 1.2 (2026-01-19) - Bidirectional Link Generation

#### New Features:

1. **Generate both links from coordinates** ⭐
   - Send coordinates → get links for both Google Maps AND Waze
   - Example: `34.7476624, 33.1588385`
   - Bot automatically detects that it's coordinates (not URL)

2. **New `gmaps` module**
   - Generate Google Maps links from coordinates
   - Full test coverage

3. **Improved bot logic**
   - Detect input data type (URL vs coordinates)
   - Different responses for different request types

#### Tests:
- ✅ 10 new tests (34 tests total)
- ✅ Testing `isPlainCoordinates` function
- ✅ Testing Google Maps link generation

---

### Version 1.1 (2026-01-19) - Validation and Error Handling

#### Fixed Bugs:

1. **URL extraction from messages**
   - Problem: When URL was sent as plain text (without formatting), bot tried to parse entire message
   - Solution: Added regex for URL extraction from text messages

2. **Support for `query` parameter**
   - Problem: Parser didn't handle `query` parameter (only `q`)
   - Solution: Added support for both `q` and `query` parameters
   - Fixed formats:
     - `https://www.google.com/maps/search/?api=1&query=lat,lon`
     - `https://maps.google.com/?query=lat,lon`

3. **Extended testing**
   - Added tests for various Google Maps URL formats
   - Added tests for negative coordinates
   - Added tests for different Google Maps domains

## Project Structure

```
gmaps2waze/
├── cmd/
│   └── gmaps2waze/
│       └── main.go           # Entry point
├── internal/
│   ├── bot/
│   │   ├── bot.go            # Telegram bot logic
│   │   └── bot_test.go       # Bot tests
│   ├── config/
│   │   └── config.go         # Configuration
│   ├── gmaps/
│   │   ├── gmaps.go          # Google Maps URL generation
│   │   └── gmaps_test.go     # Google Maps tests
│   ├── mapsparser/
│   │   ├── parser.go         # Google Maps URL parsing
│   │   └── parser_test.go    # Parser tests
│   └── waze/
│       ├── waze.go           # Waze URL generation
│       └── waze_test.go      # Waze tests
├── go.mod
├── go.sum
└── README.md
```

## How It Works

### Mode 1: Google Maps → Waze
1. Bot receives message with Google Maps URL
2. Extracts URL from text or message entities
3. Parses coordinates from URL (supports short links via HTTP redirect)
4. Generates Waze URL with same coordinates
5. Sends Waze link to user

### Mode 2: Coordinates → Both Links
1. Bot receives message with coordinates
2. Detects that it's coordinates (not URL)
3. Validates coordinate format
4. Generates links for both Google Maps and Waze
5. Sends both links to user

## 🐳 Docker & CI/CD

### Docker Images

Automatically built and published to GitHub Container Registry:

```bash
# Latest version
docker pull ghcr.io/v9lijj/gmaps2waze:latest

# Specific version
docker pull ghcr.io/v9lijj/gmaps2waze:1.2.1
```

### Supported Platforms

- `linux/amd64` (x86_64)
- `linux/arm64` (ARM64, Raspberry Pi 4+)

### CI/CD Pipeline

- ✅ Automatic tests on every PR
- ✅ Docker image builds on push to main
- ✅ Automatic release publication on git tags
- ✅ Multi-platform builds
- ✅ Coverage reports

📖 More details:
- [DOCKER.md](DOCKER.md) - Docker guide
- [.github/CI.md](.github/CI.md) - CI/CD documentation

## 📊 Badges

![Tests](https://github.com/v9lijj/gmaps2waze/workflows/Tests/badge.svg)
![Docker](https://github.com/v9lijj/gmaps2waze/workflows/Docker%20Build%20and%20Push/badge.svg)

## License

MIT

## Author

[@v9lijj](https://github.com/v9lijj)
