# 🚀 Сервис проверки интернет ссылок на доступность

-----

## 🛠️ Технологии

  * **Язык:** Go (Golang)
  * **Хранение данных:** Реализованно на json с помощью стандартной библиотеки `encoding/json` и `os` (для создания файлов).
  * **Логирование:** Стандартная библиотека `log`.
  * **Библиотека** `github.com/jung-kurt/gofpdf` для создания .pdf файла и `bytes` для отправки в response body
  * **Graceful Shutdown** 

-----

## 🌐 API Эндпойнты

  * **POST `/check-link`**: Проверка ссылок на доступность.
    * **Request**:
       *Body:* `{
          "links": ["google.com", "gogogogle.com"]
      }`
    * **Response**:
       *Body:* `{
        	"links": [
 		        {
 			        "url": "www.google.com",
 			        "status": "available"
 		        },
 		        {
 			        "url": "gogogogle.com",
 		      	  "status": "not available"
 		        }
 	        ],
 	        "links_num": 1
      }`
  * **GET `/get-link`**: Получение списка уже проверенных ссылок по номеру.
    * **Request**:
       *Body:* `{
          "links_list": [1, 2]
      }`
    * **Response**:
       *Body:*`.pdf` файл c отчетом о статусе интернет ресурсов.
-----

## ⚙️ Структура проекта
```
assets/fonts/                 # Текст для .pdf
  ├── DejaVuSans-Bold.ttf
  ├── DejaVuSans.ttf
  │
cmd/                          # Основной сервер
  ├── main.go
  │
data/                         # Хранилище
  ├── linkLists.json
  │
internal/                     # Основной код   
  ├── checker/                # Логика проверки ссылок
  │   └── checker.go
  │
  ├── handlers/               # HTTP Handlers
  │   └── handlers.go
  │
  ├── models/                 # Структуры
  │   └── models.go
  │
  ├── pdf/                    # Генерация .pdf
  │   └── pdf.go
  │
  ├── server/                 # Логика и запуск сервера
  │   └── server.go
  │
  └── storage/                # Хранилище на json(вместо бд)
      └── storage.go
```
