# Remote Servers — Контекст

> Отвечать на русском языке.

## Серверы

| Сервер | IP | Назначение | Статус |
|--------|----|-----------|--------|
| main (прод) | 46.29.9.249 | Старый монолит PHP | Не трогать |
| bitrix (прод) | 45.128.207.240 | Прод сайта на Bitrix | Не трогать |
| **yapps** | 46.29.9.98 | Копия монолита, `/api` переписан с PHP на Go | Активен |
| **yapps — apps.yug-avto.ru** | 46.29.9.98 | Перенесённый домен со старого прода (шаги 1–6) | Активен (ждёт DNS) |
| **htest** | 46.29.9.252 | Копия Bitrix, доработана под Go API | Активен |

## Доступ

| Назначение | Команда |
|-----------|---------|
| yapps/htest (admin) | `ssh -i ~/.ssh/remote_server admin@46.29.9.98` (или .252) |
| Прод (admin) | `ssh -i ~/.ssh/id_vscode admin@46.29.9.249` |
| sudo-пароль | `gF42M!zPc3` (на yapps/htest, для user) |

## База

- MySQL: `admin_apps_usr` / `n3oCTvk9NL` / `admin_apps`
- Активная таблица: `yapps_app_cis_vehicles_one` или `_two` (см. `yapps_app_cis_tables`)
- Справочники: `yapps_app_cis_brands`, `yapps_app_cis_models_new`, `yapps_app_cis_engines`, `yapps_app_cis_transmissions`, `yapps_app_cis_drives`, `yapps_app_cis_bodies` (22: flatbed), `yapps_app_cis_colors`, `yapps_app_cis_comparisons`

## Локальные пути

| Проект | Путь |
|--------|------|
| htest | `/Users/boretscy/Documents/Work/YA/remoteServers/htest/h.avatr-yugavto.ru/` |
| yapps php (avatr) | `/Users/boretscy/Documents/Work/YA/remoteServers/yapps/apps.avatr-yugavto.ru/` |
| yapps Go | `/Users/boretscy/Documents/Work/YA/remoteServers/yapps/apps.avatr-yugavto.ru/go/` |
| yapps php (новый домен) | `/Users/boretscy/Documents/Work/YA/remoteServers/yapps/apps.yug-avto.ru/` |

## Go API

- **Два независимых экземпляра**: avatr (test) на `:8081`, yug (prod) на `:8080`
- Nginx проксирует `/api/v1/` через `map $host $api_backend` в `conf.d/` + `proxy_pass $api_backend;` в `fastpanel2-includes/api-goproxy.conf`
- `localhost` не используется (требует resolver), везде `127.0.0.1`
- Токен: `ef6541490c8bb9d481d37020b6a1953e`
- `.env` на сервере
- Изображения: URL в БД теперь `.webp` (фикс #17). Nginx отдаёт `.webp` статически только на `apps.avatr-yugavto.ru`. На `apps.yug-avto.ru` `.webp` перехватывается Bitrix (no static rule) — body fallback используют `apps.avatr-yugavto.ru`.

### Эндпоинты

| Эндпоинт | Метод | Описание |
|----------|-------|----------|
| `/api/v1/cis/filter` | GET | Фильтр каталога (+meta блок) |
| `/api/v1/cis/random` | GET | Случайные авто (подборки) |
| `/api/v1/cis/vehicles` | GET | Список авто (VehicleFull + meta) |
| `/api/v1/cis/vehicle/{id}` | GET | Детальная карточка (full detail) |
| `/api/v1/cis/brands` | GET | Бренды `{dropLists:{brands:[...]}}` |
| `/api/v1/cis/models` | GET | Модели по brand |
| `/api/v1/cis/search` | GET/POST | Поиск |
| `/api/v1/cis/sync` | POST | Полная синхронизация из autocrm |

### Формат ответов

| Эндпоинт | Формат |
|----------|--------|
| `/vehicles` | `{items: [VehicleFull], totalCount, meta}` |
| `/vehicle/{id}` | `{meta: {meta: {title, description, h1, image, brand, price, level}, status, level, in_city}, id, type, entity, brand{code,name}, model{code,name}, price, status, images[], _tags[], _general[], general[], specifications[], options[], discounts[], recomended[], others[], ...}` |
| `/brands` | `{dropLists: {brands: [{code, name, vehicles, min, max, path}]}}` |
| `/filter` | существующие поля + `meta` + `dropLists.dealerships[]` (`code, name, url, brand_code, vehicles`; для used `brand_code` пустой) + `dropLists.mode[]` (`code, name`) |
| `/random` | `{items: [VehicleFull], totalCount, ranges}` |

### VehicleFull

```json
{
  "ext_id": 123, "brand_alias": "baic", "model_alias": "x55",
  "vin": "...", "name": "...", "link": "...", "image": "...",
  "price": 2500000, "min_price": 2400000,
  "brand": {"id":"1","ext_id":"1","code":"baic","name":"BAIC","ru_name":"..."},
  "model": {"id":"1","ext_id":"1","brand_id":"1","code":"x55","name":"X55","ru_name":"...","image":"..."},
  "status": {"id":1,"name":"В наличии"},
  "body": {"id":1,"code":"suv","name":"Кроссовер"},
  "engine": {"id":1,"code":"petrol","name":"Бензин"},
  "transmission": {"id":1,"code":"auto","name":"Автомат","meta":""},
  "drive": {"id":1,"code":"front","name":"Передний","meta":""},
  "discount": false,
  "dealership": {"id":1364,"name":"...","phone":"...","email":"...","address":"...","site":"...","phone_mask":""},
  "images": [{"id":"123","detail":"...","preview":"...","preview_large":"...","big":"...","thumb":"..."}],
  "_tags": [{"id":"4","name":"Выгодный кредит","icon":"..."}],
  "_general": ["2024 год", "1.5 л", "150 л.с.", "Автомат", "Передний", "SUV"],
  "equipment": ""
}
```

### Ключевые файлы

| Файл | Назначение |
|------|-----------|
| `cmd/api/main.go` | HTTP-сервер, токен-авторизация |
| `cmd/cron/main.go` | Крон (каждые 2 мин) |
| `internal/cis/handler.go` | Роуты и хендлеры; `_specifications` делится на 2 группы, `options` фильтрует пустые |
| `internal/cis/query.go` | Билдеры SQL (VehicleFilter, BuildVehicleQuery, CountVehicles, VehicleRow) |
| `internal/cis/convert.go` | rowToVehicleFull — конвертация VehicleRow → VehicleFull; fallback `x_N` → коды |
| `internal/cis/meta.go` | Генерация meta из `yapps_app_cis_seo` (DB-driven, 25+ плейсхолдеров, site fallback) |
| `internal/cis/service.go` | Init, saveVehicle, resolveComparison, SyncBrands/Models; `failedBrands` cache |
| `internal/cis/sync.go` | SyncNewVehicles, SyncUsedVehicles, FullSync; worker pool 10 горутин |
| `internal/cis/search.go` | Поиск |
| `internal/cis/models.go` | Модели данных + типы ответов (VehicleFull, BrandResp, etc.) |

### Сборка и запуск

```bash
cd /var/www/admin/data/www/apps.avatr-yugavto.ru/go
/usr/bin/go build -o bin/api cmd/api/main.go
/usr/bin/go build -o bin/cron cmd/cron/main.go
setsid ./bin/api &>/tmp/api_out.log &
nohup env API_ADDR=:8081 ./bin/api &>/dev/null &
```

Для `apps.yug-avto.ru` (порт 8080):
```bash
cd /var/www/admin/data/www/apps.yug-avto.ru/go
/usr/bin/go build -o bin/api cmd/api/main.go
nohup ./bin/api &>/dev/null &
```

Проверка:
```bash
curl -s "http://127.0.0.1:8080/api/v1/cis/filter?type=new&limit=1&token=..."
curl -s "http://127.0.0.1:8081/api/v1/cis/filter?type=new&limit=1&token=..."
```

## Компоненты Bitrix (htest)

### main.filter
- `result_modifier.php` — стартовая загрузка через Go API `/api/v1/cis/filter?type=new|used`
- `script.js` — `getCISCounts()` через POST `/api/main-filter/` (Go API), вызов `YAPP.MAIN_FILTER.getData()` через POST `/api/main-filter/`; `getData()` получает meta + brands за один запрос, `getCISCounts()` — только totalCount

### main.compilations
- `result_modifier.php` — начальная загрузка через Go API `/api/v1/cis/random`
- `script.js` — динамическая подгрузка через POST `/api/main-compilations/render/` → `YAApi.php` → `/api/v1/cis/random`
- `template.php` — рендер карточек

## YAApi.php — методы (очищены, суффикс `_2025` убран)

Константы в YApp.php: `GO_API_DOMAIN = 'apps.avatr-yugavto.ru'`

### Render (POST, возвращают HTML)
| Метод | Роут | Вызов Go |
|-------|------|----------|
| `apiRenderMainFilterSelect` | `/api/main-filter-select/` | — (форматирование HTML) |
| `apiRenderMainFilterLink` | `/api/main-filter-button/` | — (генерация ссылки) |
| `apiRenderMainFilterBrands` | `/api/main-filter-brands/` | — (HTML брендов) |
| `apiRenderMainDealershipView` | `/api/main-dealership-view/` | — (HTML дилеров) |
| `apiRenderMainCompilations` | `/api/main-compilations/` | `/api/v1/cis/random` |
| `apiRenderSearch` | `/api/search/` | — |

### JSON API (POST/GET, возвращают JSON)
| Метод | Роут | Вызов Go |
|-------|------|----------|
| `apiMainFilter` | `/api/main-filter/` | `/api/v1/cis/filter` |
| `apiGetBrands` | `/api/brands/` | — (Bitrix ORM) |
| `apiGetModels` | `/api/models/` | — (Bitrix ORM) |
| `apiGetOffers` | `/api/offers/` | — (Bitrix ORM) |
| `apiGetDealership` | `/api/dealership/` | — (Bitrix ORM) |
| `apiGetDealerships` | `/api/dealerships/` | — (Bitrix ORM) |
| `apiSendform` | `/api/send/` | — (Bitrix ORM) |
| `apiSendformNEW` | `/api/send_new/` | — (Bitrix ORM) |
| `apiGetCitiesByName` | `/api/cities_code/` | — (Bitrix ORM) |
| `apiMainCardsLinks` | `/api/main_cards_links/` | — |
| `apiStoriesReaction` | `/api/stories-reaction/` | — |

### api/index.php роутинг
- **Плоский switch** на `YAApi::Route()['entity']`
- Go API прокси: `/api/v1/cis/*` → forward на `https://apps.avatr-yugavto.ru` (curl)
- Старые underscore-роуты удалены, все роуты с hyphens

## Крон

- Интервал: ~2 мин (SkipIfStillRunning)
- Worker pool: 10 горутин
- SyncNewVehicles: очищает cron, загружает new, переключает таблицы
- SyncUsedVehicles: загружает used, удаляет проданные. Фильтр по дилершопу убран — API `/tradein/vehicles` не отдаёт `dealership` в списке, собираются все машины.
- Ежедневно в 06:00: синк брендов и моделей
- `failedBrands` cache: бренды, для которых `SyncModels` не удался (нет доступа в autocrm или модель не создалась), кешируются в `map[int]bool` на время жизни процесса. Повторные вызовы для этих брендов пропускаются.

## Файлы для копирования на прод

Список изменённых на htest файлов, которые нужно переносить вручную на bitrix (прод):
[htest/CHANGED_FILES.md](htest/CHANGED_FILES.md)
После копирования — очистить этот файл.

## Известные проблемы

- **SyncModels баг**: при сохранении модели `brand_id` может хранить ext_id автокрма вместо внутреннего DB id. Исправлено в коде и БД (253 модели), но старые записи в `yapps_app_cis_vehicles_two` могут ссылаться на модели с неверным brand_id.
- **Autocrm таймауты**: некоторые запросы к `autos.autocrm.ru` могут зависать. `failedBrands` cache частично решает проблему — недоступные бренды не дёргаются повторно.
- **FullSync** при вызове через API может падать с таймаутами autocrm (бранды 125, 2787 и др. недоступны).
- **API `/tradein/vehicles`**: список не отдаёт `dealership` (всегда nil), поэтому фильтр по дилершопу на стадии сбора списка невозможен. Дилершоп проверяется только в детальной карточке (`/vehicles/{id}`).
- **Used отфильтрованы по дилершопам**: в `SyncVehicleDetail` добавлен allowedUsedDealerships `[1364,1367,1370,1373,1489,1492,1499,1502,1533,1328]`. Машина 1314264 исключена. Если dealership == nil — пропускается.
- **Used в процессе**: первый импорт ~10283 trade-in машин. После toggle + ProcessImages used-машины появятся в каталоге.
- **Model 126 brand 1**: не создаётся после SyncModels (успешный sync, но модель отсутствует). Brand 1 добавлен в failedBrands после первой неудачи — остальные машины BAIC пропускаются.

## Brand Aliases (костыль для объединения брендов)

Некоторые бренды физически разные в БД (отдельные ID в autocrm), но на сайте должны показываться как один. Реализовано через `BrandAlias` в `service.go:28`. Работает только для новых авто (typeID=1) — used не объединяются.

### Как добавить новый alias

1. В `service.go` — две функции: `brandAlias` (метод Service) и `defaultBrandAlias` (пакетная). В обеих добавить `case`:

```go
case "code_основного_бренда":
    return BrandAlias{Codes: []string{"code_основного", "code_алиаса"}, DisplayName: "Основной и Алиас"}
```

2. В `meta.go` — логика в `buildCatalogMeta`, строка ~217: проверка `defaultBrandAlias(brandCode)` для level="brand". Если DisplayName отличается — подменяет brandName.

3. Больше ничего не нужно — `expandFilterBrands` в `handler.go` расширяет `f.Brand` для запросов, а `handleFilter` объединяет строки брендов в ответе при activeAlias.

### Уже работает
- **chery** → chery + tenet, display: "Chery и Tenet"
- **tank** → tank + wey, display: "Tank и Wey"
- **wey** → wey + tank, display: "Tank и Wey"

## Дилершопы с разделением по бренду

Некоторые ДЦ в autocrm имеют один ID на несколько брендов. В таблице `yapps_app_cis_dealerships` для таких случаев есть несколько строк с одинаковым `code` и разными `brand_id` + `name`.

### Как это работает в Go API

1. `getDealership(code, brandID)` — ищет `WHERE code = ? AND brand_id = ?`, fallback на `WHERE code = ?` (`handler.go:872`)
2. `rowToVehicleFull` передаёт `row.BrandID` в getDealership (`convert.go:167`)
3. `/filter` возвращает `dealerships[]` с группировкой по `d.code, d.name, b.code` через JOIN `d.brand_id = v.brand_id`

### Список объединённых ДЦ

| code | Названия | Бренды |
|------|----------|--------|
| 1227 | LADA / XCITE, Яблоновский | lada-vaz, xcite |
| 1304 | LADA / XCITE, Майкоп | lada-vaz, xcite |
| 1664 | CHERY / TENET, Майкоп | chery, tenet |
| 1725 | TANK / WEY / ORA, Яблоновский | tank, wey, ora |
| 1758 | GEELY / KNEWSTAR / NORDCROSS, Яблоновский | geely, knewstar, nordcross |
| 1761 | CHERY / TENET, Яблоновский | chery, tenet |
| 1849 | JAECOO / JELAND / OMODA, Яблоновский | jaecoo, jeland, omoda |
| 1909 | CHANGAN / DEEPAL, Яблоновский | changan, deepal |
| 1992 | LADA / XCITE, Новороссийск | lada-vaz, xcite |
| 2087 | GEELY / KNEWSTAR / NORDCROSS, Дзержинского | geely, knewstar, nordcross |

### Как добавить новый ДЦ

Ничего делать не нужно — если в `yapps_app_cis_dealerships` есть запись с нужным `code + brand_id`, `getDealership` подберёт правильное название автоматически.

## История (см. CHANGELOG.md)

- **25.06** — Nginx proxy: `map $host $api_backend` + `proxy_pass $api_backend;` (127.0.0.1, два порта). Запущены два Go API: avatr (:8081), yug (:8080). Фикс: `Discount`/`InStock`/`OnWay` в `/vehicles`. Фикс: `@file_get_contents` fallback в result_modifier.php, `??` защита в template.php.
- **24.06** — Фикс #18: Разделение ДЦ по бренду (getDealership с brand_id, filter.dealerships). Фикс #18.1: url ДЦ в ответе filter. Фикс #18.2: mode в ответе filter. Фикс #18.3: used ДЦ в filter — убрано brand_id условие (нет записей для used). Фикс #19: Brand alias tank↔wey. Фикс #20: Image quality PNG+cwebp. Фикс #21: Preview orientation — отключена EXIF-коррекция для PreviewSmall (autocrm-thumbnail уже повёрнут).
- **23.06** — Фикс #17: WebP во всех шаблонах, конвертация body fallback, очистка orphan-директорий, синк Volga
- **22.06** — Миграция `apps.yug-avto.ru` на yapps (шаги 1–6): rsync, Nginx + SSL, Go-крон, PHP-кроны
- **22.06** — Фикс #16: конвертация изображений в WebP (images.go, cwebp)
- **22.06** — Фикс #15: фильтрация used-машин по дилершопам (allowedUsedDealerships, service.go)
- **19.06** — Фикс #14: пустые src в vehicle-card (старый PHP API), `array_values(array_filter(...))` + body-fallback
- **19.06** — Фикс #13: meta-данные из БД (портирование PHP → Go API, meta.go)
- **19.06** — Фикс #12: `use_internal_images` не сбрасывается при toggle, ProcessImages не удаляет фото до успешной загрузки
- **17.06** — Фикс #11: _specifications 2 колонки, failedBrands cache (service.go), пустые options отфильтрованы
- **17.06** — Фикс #10: used-машины (dealership filter), заглушки b_N, пустые спецификации x_N
- **16.06** — Фикс #7: saveVehicle больше не перезаписывает изображения autocrm URL (service.go), ProcessImages управляет изображениями единолично, batchSize 500
- **16.06** — Очистка YAApi.php: дубли удалены, суффикс `_2025` убран
- **15.06** — Фикс #1-6: Go API доработки, синхронизация, контекст
