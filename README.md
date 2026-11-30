# Experiment Comparator

REST API для хранения, анализа и сравнения результатов вычислительных экспериментов.

Проект позволяет проводить эксперименты с различными алгоритмами, сохранять показатели их выполнения и сравнивать результаты по времени выполнения, потреблению памяти и точности.

## Возможности

- Создание и удаление экспериментов.
- Получение списка экспериментов и информации об отдельном эксперименте.
- Добавление результатов выполнения алгоритмов.
- Просмотр результатов эксперимента.
- Сравнение алгоритмов по нескольким показателям:
  - среднее время выполнения;
  - среднее потребление памяти;
  - средняя точность.
- Определение наиболее быстрого и наиболее эффективного по памяти алгоритма.
- Автоматическое создание и обновление структуры базы данных.
- Интерактивная документация API с помощью Swagger UI.

## Используемые технологии

| Технология | Назначение |
|---|---|
| Go | Основной язык программирования |
| Gin | Создание REST API |
| PostgreSQL | Хранение данных |
| GORM | ORM и работа с базой данных |
| Testify | Написание и выполнение тестов |
| SQLite | База данных для тестирования |
| Docker | Контейнеризация приложения |
| Docker Compose | Совместный запуск приложения и БД |
| GitHub Actions | Автоматизация CI/CD |
| GitHub Container Registry | Хранение Docker-образов |
| Swagger / OpenAPI | Документирование API |
| GitHub Pages | Публикация документации |

## Архитектура проекта

```text
CW_DEVOPS/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── config/
│   ├── database/
│   ├── handlers/
│   ├── models/
│   ├── repository/
│   └── services/
├── tests/
├── docs/
│   ├── index.html
│   └── openapi.yaml
├── .github/
│   └── workflows/
│       ├── ci.yml
│       ├── cd.yml
│       └── pages.yml
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

## Запуск приложения

Для запуска необходимы Docker и Docker Compose.

Клонирование репозитория:

```bash
git clone https://github.com/ko4garM/CW_DEVOPS.git
cd CW_DEVOPS
```

Загрузка актуального Docker-образа и запуск приложения:

```bash
docker compose pull
docker compose up -d
```

Проверка запущенных контейнеров:

```bash
docker compose ps
```

После запуска приложение доступно по адресу:

```text
http://localhost:8080
```

Проверка работоспособности сервера:

```bash
curl http://localhost:8080/health
```

Ожидаемый ответ:

```json
{
  "service": "experiment-comparator",
  "status": "ok"
}
```

## API

Основные эндпоинты приложения:

| Метод | URL | Назначение |
|---|---|---|
| GET | `/health` | Проверка состояния сервера |
| POST | `/api/v1/experiments` | Создание эксперимента |
| GET | `/api/v1/experiments` | Получение списка экспериментов |
| GET | `/api/v1/experiments/{id}` | Получение эксперимента |
| DELETE | `/api/v1/experiments/{id}` | Удаление эксперимента |
| POST | `/api/v1/experiments/{id}/results` | Добавление результата |
| GET | `/api/v1/experiments/{id}/results` | Получение результатов |
| GET | `/api/v1/experiments/{id}/compare` | Сравнение результатов |

## Документация API

Интерактивная документация Swagger UI опубликована с помощью GitHub Pages:

[Открыть Swagger UI](https://ko4garm.github.io/CW_DEVOPS/)

В документации представлены доступные методы API, параметры запросов и форматы ответов.

## Тестирование

Для запуска тестов локально:

```bash
go test ./...
```

Для запуска с отображением покрытия:

```bash
go test -cover ./...
```

Для проверки кода:

```bash
go vet ./...
```

## CI/CD

В проекте настроены три GitHub Actions workflow.

**CI (`ci.yml`)**

Автоматически выполняет:
- проверку форматирования Go-кода;
- статический анализ с помощью `go vet`;
- запуск автоматических тестов;
- сборку приложения.

**CD (`cd.yml`)**

После успешного выполнения CI:
- собирает Docker-образ приложения;
- публикует его в GitHub Container Registry;
- присваивает образу тег `latest` и тег с идентификатором коммита.

**GitHub Pages (`pages.yml`)**

Автоматически публикует документацию из папки `docs/` на GitHub Pages.

## Репозиторий

GitHub: [ko4garM/CW_DEVOPS](https://github.com/ko4garM/CW_DEVOPS)

Docker-образ: `ghcr.io/ko4garm/cw_devops:latest`

Документация: [Swagger UI](https://ko4garm.github.io/CW_DEVOPS/)
