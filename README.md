# User API

Учебный проект с HTTP API для работы с пользователями. В репозитории лежат Python-файлы (`api.py`, `utils.py`) и отдельный Go-сервис (`go-server`), который выступает основным запускаемым приложением. Go-сервис хранит пользователей в SQLite, а список последних активаций — в памяти.

## Структура проекта

- `go-server/` — основной HTTP-сервис на Go: `cmd/user-api` (точка входа), `internal/` (конфигурация, маршруты, обработчики, модели, хранилище и менеджер активности).
- `go-server/go.mod` — описание Go-зависимостей (файл `go.sum` в репозитории отсутствует; при сборке Docker-образа выполняются `go mod download` и `go mod tidy`).
- `go-server/test_endpoints.py` — проверочный скрипт на стандартной библиотеке Python (тестирует ожидаемые и неподдерживаемые HTTP-методы на всех маршрутах).
- `go-server/README.md` — перенаправление на этот файл.
- `openapi.yaml` — OpenAPI-спецификация API.
- `Dockerfile`, `.dockerignore` — сборка контейнера с Go-сервисом.
- `.gitignore` — исключения для Git (`venv/`, кэш Python, `.env`, локальные БД и системные файлы).
- `api.py`, `utils.py`, `requirements.txt` — Python-часть (Flask API и вспомогательные функции для SQLite, PBKDF2-хеширования паролей и списка активности; Go-сервером не используется).

## Результаты аудита и доработки

| Область | Изменение / статус |
| --- | --- |
| Безопасность и логика (`api.py`, `utils.py`) | В текущей версии проверены валидация JSON и имени, параметризованные SQL-запросы, блокировка для списка активаций и PBKDF2-хеширование паролей. *(Ограничение: Git-репозиторий инициализирован после правок, поэтому diff с исходным шаблоном не сохранился.)* Функции `utils.py` (теги, пароли, роль администратора) в Go API не переносились. |
| Git и Docker-контекст | Добавлен `.gitignore`; в `.dockerignore` добавлены `*.py[cod]` и `*.sqlite3` с сохранением остальных исключений. |
| Документация | Вся документация собрана в корневом `README.md`; `go-server/README.md` ссылается на него. |
| Проверка эндпоинтов | `go-server/test_endpoints.py` расширен проверками корректных и недопустимых HTTP-методов для всех пяти маршрутов (`POST /adduser` отправляет `{}` и не создаёт запись). |
| Go-зависимости | `go.sum` не зафиксирован в репозитории; при сборке образа зависимости подтягиваются через `go mod download` и `go mod tidy`. |

## Зависимости

- **Go-сервис:** `go-server/go.mod` (внешний драйвер `modernc.org/sqlite`).
- **Python-часть:** `requirements.txt` (`Flask`); `utils.py` и `test_endpoints.py` используют только стандартную библиотеку Python.

## API

Полная спецификация: [`openapi.yaml`](openapi.yaml). Сервис слушает порт `8080`.

| Метод | Путь | Ответ |
| --- | --- | --- |
| `POST` | `/adduser` | `201`, объект пользователя (`id`, `name`) |
| `GET` | `/user/{uid}` | `200`, пользователь; `404`, если не найден |
| `GET` | `/activate/{uid}` | `200`, статус и список активных ID |
| `GET` | `/slow` | `200`, результат вычисления |
| `GET` | `/wrong` | `200`, `{"msg":"ok","data":10}` |

Маршрут `/activate/{uid}` принимает только **`GET`** (на `POST` сервер возвращает `405 Method Not Allowed`). Список последних активаций (до трёх ID) хранится в памяти и сбрасывается при перезапуске контейнера. Пользователи сохраняются в SQLite внутри Docker volume.

## Запуск в Docker

Команды выполняются из корня проекта.

Локальная сборка и запуск в фоновом режиме:

```sh
docker build -t user-api:local .
docker run -d --name user-api --rm -p 8080:8080 -v user-api-data:/data user-api:local
```

Запуск готового образа из Docker Hub:

```sh
docker pull tanechka678/user-api:latest
docker run -d --name user-api --rm -p 8080:8080 -v user-api-data:/data tanechka678/user-api:latest
```

Остановка контейнера (база в именованном volume `user-api-data` сохранится):

```sh
docker stop user-api
```

## Проверка эндпоинтов

Автоматическая проверка всех маршрутов из корня проекта (не создаёт пользователя, ожидает `400` на пустой `POST /adduser` и `405` на неподдерживаемые методы):

```powershell
# Windows
py go-server\test_endpoints.py

# Linux / macOS
python3 go-server/test_endpoints.py
```

Ручная проверка в PowerShell (`POST /adduser` добавит запись в базу; в `/user/{id}` подставь `id` из ответа):

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8080/adduser -ContentType 'application/json' -Body '{"name":"Check user"}'
Invoke-RestMethod http://localhost:8080/user/1
Invoke-RestMethod http://localhost:8080/activate/1
Invoke-RestMethod http://localhost:8080/activate/2
Invoke-RestMethod http://localhost:8080/slow
Invoke-RestMethod http://localhost:8080/wrong
```