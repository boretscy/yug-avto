# Список изменённых файлов на htest (копируются на прод вручную)
# После копирования на прод — очистить этот файл (оставить только заголовок)

## 25.06.2026
- h.avatr-yugavto.ru/local/templates/yugavto.theme.2025/components/bitrix/news.list/main.filter/result_modifier.php
  - @file_get_contents + fallback [] при недоступности Go API
- h.avatr-yugavto.ru/local/templates/yugavto.theme.2025/components/bitrix/news.list/main.filter/template.php
  - ?? защита всех обращений к $arResult["FILTER"] (6 мест)
  - array_chunk(...)[0] ?? []
  - json_encode → stdClass вместо null
- h.avatr-yugavto.ru/cars/views/filter/brands.php
  - Фикс #22: ссылка на модель в ремодале — makeFilterUrl вместо $item['path']

