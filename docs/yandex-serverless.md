# MemPalace в Yandex Cloud

Ветка `eng-yandex`. Задание курса — опубликовать приложение без входа по HTTPS, показывать версии фронтенда и бэкенда, направлять запросы через API Gateway на несколько реплик, хранить данные в Serverless YDB и предоставить проверяющему доступ к стенду и скриптам обновления.

**Публичный HTTPS-адрес:** появится после успешного облачного развёртывания. После проверки `make yandex-launch` запишет ссылку сюда.

## Архитектура

- **API Gateway** принимает HTTPS-запросы на служебном домене `*.apigw.yandexcloud.net`. Страницы и ассеты обслуживает закрытая **Cloud Function** на Node.js 22. Она отдаёт статические файлы существующего тренажёра.
- **Serverless Containers** `mempalace-a` и `mempalace-b` запускают одну сборку Go-бэкенда. Gateway распределяет обращения к API между ними с весами 50/50. Выбор случайный, поэтому при последовательных запросах возможны повторы. Внизу каждой страницы видны версии фронтенда и бэкенда и метка реплики. Кнопка **Check backend** выполняет новый запрос.
- **Serverless YDB** хранит состояние раунда. Игрок может получить последовательность от одной реплики, а проверить ответ через другую. Раунд доступен для проверки 15 минут. YDB удаляет записи примерно через сутки по TTL таблицы.
- Публичные маршруты API ограничены конфигурацией игры, версией, созданием раунда и проверкой ответа. OAuth, сессии, PostgreSQL и инфраструктура мониторинга в этот профиль не входят. Сервисные аккаунты нужны для внутренних вызовов Gateway и доступа к YDB.

## Первое развёртывание

Нужны PowerShell 7, Yandex CLI, Make, Go 1.26.5 и Docker с Linux Engine. В облаке должен быть подключён биллинг. Профилю `yc` нужны права на создание каталога, ресурсов и назначение ролей. Запускайте команды из корня репозитория.

```powershell
yc resource-manager cloud list
# Подставьте ID облака, привязанного к платёжному аккаунту с грантом.
$env:YDX_CLOUD_ID = '<ID облака>'
# Если нужный профиль не активен, укажите его имя.
# $env:YDX_PROFILE = 'course'
make yandex-launch
```

Команда `make yandex-launch` развёртывает и проверяет стенд, затем сохраняет публичный адрес в этом документе.

Bootstrap создаёт выделенный каталог `mempalace-serverless`, реестр, Serverless YDB, два сервисных аккаунта, функцию, два контейнера и API Gateway. Повторный запуск в том же облаке использует ресурсы с теми же именами и публикует новые версии. Конфигурация ресурсов и URL сохраняются в локальном `deploy/yandex/.state.json`. Файл игнорируется Git и содержит только идентификаторы, DSN и адрес, без ключей и токенов. Скрипт обновления контейнеров настраивает credential helper для `cr.yandex` через `yc`.

## Обновление и проверка

| Команда | Действие |
| --- | --- |
| `make yandex-update-containers` | Собирает Linux-образ, публикует его в Container Registry и развёртывает две ревизии |
| `make yandex-update-function` | Упаковывает статику и публикует новую версию Cloud Function |
| `make yandex-create-schema` | Получает временный IAM-токен через `yc` и запускает приложение в режиме `migrate`. Повторный вызов безопасен для данных |
| `make yandex-verify` | Проверяет HTTPS, статические ассеты, версии двух реплик и прохождение раунда между репликами |
| `make test-yandex` | Проверяет обработчик фронтенда и запускает тест хранилища при заданном `YDB_TEST_DSN` |

По умолчанию версия содержит короткий хеш Git и время сборки в UTC. Для собственной метки перед запуском задайте `YDX_VERSION`. Для проверки по известному публичному адресу на другой машине задайте `YDX_URL`. Для теста на облачной YDB задайте `YDB_TEST_DSN` и передайте IAM-токен через `YDB_IAM_TOKEN`.

## Доступ проверяющего

Выдайте доступ Ивану Домашних (`digisturm@yandex.ru`) вручную через консоль Yandex Cloud. Если он ещё не состоит в организации, отправьте приглашение через Yandex Identity Hub. После принятия приглашения назначьте роли на ресурсах стенда.

| Ресурс | Роли |
| --- | --- |
| Каталог `mempalace-serverless` | `viewer`, `functions.editor`, `serverless-containers.editor` |
| Container Registry `mempalace` | `container-registry.images.pusher` |
| База YDB `mempalace` | `ydb.editor` |
| Сервисный аккаунт `mempalace-runtime` | `iam.serviceAccounts.user` |

Передайте проверяющему ссылку на стенд, ветку `eng-yandex` и копию `deploy/yandex/.state.json` для запуска скриптов обновления. Для других проверяющих повторите выдачу ролей с их аккаунтами.

## Справка Yandex Cloud

- [Случайное распределение запросов в API Gateway](https://yandex.cloud/en/docs/api-gateway/concepts/extensions/canary)
- [Интеграция Gateway с Serverless Containers](https://yandex.cloud/en/docs/api-gateway/concepts/extensions/containers)
- [Интеграция Gateway с Cloud Functions](https://yandex.cloud/en/docs/api-gateway/concepts/extensions/cloud-functions)
- [Создание Serverless YDB](https://yandex.cloud/en/docs/ydb/quickstart)
- [Приглашение пользователя в организацию](https://yandex.cloud/en/docs/organization/operations/add-account)
