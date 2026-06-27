# Changelog

## 23.06.2026
- Реализовано автоматическое определение поворота фото через YOLOv8n ONNX
- Добавлен пакет `internal/orientation/` с детекцией поворота (0°/90°/180°/270°)
- Интеграция в `downloadResizeSave` для автоисправления повёрнутых изображений
- ONNX Runtime установлен на сервере (v1.22.0)
- Модель `yolov8n.onnx` размещена в `/go/`

## Context
- API работает с ориентацией в фоне (PID 3252912)
- Cron обрабатывает изображения (PID 3253027)
- 10 тестовых машин помечены `update_images=1`
- Ожидается обработка в ближайшем цикле ProcessImages

## 25.06.2026
- **Nginx proxy**: переписана маршрутизация Go API через два порта
  - `map $host $api_backend` в `/etc/nginx/conf.d/api_backend_map.conf` — роутинг по домену
  - `proxy_pass $api_backend;` (без URI) в `/etc/nginx/fastpanel2-includes/api-goproxy.conf`
  - `localhost` → `127.0.0.1` — фикс "no resolver defined"
  - avatr → `:8081`, yug → `:8080`, default → `:8080`
- Запущены два независимых Go API: avatr (test, :8081) и yug (prod, :8080)
- Убиты старые API-процессы (PID 3612403, 3613491)
- Все эндпоинты работают через `apps.avatr-yugavto.ru`
- **Фикс sort.php**: Go API `/vehicles` теперь возвращает top-level `Discount`, `InStock`, `OnWay` (boolean, нужны для отображения чипов фильтрации Выгода/В наличии/В пути)
- **Фикс result_modifier.php**: `@file_get_contents` + fallback `[]` при недоступности Go API (предотвращает `array_chunk()` error)
- **Фикс template.php**: `??` защита всех 7 обращений к `$arResult['FILTER']`, `array_chunk(...)[0] ?? []`, `json_encode` → `stdClass`

## 24.06.2026
- **Фикс #18**: Разделение отображения объединённых ДЦ по брендам
  - `getDealership(id, brandID)` — поиск названия ДЦ по `code + brand_id` (handler.go)
  - `/filter` теперь возвращает `dealerships` в `dropLists` с группировкой по брендам
  - Удалён мёртвый `expandFilterDealerships`
- **Фикс #18.1**: `/filter` возвращает `url` для каждого ДЦ (нужно для ссылок в фильтре)
- **Фикс #18.2**: `/filter` возвращает `dropLists.mode` — переключение new/used
- **Фикс #18.3**: `/filter` — для used ДЦ убрано условие `d.brand_id = v.brand_id` (нет записей для used в dealerships), группировка только по code
- **Фикс #19**: Brand alias tank ↔ wey (service.go, meta.go)
- **Фикс #20**: Image quality — PNG вместо JPEG, WebP quality 95 (images.go)
- **Фикс #21**: Превью больше не применяет EXIF-коррекцию (PreviewSmall от autocrm — уже готовый thumbnail, повторный поворот переворачивал)