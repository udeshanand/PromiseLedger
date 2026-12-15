FROM golang:1.26.12-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/promiseledger ./cmd/api

FROM python:3.13-slim-bookworm
WORKDIR /app
COPY requirements-production.txt ./requirements-production.txt
RUN python -m pip install --no-cache-dir --only-binary=:all: --require-hashes -r requirements-production.txt \
    && test -s /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/promiseledger /app/promiseledger
ENV APP_ENV=production APP_MODE=cloud PORT=10000 AI_PDF_PYTHON=/usr/local/bin/python3
# Render's mounted secret files are readable by group 1000.
RUN groupadd --gid 1000 render-secrets \
    && groupadd --gid 10001 promiseledger \
    && useradd --uid 10001 --gid promiseledger --groups render-secrets --no-create-home --no-log-init --shell /usr/sbin/nologin promiseledger
# Use the account's primary and supplementary groups.
USER promiseledger
EXPOSE 10000
ENTRYPOINT ["/app/promiseledger"]
