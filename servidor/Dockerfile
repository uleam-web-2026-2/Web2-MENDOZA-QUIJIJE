# API · imagen de dos etapas (semana 11), igual que la de pagos.
# 1. Compila con Go; 2. copia solo el binario a una imagen sin shell.
FROM golang:1.27 AS compilar
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -tags netgo -ldflags '-s -w' -o /api .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=compilar /api /api
ENV PORT=8080
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]
