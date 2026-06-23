# KSC App Category From Hashlist

Утилита для массового наполнения категорий приложений в **Kaspersky Security Center (KSC)** по SHA-256 хешам файлов. На момент написания (октябрь 2025 года) такая операция недоступна встроенными средствами управления KSC.

В репозитории две реализации с одинаковой логикой работы:

| Каталог | Язык | Файл / бинарник |
| ------- | ---- | --------------- |
| `Python/` | Python 3 | `app_category_from_hashlist.py` |
| `Go/` | Go 1.25+ | `ksc_app_category_from_hashlist` (собирается из исходников) |

## Как это работает

1. Утилита собирает SHA-256 хеши из одного или нескольких источников (файл со списком, одиночный хеш, вычисление хеша файлов).
2. Выполняется аутентификация в KSC REST API (`Session.StartSession`).
3. Отправляется запрос на создание категории (`FileCategorizer2.CreateCategory`).
4. Если категория с таким именем уже существует (код ошибки API `1224`), утилита находит её по имени (`FileCategorizer2.GetCategory`) и обновляет (`FileCategorizer2.UpdateCategory`), объединяя существующие хеши с новыми.
5. Дубликаты хешей не добавляются.
6. Сессия завершается (`Session.EndSession`).

Проверка TLS-сертификата KSC отключена (самоподписанные сертификаты поддерживаются).

## Требования

### Python

- Python 3
- Зависимости: `requests`, `urllib3`

```bash
cd Python
python -m venv .venv
.venv\Scripts\activate        # Windows
# source .venv/bin/activate   # Linux / macOS
pip install requests urllib3
```

### Go

- Go 1.25 или новее

```bash
cd Go
go build -o ksc_app_category_from_hashlist .
```

## Опции командной строки

Обе реализации поддерживают одинаковый набор опций.

| Опция | Назначение | Обязательность |
| ----- | ---------- | -------------- |
| `-h`, `--help` | Вывести справку | — |
| `--address SERVER_ADDRESS` | Адрес KSC сервера (по умолчанию: `127.0.0.1`) | — |
| `--port SERVER_PORT` | Порт API KSC (по умолчанию: `13299`) | — |
| `--username USERNAME` | Логин для аутентификации (пароль запрашивается интерактивно) | **+** |
| `--internal` | Аутентификация как внутренний пользователь KSC | — |
| `--hash-file HASH_FILE` | Файл с SHA-256 хешами (по одному на строку) | * |
| `--hash HASH` | Одиночный SHA-256 хеш | * |
| `--file-to-hash FILE` | Файл, SHA-256 хеш которого будет вычислен и добавлен (опцию можно указать несколько раз) | * |
| `--category CATEGORY` | Имя категории приложений на KSC | **+** |

\* Необходимо указать **хотя бы один** из источников хешей: `--hash-file`, `--hash` и/или `--file-to-hash`. Источники можно комбинировать.

Невалидные строки в файле хешей (не соответствующие формату SHA-256 — 64 hex-символа) пропускаются с сообщением об ошибке.

## Поведение при работе с категорией

- Если категория из `--category` **не существует** — она будет создана и наполнена указанными хешами.
- Если категория **уже существует** — её содержимое объединяется с добавляемыми хешами.
- Хеши, которые уже есть в категории, повторно не добавляются.

## Аутентификация и 2FA

- Пароль запрашивается интерактивно (без эха в терминал).
- Поддерживается двухфакторная аутентификация (TOTP): при необходимости утилита запросит одноразовый код.
- Для внутренних учётных записей KSC используйте флаг `--internal`.

## Примеры

Импорт хешей из файла (Python):

```bash
python app_category_from_hashlist.py --address 192.168.5.12 --username admin --hash-file hashes.txt --category FSTEK
```

Импорт хешей из файла (Go):

```bash
./ksc_app_category_from_hashlist --address 192.168.5.12 --username admin --hash-file hashes.txt --category FSTEK
```

Добавление одного хеша:

```bash
python app_category_from_hashlist.py --username admin --hash a1b2c3d4e5f6789012345678901234567890abcdef1234567890abcdef123456 --category FSTEK
```

Вычисление хешей файлов и добавление в категорию:

```bash
python app_category_from_hashlist.py --username admin --file-to-hash app1.exe --file-to-hash app2.exe --category FSTEK
```

Комбинирование источников:

```bash
python app_category_from_hashlist.py --username admin --hash-file hashes.txt --hash abc... --file-to-hash installer.msi --category FSTEK
```

Подключение к KSC на нестандартном порту с внутренней учётной записью:

```bash
python app_category_from_hashlist.py --address ksc.example.com --port 13299 --username kscadmin --internal --hash-file hashes.txt --category MyCategory
```

## Структура репозитория

```
KSCAppCategoryFromHashlist/
├── Python/
│   └── app_category_from_hashlist.py   # Python-реализация
├── Go/
│   ├── main.go                         # Точка входа
│   ├── cmd.go                          # CLI (cobra)
│   ├── ksc_api.go                      # Работа с KSC REST API
│   ├── user_input.go                   # Ввод пароля, чтение и валидация хешей
│   ├── types.go                        # Структуры данных API
│   ├── logger.go                       # Цветной вывод сообщений
│   ├── go.mod
│   └── go.sum
└── README.md
```

## Используемые методы KSC REST API

| Метод | Назначение |
| ----- | ---------- |
| `Session.StartSession` | Аутентификация (KSCBasic / KSCMFA) |
| `FileCategorizer2.CreateCategory` | Создание категории |
| `FileCategorizer2.GetCategory` | Получение категории по ID |
| `FileCategorizer2.UpdateCategory` | Обновление существующей категории |
| `Session.EndSession` | Завершение сессии |

Базовый URL: `https://<address>:<port>/api/v1.0/`
