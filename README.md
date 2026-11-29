# User Management API

RESTful API quản lý người dùng được xây dựng bằng Golang và Gin Framework. Dự án tập trung vào kiến trúc phân lớp, bảo mật, tối ưu hiệu năng, giám sát hệ thống và khả năng mở rộng theo chiều ngang (Horizontal Scaling).

## 1. Tính năng chính

- Quản lý người dùng: tạo, truy vấn, cập nhật, xóa mềm, khôi phục và xóa vĩnh viễn.
- Xác thực bằng API Key, JWT Access Token và Refresh Token.
- Quản lý vòng đời token và Token Blacklist.
- Quên mật khẩu và đặt lại mật khẩu qua email.
- Offset Pagination và Keyset Pagination.
- Redis Caching, Singleflight và Cache Invalidation.
- Xử lý tác vụ gửi email bất đồng bộ thông qua RabbitMQ.
- Rate Limiting, Request Tracing và Structured Logging.
- Load Balancing, Horizontal Scaling và System Monitoring.

## 2. Tech Stack

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-008ECF?style=for-the-badge&logo=gin&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?style=for-the-badge&logo=postgresql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-DC382D?style=for-the-badge&logo=redis&logoColor=white)
![RabbitMQ](https://img.shields.io/badge/RabbitMQ-FF6600?style=for-the-badge&logo=rabbitmq&logoColor=white)
![Nginx](https://img.shields.io/badge/Nginx-009639?style=for-the-badge&logo=nginx&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white)
![sqlc](https://img.shields.io/badge/sqlc-334155?style=for-the-badge)
![JWT](https://img.shields.io/badge/JWT-000000?style=for-the-badge&logo=jsonwebtokens&logoColor=white)
![Prometheus](https://img.shields.io/badge/Prometheus-E6522C?style=for-the-badge&logo=prometheus&logoColor=white)
![Grafana](https://img.shields.io/badge/Grafana-F46800?style=for-the-badge&logo=grafana&logoColor=white)
![k6](https://img.shields.io/badge/k6-7D64FF?style=for-the-badge&logo=k6&logoColor=white)

## 3. Kiến trúc hệ thống

### System Architecture

```mermaid
flowchart TD
    Client["Client / k6"] --> Nginx["Nginx Load Balancer"]

    subgraph Backend["Go / Gin API Replicas"]
        API1["API 1"]
        API2["API 2"]
        API3["API N"]
    end

    Nginx --> API1
    Nginx --> API2
    Nginx --> API3

    Backend --> DB[("PostgreSQL")]
    Backend --> Redis[("Redis")]
    Backend --> MQ["RabbitMQ"]

    MQ --> Worker["Background Worker"]
    Worker --> Email["Email Provider"]

    Backend -. Metrics .-> Prometheus
    Prometheus --> Grafana

    classDef proxy fill:#15803d,color:#fff,stroke:#15803d
    classDef api fill:#0369a1,color:#fff,stroke:#0369a1
    classDef db fill:#336791,color:#fff,stroke:#336791
    classDef cache fill:#b91c1c,color:#fff,stroke:#b91c1c
    classDef queue fill:#c2410c,color:#fff,stroke:#c2410c
    classDef monitor fill:#b45309,color:#fff,stroke:#b45309

    class Nginx proxy
    class API1,API2,API3,Worker api
    class DB db
    class Redis cache
    class MQ queue
    class Prometheus,Grafana monitor
```

Hệ thống hỗ trợ Horizontal Scaling thông qua Nginx
và nhiều API instance sử dụng chung PostgreSQL, Redis
và RabbitMQ. Các tác vụ gửi email được xử lý bất đồng
bộ thông qua Background Worker.

### Application Architecture

```mermaid
flowchart TD
    Request["HTTP Request"] --> Middleware

    Middleware["Middleware"] --> Handler
    Handler["Handler"] --> Service
    Service["Service"] --> Repository
    Repository["Repository"] --> DB[("PostgreSQL")]

    Service --> Redis[("Redis")]
    Service --> MQ["RabbitMQ"]

    classDef layer fill:#1d4ed8,color:#fff,stroke:#1d4ed8
    classDef db fill:#336791,color:#fff,stroke:#336791
    classDef cache fill:#b91c1c,color:#fff,stroke:#b91c1c
    classDef queue fill:#c2410c,color:#fff,stroke:#c2410c

    class Middleware,Handler,Service,Repository layer
    class DB db
    class Redis cache
    class MQ queue
```

Ứng dụng sử dụng kiến trúc phân lớp:

- **Middleware:** Authentication, Rate Limiting và Logging.
- **Handler:** Request Validation và HTTP Response.
- **Service:** Business Logic, Caching và Async Processing.
- **Repository:** Database Access với pgx và sqlc.

### Project Structure

```text
user-management-api/
├── cmd/          # API and Worker entry points
├── internal/     # Application and business logic
├── pgk/          # Shared packages
├── perf/         # Performance testing
├── system/       # Infrastructure configuration
├── Dockerfile.*
├── docker-compose.*.yml
├── Makefile
├── sqlc.yml
└── README.md
```

## 4. Hướng dẫn khởi chạy

### Yêu cầu

- Docker và Docker Compose.
- Go 1.27.1 nếu phát triển hoặc chạy ứng dụng trực tiếp.
- PowerShell nếu thực hiện automated benchmark.

### Cấu hình môi trường

```powershell
Copy-Item .env.example .env
Copy-Item .env.perf.example .env.perf
```

Cập nhật các biến môi trường, thông tin kết nối và khóa bảo mật trước khi sử dụng.

### Development Environment

```bash
docker compose -f docker-compose.dev.yml --env-file .env up -d --build
```

Môi trường Development hỗ trợ Hot Reload bằng Air và tự động thực hiện database migration.

### Production Environment

```bash
docker compose -f docker-compose.prod.yml --env-file .env up -d --build
```

### Performance Environment

```bash
docker compose -f docker-compose.perf.yml --env-file .env.perf up -d --build --scale api=1
```

Chỉ nên chạy một môi trường tại một thời điểm để tránh xung đột cổng, tên Compose project và tài nguyên.

### Service Addresses

| Service | Address |
|---|---|
| API (Development / Performance) | <http://localhost:8080> |
| Grafana (Development) | <http://localhost:3000> |
| Grafana (Performance) | <http://localhost:3001> |
| Prometheus (Performance) | <http://localhost:9090> |
| RabbitMQ Management | <http://localhost:15672> |

### Kiểm tra mã nguồn

```bash
go build ./...
go test ./...
go vet ./...
```

Sinh lại database code bằng sqlc:

```bash
sqlc generate -f sqlc.yml
```

## 5. API Endpoints

Base path: `/api/v1`

### Authentication

| Method | Endpoint | Description |
|---|---|---|
| POST | `/auth/login` | Đăng nhập |
| POST | `/auth/logout` | Đăng xuất |
| POST | `/auth/refresh` | Làm mới token |
| POST | `/auth/forgot-password` | Yêu cầu đặt lại mật khẩu |
| POST | `/auth/reset-password` | Đặt lại mật khẩu |

### User Management

| Method | Endpoint | Description |
|---|---|---|
| GET | `/users` | Danh sách người dùng – Keyset V2 |
| POST | `/users` | Tạo người dùng |
| GET | `/users/:uuid` | Truy vấn người dùng |
| PUT | `/users/:uuid` | Cập nhật người dùng |
| DELETE | `/users/:uuid` | Xóa mềm |
| GET | `/users/soft-deleted` | Danh sách đã xóa mềm |
| PUT | `/users/:uuid/restore` | Khôi phục người dùng |
| DELETE | `/users/:uuid/trash` | Xóa vĩnh viễn |
| GET | `/users/keyset` | Keyset Pagination V1 |
| GET | `/users/keyset-v2` | Keyset Pagination V2 |
| GET | `/users/bench-offset` | Offset Pagination – Performance only |

Các API yêu cầu header `X-Api-Key`. Các endpoint quản lý người dùng yêu cầu thêm JWT Access Token.

```http
GET /api/v1/users?limit=15&order_by=user_created_at&sort=desc
X-Api-Key: <API_KEY>
Authorization: Bearer <ACCESS_TOKEN>
```

## 6. Performance Optimization

### Các kỹ thuật tối ưu

| Optimization | Mục đích |
|---|---|
| Keyset Pagination | Hạn chế chi phí OFFSET khi truy vấn các trang sâu |
| Redis Caching | Giảm truy vấn database lặp lại đối với Offset Pagination |
| Singleflight | Hạn chế các truy vấn COUNT trùng lặp đồng thời |
| Connection Pooling | Tái sử dụng kết nối PostgreSQL và Redis |
| JWT Single Parsing | Loại bỏ quá trình parse JWT dư thừa |
| Cache Invalidation | Tối ưu thao tác SCAN và DEL |
| Structured Logging | Hạn chế logging không cần thiết và bảo vệ dữ liệu nhạy cảm |
| Asynchronous Processing | Tách tác vụ gửi email khỏi HTTP request |
| Horizontal Scaling | Phân phối tải giữa nhiều API instance |

### 6.1. JWT Microbenchmark

So sánh hai phương pháp xử lý JWT: Double Parsing và Single Parsing.

Kết quả trung vị của 5 lần benchmark:

| Metric | Double Parsing | Single Parsing | Reduction |
|---|---:|---:|---:|
| Execution Time | 14,036 ns/op | 9,726 ns/op | 30.71% |
| Allocated Memory | 7,942 B/op | 4,777 B/op | 39.85% |
| Memory Allocations | 93 allocs/op | 50 allocs/op | 46.24% |

```powershell
go test ./pgk/auth -run '^$' -bench '^BenchmarkJWT' -benchmem -benchtime=2s -count=5
```

Benchmark chỉ đo quá trình xử lý JWT, không bao gồm HTTP, Redis và PostgreSQL.

### 6.2. Horizontal Scaling Benchmark

**Benchmark Configuration**

| Parameter | Value |
|---|---|
| Testing Tool | k6 |
| API Replicas | 1, 2, 3 |
| Target Rates | 500, 1000, 1500 iterations/s |
| Ramp-up | 30 seconds |
| Steady Load | 150 seconds |
| Repetitions | 3 |
| Total Runs | 27 |

Workload bao gồm:

- 50% First-page Reads.
- 30% User Lookup by UUID.
- 20% Random Keyset Cursor Reads.

**Benchmark Results**

Kết quả trung vị của ba lần chạy trên mỗi cấu hình:

| Replicas | Target Rate | Actual RPS | Avg (ms) | p95 (ms) | p99 (ms) | Passed |
|---:|---:|---:|---:|---:|---:|---:|
| 1 | 500 | 459.06 | 1.36 | 2.53 | 3.57 | 3/3 |
| 1 | 1000 | 895.89 | 42.90 | 97.02 | 513.13 | 1/3 |
| 1 | 1500 | 1375.50 | 1.67 | 2.90 | 5.98 | 2/3 |
| 2 | 500 | 459.06 | 1.25 | 2.25 | 3.25 | 3/3 |
| 2 | 1000 | 917.25 | 1.45 | 2.55 | 4.19 | 2/3 |
| 2 | 1500 | 1375.49 | 2.12 | 2.92 | 7.05 | 2/3 |
| 3 | 500 | 459.05 | 1.28 | 2.38 | 3.47 | 3/3 |
| 3 | 1000 | 917.25 | 2.04 | 3.26 | 5.40 | 3/3 |
| 3 | 1500 | 1375.19 | 3.69 | 4.77 | 16.74 | 2/3 |

**Overall Results**

| Metric | Result |
|---|---:|
| Total Benchmark Runs | 27 |
| Passed Benchmarks | 21/27 |
| Peak Observed Throughput | 1,375.56 RPS |
| Lowest Observed p95 | 2.02 ms |
| Final Round Error Rate | 0% |
| Final Round Dropped Iterations | 0 |
| Final Round Checks | 100% |

**Performance Analysis**

- Hệ thống đáp ứng mức tải mục tiêu 1500 iterations/s trong các lượt benchmark thành công.
- Hai API replica có độ trễ trung vị thấp hơn tại mức tải 500 và 1000 iterations/s.
- Ba API replica có tỷ lệ đạt threshold cao nhất, với 8/9 lượt thành công.
- JWT Single Parsing giảm thời gian xử lý khoảng 30.71% và số lần cấp phát bộ nhớ khoảng 46.24% trong microbenchmark.
- Kết quả chưa chứng minh khả năng mở rộng tuyến tính do các API instance sử dụng chung database, cache và tài nguyên máy.

Actual RPS được tính trên toàn bộ thời gian benchmark, bao gồm giai đoạn ramp-up. Một phép đo tại cấu hình 1 replica và target rate 1000 có throughput bất thường; số liệu vẫn được giữ lại trong quá trình tổng hợp.

### 6.3. Chạy Automated Benchmark

Trước khi chạy, cần chuẩn bị dữ liệu người dùng, tài khoản benchmark hợp lệ và hai file dataset:

- `perf/k6/uuids.json`
- `perf/k6/cursors.json`

Các thông tin tài khoản benchmark được cấu hình trong `.env.perf`.

Khởi động Performance Environment và thực hiện benchmark:

```powershell
.\perf\run-benchmark.ps1 -Replicas 1,2,3 -Rates 500,1000,1500
```

Script tự động thay đổi số lượng API replica, chạy chín cấu hình benchmark, xuất kết quả và khôi phục hệ thống về một replica.

Kết quả được lưu tại:

```text
perf/results/<timestamp>/
├── *.json
├── *.log
└── summary.csv
```

---

Kết quả hiệu năng được đo trong môi trường local sử dụng Docker Compose và mang tính thực nghiệm, không đại diện cho giới hạn xử lý tối đa trong môi trường Production.