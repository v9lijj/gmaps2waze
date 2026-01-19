# Bug Fixes Summary - Google Maps to Waze Bot

Date: January 19, 2026

## Discovered and Fixed Issues

---

## UPDATE 2 (January 19, 2026)

### 3. ❌ Address Extraction Instead of Coordinates

**Problem:**
Parser extracted addresses from the `q` parameter, treating them as coordinates. This led to invalid Waze links.

**Example of problematic behavior:**
```
Input link: https://maps.app.goo.gl/4jMTgXKsEdk5WJ9fA?g_st=ipc
Expanded URL: ?q=Sea+Breeze+2,+Alkinoou+14,+Germasogeia+4046,+Cyprus
Extracted "coordinates": lat=Sea Breeze 2, lon=Alkinoou 14
Waze link: https://waze.com/ul?ll=Sea Breeze 2,Alkinoou 14&navigate=yes ❌ INVALID
```

**Solution:**
Added coordinate validation - checking that extracted values are numbers:

```go
func isValidCoordinate(s string) bool {
    s = strings.TrimSpace(s)
    _, err := strconv.ParseFloat(s, 64)
    return err == nil
}

// In parsing code:
if isValidCoordinate(lat) && isValidCoordinate(lon) {
    return lat, lon, nil
}
```

**Status:** ✅ Fixed

---

### 4. ✨ Added Plain Text Coordinate Support

**New Functionality:**
Users can now send coordinates as plain text, without a link.

**Examples:**
```
Input: 34.6716201, 33.0354835
Output: https://waze.com/ul?ll=34.6716201,33.0354835&navigate=yes

Input: 55.755826,37.617300
Output: https://waze.com/ul?ll=55.755826,37.617300&navigate=yes
```

**Implementation:**
```go
// Check if it's plain coordinates in "lat, lon" format
if !strings.HasPrefix(rawURL, "http") {
    parts := strings.Split(rawURL, ",")
    if len(parts) == 2 {
        lat, lon = strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
        if isValidCoordinate(lat) && isValidCoordinate(lon) {
            return lat, lon, nil
        }
    }
}
```

**Status:** ✅ Added

---

### 5. 📝 Improved Bot Error Handling

**Problem:**
When parser couldn't extract coordinates, bot silently ignored the message, leaving user confused.

**Solution:**
Added clear message with instructions:

```
❌ Couldn't extract coordinates from link.

📍 How to get link with coordinates:
1. Open location in Google Maps
2. Right-click on location
3. Select "What's here?"
4. Coordinates will appear at bottom - copy them
5. Or click "Share" and send link with coordinates

Example of correct link:
https://www.google.com/maps/@34.6716,33.0354,15z
```

**File:** `internal/bot/bot.go`
**Status:** ✅ Fixed

---

## UPDATE 1 (January 19, 2026)

### 1. ❌ URL Extraction from Messages Error

**Problem:**
`extractURLs` function in `internal/bot/bot.go` incorrectly handled URLs sent as plain text (without Telegram formatting). Instead of extracting URL from text, function returned entire message.

**Example of problematic behavior:**
```
Input message: "Check this link: https://example.com"
Expected result: ["https://example.com"]
Actual result: ["Check this link: https://example.com"]
```

**Solution:**
Added regex for URL extraction from text:
```go
if len(urls) == 0 {
    // Extract URL from text using regex
    urlPattern := regexp.MustCompile(`https?://[^\s]+`)
    matches := urlPattern.FindAllString(msg.Text, -1)
    if len(matches) > 0 {
        urls = append(urls, matches...)
    } else {
        // If no URL found, try parsing entire text
        urls = append(urls, msg.Text)
    }
}
```

**File:** `internal/bot/bot.go`
**Lines:** 15-35
**Status:** ✅ Fixed

---

### 2. ❌ Missing `query` Parameter Support in Google Maps URLs

**Problem:**
Parser `internal/mapsparser/parser.go` didn't handle Google Maps URLs with `query` parameter (Search API format). Only `q` parameter was supported.

**Examples of non-working URLs:**
```
https://www.google.com/maps/search/?api=1&query=51.5074,-0.1278
https://maps.google.com/?query=48.8566,2.3522
```

**Error:**
```
Couldn't extract coordinates from URL: https://www.google.com/maps/search/?api=1&query=51.5074,-0.1278
```

**Solution:**
Added check for both `q` and `query` parameters:
```go
// Check q and query parameters
queryParam := u.Query().Get("q")
if queryParam == "" {
    queryParam = u.Query().Get("query")
}
if queryParam != "" {
    parts := strings.Split(queryParam, ",")
    if len(parts) >= 2 {
        lat, lon = strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
        fmt.Printf("Coordinates from query parameter: lat=%s, lon=%s\n", lat, lon)
        return lat, lon, nil
    }
}
```

**File:** `internal/mapsparser/parser.go`
**Lines:** 46-58
**Status:** ✅ Fixed

---

## Testing Improvements

### Extended Parser Test Suite

Added new test cases in `internal/mapsparser/parser_test.go`:

1. **@ coordinates without exact match**
   ```
   https://www.google.com/maps/@55.755826,37.617300,15z
   ```

2. **Search API format**
   ```
   https://www.google.com/maps/search/?api=1&query=51.5074,-0.1278
   ```

3. **maps.google.com with q parameter**
   ```
   https://maps.google.com/maps?q=48.8566,2.3522
   ```

4. **Negative coordinates**
   ```
   https://www.google.com/maps?q=-33.8688,151.2093
   ```

**File:** `internal/mapsparser/parser_test.go`
**Status:** ✅ Added

---

## Test Results

### Before fixes:
```
FAIL	github.com/v9lijj/gmaps2waze/internal/bot
FAIL	github.com/v9lijj/gmaps2waze/internal/mapsparser
```

### After fixes (v1.1):
```
PASS	ok  	github.com/v9lijj/gmaps2waze/internal/bot
PASS	ok  	github.com/v9lijj/gmaps2waze/internal/mapsparser
PASS	ok  	github.com/v9lijj/gmaps2waze/internal/waze
```
All tests (13 of 13) passing ✅

### After second fix (coordinate validation):
```
PASS	ok  	github.com/v9lijj/gmaps2waze/internal/bot
PASS	ok  	github.com/v9lijj/gmaps2waze/internal/mapsparser (11 tests)
PASS	ok  	github.com/v9lijj/gmaps2waze/internal/waze
```
All tests (16 of 16) passing ✅

**New tests:**
- ✅ Coordinate vs address validation
- ✅ Plain text coordinate parsing
- ✅ No-space coordinate parsing

---

## Supported Google Maps Formats (Verified)

| Format | Example | Status |
|--------|---------|--------|
| Query parameter `q` | `https://www.google.com/maps?q=34.67,33.03` | ✅ |
| Query parameter `query` | `https://www.google.com/maps/search/?api=1&query=51.50,-0.12` | ✅ |
| Short links (with coordinates) | `https://maps.app.goo.gl/xxxxx` → coordinates | ✅ |
| Short links (with address) | `https://maps.app.goo.gl/xxxxx` → address | ⚠️ Requires coordinates |
| @ coordinates | `https://www.google.com/maps/@55.75,37.61,15z` | ✅ |
| Place with !8m2!3d!4d | `https://www.google.com/maps/place/Name/@...!8m2!3d34.67!4d33.03` | ✅ |
| Negative coordinates | `https://www.google.com/maps?q=-33.86,151.20` | ✅ |
| maps.google.com | `https://maps.google.com/maps?q=48.85,2.35` | ✅ |
| /place/lat,lon | `https://www.google.com/maps/place/34.67,33.03` | ✅ |
| /search/lat,lon | `https://www.google.com/maps/search/34.67,33.03` | ✅ |
| **Plain text coordinates** | `34.6716201, 33.0354835` | ✅ **NEW** |
| **No-space coordinates** | `55.755826,37.617300` | ✅ **NEW** |
| Addresses in q parameter | `?q=Sea+Breeze+2,+Alkinoou+14` | ⚠️ Rejected with instructions |

---

## Conversion Examples

### Successful conversions:

**Input:**
```
https://www.google.com/maps?q=55.755826,37.617300
```

**Output:**
```
https://waze.com/ul?ll=55.755826,37.617300&navigate=yes
```

---

**Input:**
```
https://www.google.com/maps/search/?api=1&query=51.5074,-0.1278
```

**Output:**
```
https://waze.com/ul?ll=51.5074,-0.1278&navigate=yes
```

---

**Input:**
```
https://maps.app.goo.gl/F6X1mF216G1kbuWy7
```

**Output:**
```
https://waze.com/ul?ll=34.7040502,33.0807065&navigate=yes
```

---

## Modified Files

1. `internal/bot/bot.go` - fixed `extractURLs` function
2. `internal/mapsparser/parser.go` - added `query` parameter support
3. `internal/mapsparser/parser_test.go` - extended tests
4. `README.md` - updated documentation

---

## Conclusion

All discovered bugs in coordinate conversion from Google Maps to Waze have been successfully fixed. Bot now correctly:

✅ Extracts URLs from text messages
✅ Supports all major Google Maps URL formats
✅ Properly handles negative coordinates
✅ Correctly generates Waze links for navigation
✅ **Validates coordinates vs addresses**
✅ **Accepts coordinates as plain text**
✅ **Sends clear instructions on errors**

Tested on **16 different usage scenarios**.

---

## Working Examples After Fixes

### ✅ Successful Cases:

**1. Link with coordinates:**
```
Input: https://www.google.com/maps?q=34.6716201,33.0354835
Output: https://waze.com/ul?ll=34.6716201,33.0354835&navigate=yes
```

**2. Plain text coordinates:**
```
Input: 34.6716201, 33.0354835
Output: https://waze.com/ul?ll=34.6716201,33.0354835&navigate=yes
```

**3. Short link with coordinates:**
```
Input: https://maps.app.goo.gl/F6X1mF216G1kbuWy7
Output: https://waze.com/ul?ll=34.7040502,33.0807065&navigate=yes
```

### ⚠️ Error Handling:

**Link with address (no coordinates):**
```
Input: https://maps.app.goo.gl/4jMTgXKsEdk5WJ9fA?g_st=ipc
Parser: "Parameter q/query contains address, not coordinates: Sea Breeze 2, Alkinoou 14"
Bot sends user instructions:
  ❌ Couldn't extract coordinates from link.
  📍 How to get link with coordinates...
```
