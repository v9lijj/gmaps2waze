# Сводка исправлений - Google Maps to Waze Bot

Дата: 19 января 2026 г.

## Обнаруженные и исправленные ошибки

---

## ОБНОВЛЕНИЕ 2 (19 января 2026 г.)

### 3. ❌ Извлечение адресов вместо координат

**Проблема:**
Парсер извлекал адреса из параметра `q`, принимая их за координаты. Это приводило к созданию невалидных Waze ссылок.

**Пример проблемного поведения:**
```
Входная ссылка: https://maps.app.goo.gl/4jMTgXKsEdk5WJ9fA?g_st=ipc
Расширенный URL: ?q=Sea+Breeze+2,+Alkinoou+14,+Germasogeia+4046,+Кипр
Извлеченные "координаты": lat=Sea Breeze 2, lon=Alkinoou 14
Waze ссылка: https://waze.com/ul?ll=Sea Breeze 2,Alkinoou 14&navigate=yes ❌ НЕВАЛИДНАЯ
```

**Решение:**
Добавлена валидация координат — проверка, что извлеченные значения являются числами:

```go
func isValidCoordinate(s string) bool {
    s = strings.TrimSpace(s)
    _, err := strconv.ParseFloat(s, 64)
    return err == nil
}

// В коде парсинга:
if isValidCoordinate(lat) && isValidCoordinate(lon) {
    return lat, lon, nil
}
```

**Статус:** ✅ Исправлено

---

### 4. ✨ Добавлена поддержка координат текстом

**Новая функциональность:**
Теперь пользователи могут отправлять координаты просто текстом, без ссылки.

**Примеры:**
```
Вход: 34.6716201, 33.0354835
Выход: https://waze.com/ul?ll=34.6716201,33.0354835&navigate=yes

Вход: 55.755826,37.617300
Выход: https://waze.com/ul?ll=55.755826,37.617300&navigate=yes
```

**Реализация:**
```go
// Проверяем, может быть это просто координаты в формате "lat, lon"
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

**Статус:** ✅ Добавлено

---

### 5. 📝 Улучшена обработка ошибок в боте

**Проблема:**
Когда парсер не мог извлечь координаты, бот просто игнорировал сообщение, оставляя пользователя в недоумении.

**Решение:**
Добавлено понятное сообщение с инструкцией для пользователя:

```
❌ Не удалось извлечь координаты из ссылки.

📍 Как получить ссылку с координатами:
1. Откройте место в Google Maps
2. Нажмите правой кнопкой на место
3. Выберите "Что здесь?"
4. Внизу появятся координаты - скопируйте их
5. Или нажмите "Поделиться" и отправьте ссылку с координатами

Пример правильной ссылки:
https://www.google.com/maps/@34.6716,33.0354,15z
```

**Файл:** `internal/bot/bot.go`
**Статус:** ✅ Исправлено

---

## ОБНОВЛЕНИЕ 1 (19 января 2026 г.)

### 1. ❌ Ошибка извлечения URL из сообщений

**Проблема:**
Функция `extractURLs` в `internal/bot/bot.go` неправильно обрабатывала URL, отправленные как обычный текст (без форматирования Telegram). Вместо извлечения URL из текста, функция возвращала всё сообщение целиком.

**Пример проблемного поведения:**
```
Входное сообщение: "Check this link: https://example.com"
Ожидаемый результат: ["https://example.com"]
Фактический результат: ["Check this link: https://example.com"]
```

**Решение:**
Добавлено использование регулярного выражения для извлечения URL из текста:
```go
if len(urls) == 0 {
    // Извлекаем URL из текста с помощью регулярного выражения
    urlPattern := regexp.MustCompile(`https?://[^\s]+`)
    matches := urlPattern.FindAllString(msg.Text, -1)
    if len(matches) > 0 {
        urls = append(urls, matches...)
    } else {
        // Если URL не найден, попробуем парсить весь текст
        urls = append(urls, msg.Text)
    }
}
```

**Файл:** `internal/bot/bot.go`
**Строки:** 15-35
**Статус:** ✅ Исправлено

---

### 2. ❌ Отсутствие поддержки параметра `query` в Google Maps URL

**Проблема:**
Парсер `internal/mapsparser/parser.go` не обрабатывал Google Maps URL с параметром `query` (Search API формат). Поддерживался только параметр `q`.

**Примеры неработающих URL:**
```
https://www.google.com/maps/search/?api=1&query=51.5074,-0.1278
https://maps.google.com/?query=48.8566,2.3522
```

**Ошибка:**
```
Не удалось извлечь координаты из URL: https://www.google.com/maps/search/?api=1&query=51.5074,-0.1278
```

**Решение:**
Добавлена проверка обоих параметров `q` и `query`:
```go
// Проверяем параметры q и query
queryParam := u.Query().Get("q")
if queryParam == "" {
    queryParam = u.Query().Get("query")
}
if queryParam != "" {
    parts := strings.Split(queryParam, ",")
    if len(parts) >= 2 {
        lat, lon = strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
        fmt.Printf("Координаты из query параметра: lat=%s, lon=%s\n", lat, lon)
        return lat, lon, nil
    }
}
```

**Файл:** `internal/mapsparser/parser.go`
**Строки:** 46-58
**Статус:** ✅ Исправлено

---

## Улучшения тестирования

### Расширенный набор тестов для парсера

Добавлены новые тестовые случаи в `internal/mapsparser/parser_test.go`:

1. **@ координаты без точного совпадения**
   ```
   https://www.google.com/maps/@55.755826,37.617300,15z
   ```

2. **Search API формат**
   ```
   https://www.google.com/maps/search/?api=1&query=51.5074,-0.1278
   ```

3. **maps.google.com с параметром q**
   ```
   https://maps.google.com/maps?q=48.8566,2.3522
   ```

4. **Отрицательные координаты**
   ```
   https://www.google.com/maps?q=-33.8688,151.2093
   ```

**Файл:** `internal/mapsparser/parser_test.go`
**Статус:** ✅ Добавлено

---

## Результаты тестирования

### До исправлений (первая версия):
```
FAIL	github.com/v9lijj/gmaps2waze/internal/bot
FAIL	github.com/v9lijj/gmaps2waze/internal/mapsparser
```

### После первого исправления:
```
PASS	ok  	github.com/v9lijj/gmaps2waze/internal/bot
PASS	ok  	github.com/v9lijj/gmaps2waze/internal/mapsparser
PASS	ok  	github.com/v9lijj/gmaps2waze/internal/waze
```
13 из 13 тестов проходят успешно ✅

### После второго исправления (валидация координат):
```
PASS	ok  	github.com/v9lijj/gmaps2waze/internal/bot
PASS	ok  	github.com/v9lijj/gmaps2waze/internal/mapsparser (11 тестов)
PASS	ok  	github.com/v9lijj/gmaps2waze/internal/waze
```
16 из 16 тестов проходят успешно ✅

**Новые тесты:**
- ✅ Валидация координат vs адресов
- ✅ Парсинг координат из текста
- ✅ Парсинг координат без пробелов

---

## Поддерживаемые форматы Google Maps (проверено)

| Формат | Пример | Статус |
|--------|--------|--------|
| Query параметр `q` | `https://www.google.com/maps?q=34.67,33.03` | ✅ |
| Query параметр `query` | `https://www.google.com/maps/search/?api=1&query=51.50,-0.12` | ✅ |
| Короткие ссылки (с координатами) | `https://maps.app.goo.gl/xxxxx` → координаты | ✅ |
| Короткие ссылки (с адресом) | `https://maps.app.goo.gl/xxxxx` → адрес | ⚠️ Требует координаты |
| @ координаты | `https://www.google.com/maps/@55.75,37.61,15z` | ✅ |
| Place с !8m2!3d!4d | `https://www.google.com/maps/place/Name/@...!8m2!3d34.67!4d33.03` | ✅ |
| Отрицательные координаты | `https://www.google.com/maps?q=-33.86,151.20` | ✅ |
| maps.google.com | `https://maps.google.com/maps?q=48.85,2.35` | ✅ |
| /place/lat,lon | `https://www.google.com/maps/place/34.67,33.03` | ✅ |
| /search/lat,lon | `https://www.google.com/maps/search/34.67,33.03` | ✅ |
| **Координаты текстом** | `34.6716201, 33.0354835` | ✅ **НОВОЕ** |
| **Координаты без пробелов** | `55.755826,37.617300` | ✅ **НОВОЕ** |
| Адреса в параметре q | `?q=Sea+Breeze+2,+Alkinoou+14` | ⚠️ Отклоняется с инструкцией |

---

## Проверка работы конвертации

### Примеры успешной конвертации:

**Вход:**
```
https://www.google.com/maps?q=55.755826,37.617300
```

**Выход:**
```
https://waze.com/ul?ll=55.755826,37.617300&navigate=yes
```

---

**Вход:**
```
https://www.google.com/maps/search/?api=1&query=51.5074,-0.1278
```

**Выход:**
```
https://waze.com/ul?ll=51.5074,-0.1278&navigate=yes
```

---

**Вход:**
```
https://maps.app.goo.gl/F6X1mF216G1kbuWy7
```

**Выход:**
```
https://waze.com/ul?ll=34.7040502,33.0807065&navigate=yes
```

---

## Файлы изменений

1. `internal/bot/bot.go` - исправлена функция `extractURLs`
2. `internal/mapsparser/parser.go` - добавлена поддержка параметра `query`
3. `internal/mapsparser/parser_test.go` - расширены тесты
4. `README.md` - обновлена документация

---

## Заключение

Все обнаруженные ошибки в части перевода координат из Google Maps в Waze успешно исправлены. Бот теперь корректно:

✅ Извлекает URL из текстовых сообщений
✅ Поддерживает все основные форматы Google Maps URL
✅ Правильно обрабатывает отрицательные координаты
✅ Корректно формирует Waze ссылки для навигации
✅ **Валидирует координаты vs адреса**
✅ **Принимает координаты текстом**
✅ **Отправляет понятные инструкции при ошибках**

Протестировано на **16 различных сценариях использования**.

---

## Примеры работы после исправлений

### ✅ Успешные случаи:

**1. Ссылка с координатами:**
```
Вход: https://www.google.com/maps?q=34.6716201,33.0354835
Выход: https://waze.com/ul?ll=34.6716201,33.0354835&navigate=yes
```

**2. Координаты текстом:**
```
Вход: 34.6716201, 33.0354835
Выход: https://waze.com/ul?ll=34.6716201,33.0354835&navigate=yes
```

**3. Короткая ссылка с координатами:**
```
Вход: https://maps.app.goo.gl/F6X1mF216G1kbuWy7
Выход: https://waze.com/ul?ll=34.7040502,33.0807065&navigate=yes
```

### ⚠️ Обработка ошибок:

**Ссылка с адресом (без координат):**
```
Вход: https://maps.app.goo.gl/4jMTgXKsEdk5WJ9fA?g_st=ipc
Парсер: "Параметр q/query содержит адрес, а не координаты: Sea Breeze 2, Alkinoou 14"
Бот отправляет пользователю инструкцию:
  ❌ Не удалось извлечь координаты из ссылки.
  📍 Как получить ссылку с координатами...
```
