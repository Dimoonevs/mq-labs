FROM golang:1.22 as build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/app ./services/api-producer

FROM gcr.io/distroless/base-debian12
COPY --from=build /bin/app /app
EXPOSE 8080
ENTRYPOINT ["/app"]