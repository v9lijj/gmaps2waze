# Changelog - Google Maps ↔️ Waze Bot

## [1.4.0] - 2026-05-17

### 🔒 Security

#### User allow-list

The bot now supports restricting interaction to a configured set of Telegram user IDs. Recommended for any personal deployment.

- New env var **`ALLOWED_USER_IDS`** — comma-separated list of Telegram user IDs (e.g. `41928771,123456789`)
- Empty value preserves legacy behavior (everyone allowed), with a startup warning
- Denied attempts are logged as `denied: user_id=... username=... chat=...` so you can decide whether to whitelist a new user
- Anonymous senders (channels, edited messages without `From`) are rejected when the allow-list is non-empty

### 🐛 Fixes

- **UTF-16 offset bug in URL extraction**
  - `entity.Offset/Length` from Telegram are UTF-16 code units, but Go strings are byte-indexed; slicing `msg.Text` directly corrupted URLs preceded by non-ASCII text (e.g. Cyrillic)
  - URLs are now extracted via regex over the message text; `text_link` entities still use `entity.URL` directly
  - Trailing punctuation (`)`, `.`, `,`, `;`, `!`, `?`, `]`) is stripped from regex matches
  - Duplicate URLs from entities + regex are deduplicated

### 🧪 Tests

- New regression test for Cyrillic-before-URL UTF-16 case
- New unit tests for `parseUserIDs` (config) and `isAllowed` (bot)

---

## [1.3.0] - 2026-05-16

### ⭐ New Features

#### Place-Name Resolution via Google Geocoding API

The bot now handles **any** Google Maps link, not only those with coordinates baked in.

- **Place URLs without coordinates** (e.g. `https://www.google.com/maps/place/Bubble+Park`) are resolved through the Google Geocoding API
- **Plain-text addresses** in chat (e.g. `Sea Breeze 2, Alkinoou 14`) are accepted and resolved
- **In-memory cache**: identical queries hit the API only once

### 🆕 Added

- New `internal/geocoder` package — Google Geocoding API client with `WithLanguage` / `WithRegion` / `WithEndpoint` options
- New env vars:
  - `GOOGLE_API_KEY` — required for place-name resolution
  - `GEOCODER_LANGUAGE` — language hint (e.g. `en`, `ru`)
  - `GEOCODER_REGION` — ccTLD region bias (e.g. `cy`, `us`)

### 🔧 Refactored

- `mapsparser.Parse(ctx, input)` now returns `Result{Lat, Lon, Query}` — either coordinates or a search query
- `expandShortURL` is now context-aware with a 15s timeout and a browser User-Agent
- `bot.Run(token, geocoder)` accepts an optional geocoder; nil disables place-name resolution

### 🧪 Tests

- **+22 new tests** covering geocoder (mocked HTTP), query extraction, `processInput` orchestration
- All tests pass under `go test -race ./...`

### 🛡️ Graceful Degradation

If `GOOGLE_API_KEY` is not set, the bot logs a warning at startup and continues working for coordinate-bearing links only — the help message tells users why place names didn't resolve.

---

## [1.2.1] - 2026-01-19

### 🆕 Added

- **European coordinate format support**
  - Comma as decimal separator: `34,7476624, 33,1588385`
  - Semicolon as coordinate separator: `34,7476624; 33,1588385`
  - Automatic format normalization

### 🐛 Fixed

- **Standardized output results**
  - Problem: European and American coordinate formats produced different results
  - Solution: Improved `isPlainCoordinates()` function to recognize all formats
  - Now both formats (`34,7476624, 33,1588385` and `34.7476624, 33.1588385`) return both links

### 🧪 Tests

- **+5 new tests**
  - European format with comma (parser)
  - European format with semicolon (parser)
  - European format with comma (bot)
  - European format with semicolon (bot)
  - European format with negative coordinates (bot)
- **Total: 34 tests** (was 29)
- **All tests passing** ✅

### 🔧 Technical Details

**Modified files:**
- `internal/mapsparser/parser.go` - added `normalizeCoordinate()` function
- `internal/mapsparser/parser_test.go` - added tests for European format
- `README.md` - updated documentation

**Supported formats:**
```
34.7476624, 33.1588385  ✅ (dot, space)
34.7476624,33.1588385   ✅ (dot, no space)
34,7476624, 33,1588385  ✅ (comma, space) - NEW
34,7476624; 33,1588385  ✅ (comma, semicolon) - NEW
-33.8688, 151.2093      ✅ (negative)
```

---

## [1.2.0] - 2026-01-19

### ⭐ New Features

#### Bidirectional Link Generation

The bot now works in **two modes**:

**Mode 1: Google Maps → Waze** (as before)
```
Input: https://www.google.com/maps?q=34.6716,33.0354
Output: https://waze.com/ul?ll=34.6716,33.0354&navigate=yes
```

**Mode 2: Coordinates → Both Links** (NEW!)
```
Input: 34.7476624, 33.1588385

Output:
📍 Coordinates: 34.7476624, 33.1588385

🗺 Google Maps:
https://www.google.com/maps?q=34.7476624,33.1588385

🚗 Waze:
https://waze.com/ul?ll=34.7476624,33.1588385&navigate=yes
```

### 🆕 Added

- **New `internal/gmaps` module**
  - `BuildURL(lat, lon)` function for generating Google Maps links
  - Full test coverage (3 tests)

- **`isPlainCoordinates()` function** in bot
  - Automatic input data type detection
  - Distinguishes URLs from coordinates
  - Supports various coordinate formats:
    - With space: `34.7476624, 33.1588385`
    - Without space: `34.7476624,33.1588385`
    - Negative: `-33.8688, 151.2093`
    - With extra spaces: `  34.7476624  ,  33.1588385  `

- **Improved bot response logic**
  - For coordinates: sends both links (Google Maps + Waze)
  - For Google Maps URL: sends only Waze link
  - Beautiful formatting with emojis

### 🧪 Tests

- **+10 new tests**
  - 3 tests for `gmaps.BuildURL()`
  - 7 tests for `isPlainCoordinates()`
- **Total: 29 tests** (was 17)
- **All tests passing** ✅

### 📝 Documentation

- Updated `README.md` with new mode description
- Added usage examples for both modes
- Updated project structure
- Updated workflow algorithm

### 🔧 Technical Details

**Modified files:**
- `internal/bot/bot.go` - added input data type detection logic
- `internal/bot/bot_test.go` - added tests for `isPlainCoordinates`
- `README.md` - updated documentation

**New files:**
- `internal/gmaps/gmaps.go` - Google Maps link generation module
- `internal/gmaps/gmaps_test.go` - tests for Google Maps module
- `CHANGELOG.md` - this file

### 📊 Statistics

```
Lines of code: +150
Tests: +10
Modules: +1
Operating modes: 2
```

---

## [1.1.0] - 2026-01-19

### 🐛 Fixes

1. **Coordinate vs address validation**
   - Problem: Parser extracted addresses thinking they were coordinates
   - Solution: Added `isValidCoordinate()` function for validation

2. **Support for `query` parameter**
   - Problem: Links with `?query=lat,lon` didn't work
   - Solution: Added check for both `q` and `query` parameters

3. **Error handling**
   - Added clear instructions for users
   - Improved error messages

### 🆕 Added

- Support for coordinates as text (without URL)
- Coordinate format validation
- Extended tests (16 tests)

---

## [1.0.0] - 2025-06-20

### 🎉 First Release

- Basic Google Maps → Waze conversion
- Support for main Google Maps URL formats
- Telegram bot interface
- Tests for core functionality
