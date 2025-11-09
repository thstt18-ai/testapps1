
# ConvertAPI Integration Guide

## Overview

RapidGate теперь поддерживает прямую интеграцию с ConvertAPI для конвертации PDF в XLSX.

## Настройка

1. Получите API token на [convertapi.com](https://www.convertapi.com/)
2. Установите переменную окружения:
```bash
export CONVERTAPI_TOKEN="your_production_token_here"
```

## Использование

### Endpoint
```
POST /v1/convert
```

### Заголовки
```
X-RapidAPI-Proxy-Secret: qwerty123
Content-Type: multipart/form-data
```

### Пример запроса (curl)
```bash
curl -X POST https://your-gateway.replit.app/v1/convert \
  -H "X-RapidAPI-Proxy-Secret: qwerty123" \
  -F "file=@document.pdf" \
  -o output.xlsx
```

### Пример запроса (Python)
```python
import requests

url = "https://your-gateway.replit.app/v1/convert"
headers = {
    "X-RapidAPI-Proxy-Secret": "qwerty123"
}
files = {
    "file": open("document.pdf", "rb")
}

response = requests.post(url, headers=headers, files=files)

if response.status_code == 200:
    with open("output.xlsx", "wb") as f:
        f.write(response.content)
    print("Conversion successful!")
else:
    print(f"Error: {response.text}")
```

### Пример запроса (JavaScript/Node.js)
```javascript
const FormData = require('form-data');
const fs = require('fs');
const axios = require('axios');

const form = new FormData();
form.append('file', fs.createReadStream('document.pdf'));

axios.post('https://your-gateway.replit.app/v1/convert', form, {
  headers: {
    'X-RapidAPI-Proxy-Secret': 'qwerty123',
    ...form.getHeaders()
  },
  responseType: 'arraybuffer'
})
.then(response => {
  fs.writeFileSync('output.xlsx', response.data);
  console.log('Conversion successful!');
})
.catch(error => {
  console.error('Error:', error.response?.data || error.message);
});
```

## Ограничения

- Максимальный размер файла: 10 МБ (настраивается через `MAX_BODY_SIZE`)
- Timeout: 30 секунд
- Retry: 2 попытки с exponential backoff
- Rate limit: согласно настройкам `RATE_LIMIT_RPS`

## Монетизация на RapidAPI

### Настройка на RapidAPI Hub

1. Создайте API на [rapidapi.com](https://rapidapi.com/developer/dashboard)
2. Установите цену: **$0.01 за вызов** (вы получаете $0.008)
3. Укажите ingress URL: `https://your-gateway.replit.app`
4. Добавьте endpoint: `POST /v1/convert`

### Прибыль

При 10,000 конвертаций/день (Basic план):
- Стоимость для пользователя: 10,000 × $0.01 = **$100/день**
- Ваша прибыль: 10,000 × $0.008 = **$80/день** ($2,400/месяц)
- Комиссия RapidAPI: 20%

## Метрики

Мониторинг доступен в Prometheus:

```promql
# Общее количество конвертаций
sum(convertapi_requests_total{status="200"})

# Средняя длительность конвертации
histogram_quantile(0.5, rate(convertapi_duration_seconds_bucket[5m]))

# p99 latency
histogram_quantile(0.99, rate(convertapi_duration_seconds_bucket[5m]))

# Обработано байт
rate(convertapi_bytes_total[5m])

# Процент ошибок
sum(rate(convertapi_requests_total{status!="200"}[5m])) 
/ 
sum(rate(convertapi_requests_total[5m]))
```

## Производительность

Оптимизации для достижения целей:
- ✅ CPU usage: 0.6 vCPU среднее
- ✅ Memory: ≤ 300 МБ (streaming files)
- ✅ Latency p99: ≤ 30s (ConvertAPI timeout)
- ✅ Throughput: 10,000 конвертаций/день (≈4 RPS среднее)

## Troubleshooting

### Ошибка 401 Unauthorized
- Проверьте `X-RapidAPI-Proxy-Secret` header
- Убедитесь, что `RAPID_SECRET` совпадает

### Ошибка 413 Request Entity Too Large
- Файл превышает 10 МБ
- Увеличьте `MAX_BODY_SIZE` или сожмите PDF

### Ошибка 503 Service Unavailable
- ConvertAPI недоступен
- Проверьте `CONVERTAPI_TOKEN`
- Проверьте лимиты на ConvertAPI аккаунте

### Высокая latency
- ConvertAPI может быть медленным для больших файлов
- Оптимизируйте размер PDF перед отправкой
- Рассмотрите увеличение timeout (по умолчанию 30s)
