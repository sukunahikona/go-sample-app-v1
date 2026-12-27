# ベースイメージは Amazon ECR Public から取得する（Docker Hub の pull 制限を避ける）。

# CSS のビルド。Node.js はこの段だけで使い、最終イメージには入らない。
FROM public.ecr.aws/docker/library/node:26-alpine AS css
WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY assets ./assets
COPY views ./views
RUN npm run build:css

FROM public.ecr.aws/docker/library/golang:1.24-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/server .

FROM public.ecr.aws/docker/library/alpine:3.20
WORKDIR /app

# RDS のサーバー証明書を検証するための CA（DB_SSLMODE=verify-full で使う）。
ADD --chmod=0644 https://truststore.pki.rds.amazonaws.com/global/global-bundle.pem /etc/ssl/certs/rds-global-bundle.pem

COPY --from=builder /app/bin/server ./server
COPY conf ./conf
COPY views ./views
COPY static ./static
COPY --from=css /app/static/css/app.css ./static/css/app.css

ENV PORT=8080
ENV DB_SSLROOTCERT=/etc/ssl/certs/rds-global-bundle.pem
EXPOSE 8080

USER nobody
ENTRYPOINT ["./server"]
