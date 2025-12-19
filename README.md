<!-- ABOUT THE PROJECT -->
# Тестовое задание в Effective Mobile

Этот репозиторий содержит решение тестового задания на позицию Junior разработчика в компанию Effective Mobile.

## О проекте

Это REST API, состоящий из следующих эндпоинтов:

- `GET /subscriptions` — Возвращает список подписок с фильтрами (`service_name`, `price`, `user_id`, `start_date`, `end_date`).
- `POST /subscriptions` — Добавляет новую подписку.
- `GET /subscriptions/{id}` — Возвращает подписку по идентификатору.
- `PATCH /subscriptions/{id}` — Частично обновляет подписку.
- `DELETE /subscriptions/{id}` — Удаляет подписку по идентификатору.
- `GET /total_cost` — Возвращает суммарную стоимость за период (`from`, `to`) с опциональными фильтрами (`service_name`, `user_id`).

Пример `POST /subscriptions`:
```json
{
  "service_name": "Netflix",
  "price": 999,
  "user_id": "b3b5c0b1-9b1b-4d4a-9e6f-5f3e0b7d2b0a",
  "start_date": "2026-07-01",
  "end_date": "2026-08-01"
}

```

Swagger UI доступен по адресу: `http://localhost:8000/swagger/`


<!-- GETTING STARTED -->
## Запуск проекта

### Запустите с помощью Docker Compose
Вы можете легко запустить проект локально с помощью Docker Compose, выполнив следующие шаги:

#### 1. Используйте `docker-compose.yaml` из репозитория
Файл `docker-compose.yaml` уже находится в корне проекта.

#### 2. Настройка архитектуры и переменных окружения
- При необходимости вы можете изменить порт на тот, который вам подходит.
- Выберите корректный тег образа в соответствии с архитектурой вашей системы.
    - **Для x86_64 (AMD64):** используйте `2.0-amd64` (указан в `docker-compose.yaml`)
    - **Для ARM64 (e.g., Raspberry Pi):** используйте `2.0-arm64`

#### 3. Запуск
Выполните следующую команду в терминале для запуска проекта

```sh
sudo docker-compose up -d
```  

<br>

<!-- CONTACT -->
## Контакты

Камиль Нуриев - [telegram](https://t.me/dafraer) - kdnuriev@gmail.com
