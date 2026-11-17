# Лабораторная работа #5

![GitHub Classroom Workflow](../../workflows/GitHub%20Classroom%20Workflow/badge.svg?branch=master)

## OAuth2 Authorization

### Формулировка

На базе [Лабораторной работы #4](https://github.com/bmstu-rsoi/lab2-template) реализовать OAuth2 token-based
авторизацию.

* Для авторизации использовать OpenID Connect, в роли Identity Provider использовать стороннее решение.
* На Identity Provider настроить
  использование [Resource Owner Password flow](https://auth0.com/docs/authorization/flows/resource-owner-password-flow)
  (в одном запросе передается `clientId`, `clientSecret`, `username`, `password`).
* Все методы `/api/**` (кроме `/api/v1/authorize` и `/api/v1/callback`) на всех сервисах закрыть token-based
  авторизацией.
* В качестве токена использовать [JWT](https://jwt.io/introduction), для валидации токена
  использовать [JWKs](https://auth0.com/docs/security/tokens/json-web-tokens/json-web-key-sets), _запрос к Identity
  Provider делать не нужно_.
* JWT токен пробрасывать между сервисами, при получении запроса валидацию токена так же реализовать через JWKs.
* Убрать заголовок `X-User-Name` и получать пользователя из JWT-токена.
* Если авторизация некорректная (отсутствие токена, ошибка валидации JWT токена, закончилось время жизни токена
  (поле `exp` в payload)), то отдавать 401 ошибку.
* В `scope` достаточно указывать `openid profile email`.

### Требования

1. Для автоматических прогонов тестов в файле [autograding.json](.github/classroom/autograding.json)
   и [classroom.yml](.github/workflows/classroom.yml) заменить `<variant>` на ваш вариант.
1. Код хранить на Github, для сборки использовать Github Actions.
1. Каждый сервис должен быть завернут в docker.
1. В classroom.yml дописать шаги на сборку, прогон unit-тестов.

### Пояснения

1. В роли Identity Provider можно использовать любое решение, вот несколько рабочих вариантов:
    1. [Okta](https://developer.okta.com/docs/guides/)
    2. [Auth0](https://auth0.com/developers)
2. Для получения metadata для OpenID Connect можно
   использовать [Well-Known URI](https://auth0.com/docs/security/tokens/json-web-tokens/locate-json-web-key-sets):
   `https://[base-server-url]/.well-known/openid-configuration`.
3. Из Well-Known metadata можно получить Issuer URI и JWKs URI.
4. Для реализации OAuth2 можно использовать сторонние библиотеки.

### Запуск сервисов с проверкой JWT

Перед запуском передать всем четырём сервисам одну и ту же конфигурацию.

| Переменная | Значение |
| --- | --- |
| `OIDC_ISSUER` | Точное значение `issuer` из OIDC-метаданных, включая завершающий `/` |
| `OIDC_AUDIENCE` | Identifier API из Auth0 |
| `OIDC_JWKS` | JSON, полученный по `jwks_uri` из метаданных |

Пример запуска с Docker Compose из PowerShell. Для `$auth0Url` и `$env:OIDC_AUDIENCE` подставить свои значения.

```powershell
$auth0Url = 'https://<Domain>'
$oidc = Invoke-RestMethod "$auth0Url/.well-known/openid-configuration"
$env:OIDC_ISSUER = $oidc.issuer
$env:OIDC_AUDIENCE = 'https://rsoi-lab5.example'
$env:OIDC_JWKS = (Invoke-WebRequest $oidc.jwks_uri).Content
docker compose up --build --wait
```

В Kubernetes передать имя ConfigMap с этими переменными через `oidcConfigMap` для каждого релиза.
После ротации ключей подписи обновить JWKS и перезапустить сервисы, чтобы они прочитали новые ключи.

`GET /manage/health` отвечает без токена. Запрос `GET /api/v1/cars` без Bearer-токена должен вернуть `401`,
а с действующим пользовательским `access_token` — `200`. Для полного прогона использовать коллекцию `v3`
с `serviceUrl=http://localhost:8080`. Владелец новых аренд хранится в поле `username` как `sub` из токена.
При переносе данных ЛР4 потребуется сопоставить старые имена владельцев с их идентификаторами Auth0.

### Прием задания

1. При получении задания у вас создается fork этого репозитория для вашего пользователя.
2. После того как все тесты успешно завершатся, в Github Classroom на Dashboard будет отмечено успешное выполнение
   тестов.

### Варианты заданий

Распределение вариантов заданий аналогично [ЛР #2](https://github.com/bmstu-rsoi/lab2-template).