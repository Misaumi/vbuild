# ВышBuild: проверка сдач на сборку (Go)

## Запуск
Сервисы, gateway на http://localhost:8080
```
docker compose up --build
```
Тесты проверок
```
cd analysis && go test ./...
```
API показано в `postman_collection.json`, в запросе «Сдать работу» нужно выбрать zip-файл.

## Архитектура
```
storing/src            File Storing Service (:8081), хранит и отдаёт файлы
analysis/include       домен: Report, проверки Analyze, порт ReportRepository
analysis/src           File Analysis Service (:8082), HTTP, отчёты в памяти
gateway/src            API Gateway (:8080), единая точка входа и визуализация
docker-compose.yml     поднимает все три сервиса, наружу открыт только gateway
```
У каждого сервиса свой go.mod, свой Dockerfile и свои данные. Общей базы нет, сервисы общаются только по HTTP/JSON.

## Разделение ответственности
- Store: сохраняет файл на диск (`POST /files`) и отдаёт его по id (`GET /files/{id}`). Про студентов и задания ничего не знает
- Analyze: по file_id скачивает файл из Store, проверяет его, сохраняет build report и отдаёт отчёты (`POST /reports`, `GET /reports/{id}`, `GET /assignments/{id}/reports`)
- Gateway: принимает запросы клиента, синхронно вызывает Store и Analyze, сам ничего не хранит

## API gateway
```
POST /submissions                 сдать работу: form-data student, assignment, file
GET  /reports/{id}                отчёт по одной сдаче
GET  /assignments/{id}/reports    сводка по заданию: total, passed, failed и все отчёты
GET  /assignments/{id}/card       то же самое в виде HTML-карточек
GET  /files/{id}                  скачать сданный файл
```

## Сценарий сдачи
1. Клиент отправляет `POST /submissions` в Gateway
2. Gateway отправляет файл в Store `POST /files` и получает file_id
3. Gateway вызывает Analyze `POST /reports` с student, assignment, file_id
4. Analyze скачивает файл из Store `GET /files/{file_id}`
5. Analyze проверяет файл, сохраняет отчёт и возвращает его
6. Gateway возвращает отчёт клиенту

Сводка для преподавателя: Gateway → Analyze `GET /assignments/{id}/reports`.

## Если сервис недоступен
- Store упал: Gateway отвечает 503 «сервис хранения файлов недоступен», анализ не запускается
- Analyze упал: файл уже сохранён, Gateway отвечает 503 «сервис анализа недоступен, файл сохранён, но не проверен» и возвращает file_id
- Analyze не может достучаться до Store: Analyze отвечает 503, Gateway передаёт ответ клиенту
- Для запросов отчётов при падении Analyze тоже 503 с текстом ошибки

Проверить можно так: `docker compose stop analysis` и отправить работу.

## Алгоритм проверки
Код не компилируется, проверка эвристическая. Сдача успешна, если пройдены все пункты:
1. not_empty: файл не пустой
2. zip: файл открывается как zip-архив
3. sources: в архиве есть файлы с кодом (.go, .c, .cpp, .h, .cs, .java, .py, .js, .ts)
4. build_file: есть файл сборки (go.mod, Makefile, CMakeLists.txt, *.csproj, *.sln, pom.xml, build.gradle, package.json, requirements.txt)
5. entry_point: в коде есть точка входа (`func main(`, `int main(`, `static void Main`, `public static void main`, `__main__`)

Если файл пустой или не zip, дальше не проверяем. Такие правила отвечают на вопрос «похоже ли это на собираемый проект»: архив не пустой, в нём есть код, есть чем собирать и что запускать. Архив из одного README не пройдёт.# vbuild
