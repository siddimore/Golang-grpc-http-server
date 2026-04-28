# Go gRPC + REST Hybrid API with MongoDB

This project exposes the same User business logic through:

- REST API using Gin on `:8080`
- gRPC API on `:50051`
- MongoDB persistence

Architecture:

```text
REST handler ┐
              ├── UserService ─── UserRepository ─── MongoDB
gRPC server ┘
```

## Run locally

Start MongoDB:

```bash
docker run --name mongo -p 27017:27017 -d mongo:7
```

Run the app:

```bash
go mod tidy
go run ./cmd/server
```

## Run with Docker Compose

```bash
docker compose up --build
```

## REST examples

Create user:

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com"}'
```

List users:

```bash
curl http://localhost:8080/users
```

Get user:

```bash
curl http://localhost:8080/users/<id>
```

Replace user:

```bash
curl -X PUT http://localhost:8080/users/<id> \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","email":"alice.updated@example.com"}'
```

Delete user:

```bash
curl -X DELETE http://localhost:8080/users/<id> -i
```

## gRPC example

```bash
go run ./cmd/grpc-client -name Bob -email bob@example.com
```

## Notes

The `proto/user.proto` file is included for readability. The project also includes hand-written protobuf-compatible Go files under `proto/userpb` so it can run without requiring `protoc`.
