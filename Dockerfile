# Собираем в большом образе с Go, а запускаем в маленьком, где только бинарник.
FROM golang:1.26-alpine AS build
WORKDIR /src

# Зависимости отдельным слоем: пока go.mod не менялся, Docker берёт их из кэша.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /tracker ./cmd/tracker
RUN mkdir /data

# В этом образе нет даже shell, зато есть часовые пояса и сертификаты.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /tracker /tracker
# сервис работает не от root, поэтому папку для базы отдаём ему явно
COPY --from=build --chown=nonroot:nonroot /data /data

ENV NOTES_DIR=/notes DB_PATH=/data/tracker.db HTTP_ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["/tracker"]
