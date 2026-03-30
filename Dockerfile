FROM golang:1.22-alpine AS build

WORKDIR /src

COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/clawhook ./cmd/clawhook

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=build /out/clawhook /app/clawhook

EXPOSE 4187

ENTRYPOINT ["/app/clawhook"]
