# Pagos · imagen de dos etapas, como la de la API (semana 11).
# 1. Compila con Go; 2. copia solo el binario a una imagen sin shell.
FROM golang:1.27 AS compilar
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -tags netgo -ldflags '-s -w' -o /pagos .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=compilar /pagos /pagos
ENV PORT=8091
EXPOSE 8091
USER nonroot:nonroot
ENTRYPOINT ["/pagos"]
