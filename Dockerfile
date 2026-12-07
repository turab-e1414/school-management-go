FROM golang:1.22-alpine AS build

WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /school-manager .

FROM alpine:3.20

WORKDIR /app
RUN mkdir -p /var/data
COPY --from=build /school-manager ./school-manager
COPY static ./static
COPY seed-data.json ./seed-data.json

ENV PORT=8080
ENV DATA_FILE=/var/data/data.json
ENV SEED_DATA_FILE=/app/seed-data.json
ENV APP_ENV=production
EXPOSE 8080

ENTRYPOINT ["/app/school-manager"]
