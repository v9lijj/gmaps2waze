# CI/CD Documentation

## GitHub Actions Workflows

### 1. Tests Workflow (`test.yml`)

Запускается при:
- Push в `main`/`master`
- Pull Request в `main`/`master`

**Этапы:**
1. Checkout кода
2. Установка Go 1.21
3. Загрузка зависимостей
4. Запуск тестов с coverage
5. Загрузка coverage в Codecov
6. Запуск golangci-lint
7. Сборка бинарника

### 2. Docker Build and Push Workflow (`docker-publish.yml`)

Запускается при:
- Push в `main`/`master`
- Создании тега `v*.*.*`
- Pull Request (только сборка, без push)

**Этапы:**
1. Checkout кода
2. Setup Docker Buildx для multi-platform builds
3. Логин в GitHub Container Registry
4. Извлечение метаданных (теги, labels)
5. Сборка и push образа
6. Генерация attestation для безопасности

## Теги Docker образов

### Автоматические теги

| Git событие | Docker теги |
|------------|-------------|
| Push в `main` | `main`, `main-{sha}` |
| Tag `v1.2.3` | `1.2.3`, `1.2`, `1`, `latest` |
| Tag `v2.0.0` | `2.0.0`, `2.0`, `2`, `latest` |
| PR | Только сборка, без push |

### Примеры

```bash
# Последняя версия
docker pull ghcr.io/v9lijj/gmaps2waze:latest

# Конкретная версия
docker pull ghcr.io/v9lijj/gmaps2waze:1.2.1

# Major.minor
docker pull ghcr.io/v9lijj/gmaps2waze:1.2

# Последний коммит в main
docker pull ghcr.io/v9lijj/gmaps2waze:main
```

## Создание нового релиза

### Шаг 1: Подготовка

```bash
# Убедитесь что все тесты проходят
go test ./...

# Обновите CHANGELOG.md
vim CHANGELOG.md

# Коммит изменений
git add .
git commit -m "chore: prepare release v1.2.2"
git push
```

### Шаг 2: Создание тега

```bash
# Создайте и push тег
git tag -a v1.2.2 -m "Release v1.2.2"
git push origin v1.2.2
```

### Шаг 3: GitHub Actions автоматически

1. Запустит тесты
2. Соберет Docker образ для `linux/amd64` и `linux/arm64`
3. Опубликует образ в GHCR с тегами:
   - `ghcr.io/v9lijj/gmaps2waze:1.2.2`
   - `ghcr.io/v9lijj/gmaps2waze:1.2`
   - `ghcr.io/v9lijj/gmaps2waze:1`
   - `ghcr.io/v9lijj/gmaps2waze:latest`

### Шаг 4: GitHub Release (опционально)

Создайте релиз в GitHub UI:
1. Перейдите на https://github.com/v9lijj/gmaps2waze/releases/new
2. Выберите тег `v1.2.2`
3. Добавьте описание из CHANGELOG
4. Publish release

## Настройка в новом репозитории

### 1. Включите GitHub Container Registry

В настройках репозитория:
1. Settings → Actions → General
2. Workflow permissions → Read and write permissions
3. Allow GitHub Actions to create and approve pull requests ✓

### 2. Сделайте образ публичным (опционально)

1. Перейдите в https://github.com/users/v9lijj/packages/container/gmaps2waze
2. Package settings → Change visibility → Public

### 3. Добавьте Codecov (опционально)

1. Зарегистрируйтесь на https://codecov.io
2. Добавьте репозиторий
3. Скопируйте token
4. Settings → Secrets → New repository secret
5. Name: `CODECOV_TOKEN`, Value: ваш токен

## Локальная сборка Docker образа

```bash
# Сборка для текущей платформы
docker build -t gmaps2waze:local .

# Multi-platform сборка (требует buildx)
docker buildx build \
  --platform linux/amd64,linux/arm64 \
  -t gmaps2waze:multi \
  .

# Сборка с кешем
docker build \
  --cache-from ghcr.io/v9lijj/gmaps2waze:latest \
  -t gmaps2waze:local \
  .
```

## Отладка CI/CD

### Просмотр логов Actions

1. Перейдите в GitHub → Actions
2. Выберите workflow run
3. Кликните на job для просмотра логов

### Локальный запуск Actions

Используйте [act](https://github.com/nektos/act):

```bash
# Установка
brew install act  # macOS
# или
curl https://raw.githubusercontent.com/nektos/act/master/install.sh | sudo bash

# Запуск workflow
act push

# Запуск конкретного job
act -j test

# С секретами
act -s GITHUB_TOKEN=your_token
```

### Проверка Dockerfile

```bash
# Hadolint для проверки best practices
docker run --rm -i hadolint/hadolint < Dockerfile

# Dive для анализа слоев
docker run --rm -it \
  -v /var/run/docker.sock:/var/run/docker.sock \
  wagoodman/dive:latest gmaps2waze:local
```

## Безопасность

### Secrets

Никогда не храните токены в коде!

```bash
# Неправильно ❌
TELEGRAM_BOT_TOKEN=123456:ABC...

# Правильно ✅
# В GitHub: Settings → Secrets → Actions
# Используйте: ${{ secrets.TELEGRAM_BOT_TOKEN }}
```

### Сканирование уязвимостей

Добавьте в workflow:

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

## Мониторинг

### Badge в README

Добавьте в README.md:

```markdown
![Tests](https://github.com/v9lijj/gmaps2waze/workflows/Tests/badge.svg)
![Docker](https://github.com/v9lijj/gmaps2waze/workflows/Docker%20Build%20and%20Push/badge.svg)
[![codecov](https://codecov.io/gh/v9lijj/gmaps2waze/branch/main/graph/badge.svg)](https://codecov.io/gh/v9lijj/gmaps2waze)
```

### Уведомления

Настройте уведомления в GitHub:
1. Watch → Custom → Workflows
2. Notifications → Email notifications ✓

## Best Practices

✅ **Всегда запускайте тесты перед сборкой**
✅ **Используйте multi-stage builds**
✅ **Кешируйте зависимости**
✅ **Тегируйте образы по semver**
✅ **Сканируйте на уязвимости**
✅ **Используйте attestation для безопасности**
✅ **Собирайте для нескольких платформ**
✅ **Минимизируйте размер образа**
✅ **Запускайте от непривилегированного пользователя**
✅ **Документируйте процесс**

## Troubleshooting

### Ошибка: denied: permission_denied

**Решение:** Проверьте Workflow permissions в Settings → Actions → General

### Ошибка: failed to push manifest

**Решение:** Убедитесь что package существует и публичный

### Медленная сборка

**Решение:** Используйте cache в workflow:

```yaml
cache-from: type=gha
cache-to: type=gha,mode=max
```

## Ссылки

- [GitHub Actions Documentation](https://docs.github.com/en/actions)
- [Docker Build Push Action](https://github.com/docker/build-push-action)
- [GitHub Container Registry](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry)
- [Semantic Versioning](https://semver.org/)
