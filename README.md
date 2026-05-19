# Лабораторная работа 13 — Вариант 4 (Повышенная сложность) — Ведешкин Андрей Георгиевич — группа 221131

## Общая структура проекта
```text
./
├── cmd/ # Точки входа Go-сервисов
│   ├── autoscaler/ # Динамическое масштабирование
│   ├── collector/ # Сбор данных
│   ├── evaluator/ # Оценка и состояние (Redis)
│   ├── generator/ # Генерация рекомендаций (структурированный список)
│   ├── orchestrator/ # Оркестратор (аукционы, цепочки)
│   └── similarity/ # Поиск похожих (аукцион)
├── internal/ # Внутренние библиотеки
│   ├── models/ # Модели данных Task
│   ├── natsutil/ # Обёртка над NATS с трассировкой
│   ├── redis/ # Клиент Redis
│   └── tracing/ # Инициализация OpenTelemetry
├── python/
│   ├── llm_agent/ # Python-агент с Groq API
│   ├── main.py
│   ├── requirements.txt
│   └── test_agent.py
├── web_monitor/ # Веб-интерфейс (FastAPI + Jinja2)
│   ├── templates/index.html
│   ├── app.py
│   └── requirements.txt
├── docker/ # Dockerfile для Go-сервисов
├── tests/ # Интеграционные тесты
│   └── pipeline_integration_test.ps1
├── docker-compose.yml # Запуск всех сервисов, Redis, NATS, Jaeger
├── go.mod / go.sum
├── .env.example
├── .gitignore
└── README.md
```

---

## Реализованные задания повышенной сложности

| № | Задание | Реализация в проекте |
|---|---------|----------------------|
| 1 | **3–5 агентов на Go** | 4 агента предметной области: `collector`, `similarity`, `generator`, `evaluator`. Каждый – отдельный микросервис, общение через NATS. |
| 2 | **Цепочки задач (pipeline)** | Оркестратор управляет последовательностью: `collector` → аукцион `similarity` → `generator` → `evaluator` → LLM-агент → сохранение результата. |
| 3 | **Распределённая трассировка (Jaeger)** | OpenTelemetry интегрирован во все агенты. Трейсы собираются в Jaeger (запущен в Docker). Просмотр по `http://localhost:16686`. |
| 4 | **Агент с состоянием (Redis)** | `evaluator` сохраняет в Redis счётчик обработанных задач, последний ID, последний вывод LLM. При перезапуске состояние восстанавливается. |
| 5 | **Динамическое масштабирование** | `autoscaler` мониторит нагрузку на аукцион и при превышении порога (4 ставки/сек) запускает дополнительные экземпляры `similarity` через Docker API. |
| 6 | **Аукционное распределение задач** | Для `similarity`: агенты отправляют ставки со случайной стоимостью, оркестратор выбирает победителя с минимальной стоимостью. |
| 7 | **Интеграция LLM-агента (Python)** | Python-агент с **Groq API** (облачный LLM). Получает задачу, генерирует персональную рекомендацию, возвращает результат в NATS. *Локальная LLM не требуется.* |
| 8 | **Веб-интерфейс для мониторинга** | FastAPI + Jinja2: отображение метрик Redis, статуса NATS, последней рекомендации, кнопка ручного запуска задачи. Обновление каждые 5 секунд. |

---

## Взаимодействие с проектом

### Требования
- Docker и Docker Compose
- Go 1.26+
- Python 3.11+
- Ключ API Groq (задать в `.env`, см. `.env.example`)

### Запуск всей системы

```bash
# Скопировать и заполнить .env
cp .env.example .env
# Вписать GROQ_API_KEY=ваш_ключ

# Запустить все сервисы
docker-compose up --build
```

После запуска доступны:

    Веб-интерфейс – http://localhost:8080

    Jaeger UI – http://localhost:16686

    NATS monitoring – http://localhost:8222

Ручной запуск задачи (через веб-интерфейс)

    Открыть http://localhost:8080

    В поле user_id ввести, например, user123

    Нажать «Запустить задачу»

    Через 5–10 секунд внизу страницы появится сгенерированная рекомендация.

Запуск тестов
Unit-тесты Go
```bash

go test ./internal/... ./cmd/... -v
```

Тест Python-агента
```bash

cd python/llm_agent
pip install -r requirements.txt
python -m pytest test_agent.py -v
```
Интеграционный тест (PowerShell)
```bash

.\tests\pipeline_integration_test.ps1
```
Проверяет, что все контейнеры работают, создаёт задачу через API, ждёт выполнения, проверяет счётчик в Redis и наличие трейсов в Jaeger.
Демонстрация ключевых возможностей
1. Цепочка задач и трассировка

Откройте Jaeger, выберите сервис orchestrator и найдите свежий трейс. Вы увидите spans:

    orchestrator: publish_collect

    collector: handle

    orchestrator: auction_request

    similarity: bid

    similarity: process

    generator: generate

    evaluator: evaluate

    llm_agent: call_groq

2. Состояние в Redis

После выполнения нескольких задач выполните:
```bash

docker exec lab_13-redis-1 redis-cli GET tasks_evaluated
docker exec lab_13-redis-1 redis-cli GET last_llm_output
```
3. Динамическое масштабирование

Искусственно создайте нагрузку:
```bash

for i in {1..20}; do curl -X POST http://localhost:8080/task -H "Content-Type: application/json" -d '{"user_id":"stress"}' & done
```
Через несколько секунд docker ps покажет несколько контейнеров lab_13-similarity.
4. Аукцион

В логах оркестратора (docker-compose logs orchestrator) видны ставки агентов и выбор победителя.
5. Веб-интерфейс

Работает, а также обновляет значения в реальном времени

Итоги

Все 8 заданий повышенной сложности выполнены в полном объёме. Система демонстрирует:

    Микросервисную архитектуру на Go и Python;

    Асинхронное общение через NATS;

    Полную наблюдаемость (traces, метрики, логи);

    Отказоустойчивость (состояние в Redis, перезапуск агентов);

    Интеллектуальную генерацию рекомендаций через облачный LLM (Groq).