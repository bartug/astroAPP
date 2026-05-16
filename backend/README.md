# Stellara Backend

Go (Chi) REST API + Worker servisi. PostgreSQL, Redis, Kafka, Swiss Ephemeris, AI.

## Gereksinimler

| Arac | Versiyon | Not |
|------|----------|-----|
| Go | 1.22+ | CGO gerekli (Swiss Ephemeris) |
| Docker & Docker Compose | Son surum | PostgreSQL, Redis, Kafka icin |
| golang-migrate | v4 | DB migration'lari icin |

## Hizli Baslangic

### 1. Servisleri baslat (PostgreSQL + Redis + Kafka)

```bash
cd backend
docker compose up -d postgres redis kafka
```

Servislerin hazir oldugunu kontrol et:
```bash
docker compose ps
```

### 2. Ortam degiskenlerini ayarla

```bash
cp .env.example .env
# .env dosyasini duzenle
```

Minimum `.env` dosyasi:
```env
# Zorunlu
DB_PASSWORD=stellara_dev_2024
JWT_SECRET=super-secret-dev-key-change-in-production

# Varsayilan degerler (degistirmene gerek yok)
PORT=8080
ENV=development
DB_HOST=localhost
DB_PORT=5432
DB_NAME=stellara
DB_USER=stellara
DB_SSL_MODE=disable
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=stellara_redis_dev
KAFKA_BROKERS=localhost:9092

# Opsiyonel (ozellik bazli)
GOOGLE_CLIENT_ID=                    # Google OAuth icin
APPLE_TEAM_ID=                       # Apple Sign-In icin
APPLE_KEY_ID=
APPLE_PRIVATE_KEY_PATH=
ANTHROPIC_API_KEY=                   # AI burc uretimi icin
OPENAI_API_KEY=
FCM_CREDENTIALS_PATH=               # Push bildirimler icin
EPHEMERIS_DATA_PATH=./data/ephemeris # Swiss Ephemeris veri dosyalari
ENCRYPTION_KEY=                      # 32-byte hex, PII sifreleme (AES-256-GCM)

# IAP (uygulama ici satin alma)
APPLE_IAP_SHARED_SECRET=
APPLE_IAP_ISSUER_ID=
APPLE_IAP_KEY_ID=
APPLE_IAP_PRIVATE_KEY_PATH=
GOOGLE_PLAY_CREDENTIALS_PATH=
```

### 3. Veritabani migration'larini calistir

```bash
# golang-migrate yukle (bir kere)
brew install golang-migrate

# Migration'lari uygula
migrate -path ./migrations \
  -database "postgres://stellara:stellara_dev_2024@localhost:5432/stellara?sslmode=disable" \
  up
```

Veya Makefile ile:
```bash
export DB_USER=stellara DB_PASSWORD=stellara_dev_2024 DB_HOST=localhost DB_PORT=5432 DB_NAME=stellara DB_SSL_MODE=disable
make migrate-up
```

### 4. API'yi calistir

```bash
# Go modulleri indir
go mod tidy

# Calistir
go run ./cmd/api
```

veya:
```bash
make run
```

Basarili cikti:
```
{"level":"INFO","msg":"connected to PostgreSQL"}
{"level":"INFO","msg":"connected to Redis"}
{"level":"INFO","msg":"server starting","port":"8080"}
```

### 5. Test et

```bash
# Health check
curl http://localhost:8080/health
# {"status":"ok"}

# Prometheus metrics
curl http://localhost:8080/metrics
```

## Docker ile Tam Deploy

Tum servisleri (API + Worker + PostgreSQL + Redis + Kafka + Caddy) tek komutla:

```bash
cd backend
docker compose up -d
```

Bu 6 container baslatir:
- **caddy** - Reverse proxy (port 80/443, auto-SSL)
- **api** - Go API servisi (port 8080)
- **worker** - Kafka consumer + cron jobs
- **postgres** - PostgreSQL 16 (port 5432)
- **redis** - Redis 7 (port 6379)
- **kafka** - Apache Kafka 3.7 KRaft mode (port 9092)

```bash
# Durum kontrol
docker compose ps

# Loglar
docker compose logs api -f
docker compose logs worker -f

# Durdur
docker compose down

# Temizle (verileri de siler)
docker compose down -v
```

## Proje Yapisi

```
backend/
├── cmd/
│   ├── api/main.go              # API entry point (chi router, middleware, routes)
│   └── worker/main.go           # Kafka consumer'lar + cron job'lar
│
├── internal/
│   ├── domain/                  # Entity tanimlari (interface'siz, saf struct)
│   │   ├── user.go              # User, CreateUserParams
│   │   ├── birthchart.go        # BirthChart, Planet, House, Aspect
│   │   ├── friendship.go        # Friendship, FriendCode
│   │   ├── compatibility.go     # CompatibilityDetail, DimensionScore
│   │   ├── subscription.go      # Subscription, SubscriptionStatus
│   │   ├── notification.go      # Notification, NotificationPreferences, PushToken
│   │   ├── transit.go           # Transit, TransitEvent
│   │   └── token.go             # RefreshToken
│   │
│   ├── usecase/                 # Is mantigi (domain + repo interface'leri)
│   │   ├── auth/                # Google/Apple OAuth, JWT, refresh token rotation
│   │   ├── chart/               # Dogum haritasi hesaplama, transit algilama
│   │   ├── horoscope/           # Gunluk burc yorumu CRUD
│   │   ├── friendship/          # Arkadas ekleme, kabul, QR kod
│   │   ├── subscription/        # Apple/Google IAP dogrulama
│   │   └── notification/        # Bildirim CRUD + tercihler
│   │
│   ├── adapter/
│   │   ├── handler/             # HTTP handler'lar (chi router)
│   │   │   ├── auth_handler.go
│   │   │   ├── chart_handler.go
│   │   │   ├── compatibility_handler.go
│   │   │   ├── friend_handler.go
│   │   │   ├── horoscope_handler.go
│   │   │   ├── notification_handler.go
│   │   │   ├── subscription_handler.go
│   │   │   ├── user_handler.go
│   │   │   ├── response.go      # JSON response helper'lar
│   │   │   └── middleware/
│   │   │       ├── auth_middleware.go      # JWT dogrulama
│   │   │       ├── rate_limit.go          # Redis token bucket
│   │   │       ├── subscription_gate.go   # Premium kontrol (3 katman)
│   │   │       └── metrics_middleware.go  # Prometheus HTTP metrikleri
│   │   │
│   │   ├── repository/
│   │   │   ├── pgstore/         # PostgreSQL implementasyonlari (pgx)
│   │   │   │   ├── user_repo.go
│   │   │   │   ├── chart_repo.go
│   │   │   │   ├── friendship_repo.go
│   │   │   │   ├── horoscope_repo.go
│   │   │   │   ├── notification_repo.go
│   │   │   │   ├── subscription_repo.go
│   │   │   │   └── refresh_token_repo.go
│   │   │   └── rediscache/
│   │   │       └── cache_repo.go # Redis cache (get/set/del/exists)
│   │   │
│   │   └── external/            # Dis servis adapterleri
│   │       ├── ai/client.go     # Anthropic + OpenAI burc uretimi
│   │       ├── ephemeris/swisseph.go # Swiss Ephemeris CGO binding
│   │       ├── push/fcm.go      # Firebase Cloud Messaging
│   │       ├── oauth/google.go  # Google ID token dogrulama
│   │       ├── oauth/apple.go   # Apple identity token dogrulama
│   │       ├── iap/apple.go     # App Store Server API v2
│   │       ├── iap/google.go    # Google Play Developer API
│   │       └── kafka/           # Producer + consumer
│   │
│   └── config/config.go         # Env-based yapilandirma (envconfig)
│
├── pkg/                         # Paylasilabilir kutuphaneler
│   ├── jwt/jwt.go               # JWT olusturma + dogrulama
│   ├── crypto/encrypt.go        # AES-256-GCM sifreleme (PII icin)
│   ├── i18n/i18n.go             # Go embed ile coklu dil
│   ├── metrics/metrics.go       # Prometheus metric tanimlari
│   ├── validator/validator.go   # Request validation
│   └── logger/logger.go         # slog wrapper
│
├── locales/                     # 8 dil cevirisi (JSON)
│   ├── en.json, tr.json, es.json, de.json
│   ├── fr.json, it.json, ar.json, fa.json
│
├── migrations/
│   ├── 000001_init.up.sql       # 11 tablo + indeksler + trigger'lar
│   └── 000001_init.down.sql
│
├── Dockerfile                   # Multi-stage: golang:1.22-bookworm -> debian:bookworm-slim
├── docker-compose.yml           # API + Worker + PostgreSQL + Redis + Kafka + Caddy
├── Caddyfile                    # Reverse proxy, auto-SSL, guvenlik header'lari
├── Makefile                     # build, run, test, migrate, docker komutlari
├── go.mod
└── go.sum
```

## API Endpoint'leri

Base URL: `http://localhost:8080/api/v1`

### Auth (Public)
| Method | Path | Aciklama |
|--------|------|----------|
| POST | `/auth/google` | Google OAuth sign-in |
| POST | `/auth/apple` | Apple sign-in |
| POST | `/auth/refresh` | Token yenileme |

### User (Korunmus)
| Method | Path | Aciklama |
|--------|------|----------|
| GET | `/users/me` | Profil bilgisi |
| PATCH | `/users/me` | Profil guncelle |
| POST | `/auth/logout` | Cikis yap |
| DELETE | `/auth/account` | Hesap sil (GDPR) |

### Charts (Korunmus)
| Method | Path | Aciklama |
|--------|------|----------|
| POST | `/charts` | Dogum haritasi olustur |
| GET | `/charts/me` | Kendi haritam |
| GET | `/charts/me/houses` | Ev detaylari |
| GET | `/charts/me/transits` | Aktif transitler |

### Horoscope (Korunmus)
| Method | Path | Aciklama |
|--------|------|----------|
| GET | `/horoscopes/daily` | Bugunun burcu |
| GET | `/horoscopes/daily/{date}` | Belirli tarih |

### Friends (Korunmus)
| Method | Path | Aciklama |
|--------|------|----------|
| GET | `/friends` | Arkadas listesi |
| POST | `/friends/request` | Arkadas istegi gonder |
| POST | `/friends/accept/{id}` | Istegi kabul et |
| DELETE | `/friends/{id}` | Arkadasliktan cikar |
| GET | `/friends/requests` | Bekleyen istekler |
| POST | `/friends/code` | QR kod olustur |
| GET | `/friends/code/{code}` | Kodu coz |

### Compatibility (Korunmus)
| Method | Path | Aciklama |
|--------|------|----------|
| GET | `/compatibility/{friendID}` | Genel uyum |
| GET | `/compatibility/{friendID}/physical` | Fiziksel (Premium) |
| GET | `/compatibility/{friendID}/emotional` | Duygusal (Premium) |
| GET | `/compatibility/{friendID}/mental` | Zihinsel (Premium) |

### Notifications (Korunmus)
| Method | Path | Aciklama |
|--------|------|----------|
| GET | `/notifications` | Bildirim listesi |
| PATCH | `/notifications/{id}/read` | Okundu isaretle |
| POST | `/notifications/push-token` | Push token kaydet |
| DELETE | `/notifications/push-token/{token}` | Token sil |
| GET | `/notifications/preferences` | Bildirim tercihleri |
| PATCH | `/notifications/preferences` | Tercihleri guncelle |

### Subscriptions (Korunmus)
| Method | Path | Aciklama |
|--------|------|----------|
| GET | `/users/me/subscription` | Abonelik durumu |
| POST | `/subscriptions/apple/verify` | Apple makbuz dogrula |
| POST | `/subscriptions/google/verify` | Google makbuz dogrula |

### Webhooks (Imza ile dogrulanir)
| Method | Path | Aciklama |
|--------|------|----------|
| POST | `/subscriptions/apple/webhook` | Apple Server Notification V2 |
| POST | `/subscriptions/google/webhook` | Google RTDN |

### System
| Method | Path | Aciklama |
|--------|------|----------|
| GET | `/health` | Saglik kontrolu |
| GET | `/metrics` | Prometheus metrikleri |

## Veritabani Semasi (11 Tablo)

| Tablo | Aciklama |
|-------|----------|
| `users` | Kullanicilar (UUID, sifrelenmis email, OAuth provider) |
| `birth_charts` | Dogum haritalari (JSONB: gezegenler, evler, aspektler) |
| `friendships` | Arkadasliklar (pending/accepted/blocked) |
| `compatibility_details` | Uyum skorlari (fiziksel/duygusal/zihinsel/ruhsal) |
| `subscriptions` | Abonelikler (Apple/Google, aktif/suresi dolmus) |
| `daily_horoscopes` | Gunluk burc yorumlari (burc+tarih+tier+dil UNIQUE) |
| `notifications` | Bildirimler (transit/sosyal/gunluk/kaos/sistem) |
| `push_tokens` | FCM/APNs token'lari |
| `friend_codes` | QR arkadas kodlari (sureli) |
| `notification_preferences` | Bildirim tercihleri (4 kategori + sessiz saatler) |
| `refresh_tokens` | JWT refresh token'lari (SHA-256 hash, donus tespiti) |

Migration calistir:
```bash
migrate -path ./migrations \
  -database "postgres://stellara:stellara_dev_2024@localhost:5432/stellara?sslmode=disable" \
  up
```

## Worker (Cron Jobs + Kafka)

Worker ayri bir process olarak calisir:

```bash
go run ./cmd/api worker
# veya Docker'da: command: ["./stellara", "worker"]
```

### Kafka Topic'leri
```
stellara.notifications.transit    # Transit bildirimleri
stellara.notifications.social     # Sosyal bildirimler
stellara.notifications.daily      # Gunluk bildirimler
stellara.notifications.chaos      # Kaos modu bildirimleri
stellara.notifications.dispatch   # Push gonderim kuyrugu
stellara.friendship.events        # Arkadaslik event'leri (uyum hesaplama tetikler)
stellara.analytics.*              # Analitik event'leri
```

### Cron Job'lar
| Job | Zamanlama | Aciklama |
|-----|-----------|----------|
| Gunluk burc | 03:00 UTC | 12 burc x 2 tier x 8 dil (AI uretim) |
| Transit algilama | Her 6 saat | Swiss Ephemeris ile gezegen pozisyonlari |
| Gunluk bildirim | Her saat | Saat 07:00 kullanicinin yerel saatinde |
| Kaos modu | Her saat | 10:00-22:00 arasi, %8 rastgele premium kullanici |

## Makefile Komutlari

```bash
make build        # CGO_ENABLED=1 binary olustur
make run          # API'yi calistir
make worker       # Worker'i calistir
make test         # Testleri calistir (-race flag ile)
make lint         # golangci-lint
make migrate-up   # Migration uygula
make migrate-down # Son migration'i geri al
make docker-up    # Docker Compose up -d
make docker-down  # Docker Compose down
make seed         # Test verisi yukle
```

## Monitoring

- **Prometheus:** `GET /metrics` - HTTP sureleri, istek sayilari, Kafka mesajlari, cache hit/miss
- **Health:** `GET /health` - `{"status":"ok"}`
- **Logging:** slog JSON formati (stdout)

## Guvenlik

- JWT access token (15dk) + refresh token rotation (30 gun)
- Refresh token calinma tespiti (family tracking)
- PII (email) AES-256-GCM ile uygulama seviyesinde sifrelenir
- Rate limiting (Redis token bucket)
- Subscription gate: JWT claim -> Redis cache -> DB (3 katmanli)
- CORS yapilandirilmis
- Caddy auto-SSL + guvenlik header'lari
