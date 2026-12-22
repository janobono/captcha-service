# captcha-service

Captcha service written in Golang. It offers the same operations over REST and gRPC and keeps its signing keys in PostgreSQL.

![example](./img.png)

- [openapi contract](./openapi/captcha-service.yaml)
- [proto contract](./proto/captcha/captcha.proto)
- [License](./LICENSE)

## build

```bash
./build.sh
```

or

```bash
docker build -t captcha-service:latest .
```

## run

Build the image first, then start the service together with PostgreSQL:

```bash
docker compose up
```

The compose file publishes only the PostgreSQL port (5432). To reach the service from your machine, add a `ports` entry
for `8080` (HTTP) and `50052` (gRPC). It also sets `CAPTCHA_TEST_CAPTCHA`, so every captcha has the same answer; remove it
outside development.

## stop

```bash
docker compose down
```

## api

| REST (under `CONTEXT_PATH`) | gRPC (`captcha.CaptchaService`) | Description                                |
|:----------------------------|:--------------------------------|:-------------------------------------------|
| `GET /captcha/generate`     | `Create`                        | Returns a captcha image and a signed token |
| `POST /captcha/validate`    | `Validate`                      | Checks the text against the token          |
| `GET /livez`                | -                               | Liveness probe                             |
| `GET /readyz`               | -                               | Readiness probe                            |

The image is a PNG encoded as a data URL. A successful validation returns an empty response.

Errors carry a code, in the `code` field over REST and in the `ErrorInfo` reason over gRPC:

| Code            | REST | gRPC              | Meaning                                               |
|:----------------|:-----|:------------------|:------------------------------------------------------|
| INVALID_BODY    | 400  | -                 | The body is not valid JSON for the endpoint           |
| INVALID_FIELD   | 400  | `InvalidArgument` | The text or token is blank                            |
| INVALID_CAPTCHA | 400  | `InvalidArgument` | The text is wrong, or the token is invalid or expired |
| UNKNOWN         | 500  | `Internal`        | Unexpected server error                               |

## make

If you have `make`, `Go` and `protoc` ([How to install the protocol buffer compiler](https://protobuf.dev/installation/)) installed, you can use these prepared targets:

- `tools` - to install the code generators
- `clean` - to delete all generated sources and binaries
- `generate-openapi` - generate source files from openapi (http) into `generated/openapi`
- `generate-proto` - generate source files from proto (gRPC) into `generated/proto`
- `generate-sqlc` - generate source files from SQL queries into `generated/sqlc`
- `generate` - to generate all sources
- `build` - default target will call generate and build everything
- `fmt` - format code
- `test` - run tests; needs a running Docker, which provides a temporary PostgreSQL
- `vet` - check code with vet

## local run

To start the service locally, follow these steps:

1. **Start PostgreSQL**

   ```bash
   docker compose -f infra.yaml up -d
   ```

2. **Create `.env.local`** in the project root (or set the variables in your system):

   ```dotenv
   PROD=false
   GRPC_ADDRESS=:50052
   HTTP_ADDRESS=:8080
   CONTEXT_PATH=/api

   CAPTCHA_CHARACTERS=abcdefghijklmnopqrstuvwxyz0123456789
   CAPTCHA_TEXT_LENGTH=8
   CAPTCHA_IMAGE_WIDTH=200
   CAPTCHA_IMAGE_HEIGHT=70
   CAPTCHA_NOISE_LINES=8
   CAPTCHA_FONT=./font/RobotoMonoNerdFont-Regular.ttf
   CAPTCHA_FONT_SIZE=32

   CORS_ALLOWED_ORIGINS=http://localhost:5173
   CORS_ALLOWED_METHODS=GET,POST,PUT,PATCH,DELETE
   CORS_ALLOWED_HEADERS=Origin,Content-Type,Accept,Authorization
   CORS_EXPOSED_HEADERS=Content-length
   CORS_ALLOW_CREDENTIALS=true
   CORS_MAX_AGE=12

   DB_URL=localhost:5432/app
   DB_USER=app
   DB_PASSWORD=app
   DB_MAX_CONNECTIONS=5
   DB_MIN_CONNECTIONS=2
   DB_MIGRATIONS_URL=file://migrations

   SECURITY_TOKEN_ISSUER=captcha
   SECURITY_TOKEN_EXPIRES_IN=30
   SECURITY_TOKEN_JWK_EXPIRES_IN=720
   ```

3. **Build and start the service** from the project root. Database migrations run at startup.

   ```bash
   make build
   ./bin/captcha-service
   ```

## environment variables

All variables are required unless marked optional.

| Name                          | Example                                     | Description                                                     |
|:------------------------------|:--------------------------------------------|:----------------------------------------------------------------|
| PROD                          | false                                       | Production mode flag - log level is switched from debug to info |
| GRPC_ADDRESS                  | :50052                                      | Service gRPC port                                               |
| HTTP_ADDRESS                  | :8080                                       | Service HTTP port                                               |
| CONTEXT_PATH                  | /api                                        | REST API context path                                           |
|                               |                                             |                                                                 |
| CAPTCHA_CHARACTERS            | abcdefghijklmnopqrstuvwxyz0123456789        | Characters used in captchas                                     |
| CAPTCHA_TEXT_LENGTH           | 8                                           | Captcha text length                                             |
| CAPTCHA_IMAGE_WIDTH           | 200                                         | Captcha image width                                             |
| CAPTCHA_IMAGE_HEIGHT          | 70                                          | Captcha image height                                            |
| CAPTCHA_NOISE_LINES           | 8                                           | Number of noise lines in the captcha                            |
| CAPTCHA_FONT                  | ./font/RobotoMonoNerdFont-Regular.ttf       | Font path used for captcha generation                           |
| CAPTCHA_FONT_SIZE             | 32                                          | Font size for captcha                                           |
| CAPTCHA_TEST_CAPTCHA          | 1234abcd                                    | Optional. Fixed text for every captcha, for testing only        |
|                               |                                             |                                                                 |
| CORS_ALLOWED_ORIGINS          | http://localhost:5173,http://localhost:3000 | Allowed origins for CORS                                        |
| CORS_ALLOWED_METHODS          | GET,POST,PUT,PATCH,DELETE                   | Allowed HTTP methods                                            |
| CORS_ALLOWED_HEADERS          | Origin,Content-Type,Accept,Authorization    | Allowed HTTP headers                                            |
| CORS_EXPOSED_HEADERS          | Content-length                              | Exposed headers in CORS                                         |
| CORS_ALLOW_CREDENTIALS        | true                                        | Whether credentials are allowed in CORS                         |
| CORS_MAX_AGE                  | 12                                          | Max age (in hours) for CORS preflight response caching          |
|                               |                                             |                                                                 |
| DB_URL                        | localhost:5432/app                          | PostgreSQL host, port and database                              |
| DB_USER                       | app                                         | Database user                                                   |
| DB_PASSWORD                   | app                                         | Database password                                               |
| DB_MAX_CONNECTIONS            | 5                                           | Maximum connections in the pool                                 |
| DB_MIN_CONNECTIONS            | 2                                           | Minimum connections in the pool                                 |
| DB_MIGRATIONS_URL             | file://migrations                           | Location of the database migrations                             |
|                               |                                             |                                                                 |
| SECURITY_TOKEN_ISSUER         | captcha                                     | Token issuer                                                    |
| SECURITY_TOKEN_EXPIRES_IN     | 30                                          | Token expiration time in minutes                                |
| SECURITY_TOKEN_JWK_EXPIRES_IN | 720                                         | Signing key expiration time in minutes                          |
