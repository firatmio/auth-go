# Auth with Go

Bu projede Go dilinin tüm yetkinliklerini kavrayabilmek ve öğrenebilmek için yapay zeka kullanmadan tüm her şeyi kendim yazdığım; bilmediğim yerleri internetten, forumlardan araştırdığım, ileride kendi uygulamalarımda ortak olarak kullanabileceğim mikroservis mantığında bir Auth sistemi yaptım.

İlk gün başladığımda ilk önce `User` mantığını kurdum ve `AuthHandler` ı yaptım (`68c1bee`).

İkinci gün bir `middleware` kontrolü ekledim ve ana orkestratörü (`main.go`) yazdım.

Üçüncü gün `/logout` kapısını yazdım ve kalıcı veritabanı için SQL yapısını kurdum.

Dördüncü gün bellek tabanlı oturum (Session) yapısını tamamen kaldırıp durumsuz (stateless) **JWT (JSON Web Token)** mimarisine geçiş yaptım.

Beşinci gün yapılandırma güvenliği için ortam değişkenlerini (`.env`) kod dışına taşıdım ve pointer tabanlı kısmi güncelleme (`PATCH /profile`), şifre değiştirme (`PUT /change-password`) ve hesap silme (`DELETE /account`) uç noktalarını ekleyerek tam yaşam döngüsü (CRUD) desteğini tamamladım.

Altıncı gün kısa ömürlü (15 dk) Access Token ve veritabanında saklanan uzun ömürlü (7 gün) Refresh Token yapısına geçerek `/refresh` üzerinden **Token Rotation** ve sunucu taraflı oturum iptali (revocation) mekanizmasını kurdum.

Yedinci gün mikroservis entegrasyon standartlarını tamamladım: standart JSON yanıt/hata zarfları (`APIResponse`), diğer servislerin ve API Gateway'lerin token doğrulayabileceği `GET /verify` uç noktası (`X-User-ID` & `X-Username` header desteğiyle) ve `.env` tabanlı CORS middleware katmanını ekledim.

## Roadmap

### Tamamlananlar
- [x] **Kullanıcı Modeli & Şifre Güvenliği:** `User` struct yapısı, JSON etiketleme ve `bcrypt` ile şifre hash'leme/doğrulama.
- [x] **Temel HTTP Uç Noktaları:** `/register`, `/login` ve `/profile` handler'larının yazılması.
- [x] **Middleware & Context Yönetimi:** İstekleri araya girerek doğrulayan `AuthMiddleware` katmanı ve `context.WithValue` ile güvenli kullanıcı bilgisi aktarımı.
- [x] **Oturum Sonlandırma:** Sunucu ve istemci (Cookie) taraflı `/logout` mekanizması.
- [x] **Kalıcı Veritabanı (SQLite):** Verilerin disk üzerinde kalıcı saklanması için `database/sql` ve `modernc.org/sqlite` entegrasyonu.
- [x] **JWT Mimarisi:** `golang-jwt/jwt/v5` ile imzalı token üretimi, doğrulaması ve hem `Bearer` header hem `HttpOnly` cookie desteği.
- [x] **Ortam Değişkenleri (`.env`):** `joho/godotenv` ile gizli JWT anahtarı (`JWT_SECRET`), veritabanı yolu ve sunucu port ayarlarının kod dışına taşınması.
- [x] **Hesap Yönetimi & Profil Özelleştirmesi (CRUD):** Pointer kullanarak kısmi profil güncelleme (`PATCH /profile`), şifre değiştirme (`PUT /change-password`) ve hesap silme (`DELETE /account`) uç noktaları.
- [x] **Access & Refresh Token Yapısı:** Kısa ömürlü Access Token, SQLite destekli uzun ömürlü Refresh Token, `/refresh` ile token rotasyonu ve şifre değişikliği/çıkışta token iptali.
- [x] **Mikroservis Entegrasyon Standartları:** Diğer uygulamaların ve servislerin token doğrulayabilmesi için `GET /verify` uç noktası, CORS yapılandırması ve standart JSON hata/yanıt şablonları (`utils.WriteJSON` & `utils.WriteError`).

### Planlananlar
- [ ] **Eşzamanlılık, Rate Limiting & Proxy Desteği:** Brute-force saldırılarına karşı gerçek istemci IP'si (`X-Forwarded-For` / `X-Real-IP`) uyumlu Rate Limiting (`sync.Mutex`), süresi dolmuş token'ları temizleyen arka plan işçisi (`goroutine` & `time.Ticker`) ve Graceful Shutdown (`os/signal`).
- [ ] **Veritabanı Migration & SQLite Optimizasyonu:** Eşzamanlı trafikte kilitlenmeleri önlemek için `PRAGMA journal_mode=WAL` & `busy_timeout` yapılandırması ve sürümler arası güvenli şema güncellemeleri için `schema_migrations` altyapısı.
- [ ] **Otomatize Test Mimarisi:** `testing` ve `net/http/httptest` paketleriyle bellek içi SQLite (`:memory:`) üzerinde Table-Driven birim ve entegrasyon testlerinin (`_test.go`) yazılması.
- [ ] **Gözlemlenebilirlik & Asenkron Audit Log:** `log/slog` ile yapısal JSON loglama, `X-Request-ID` izleme ve Go `channel` tabanlı arka plan işçisiyle güvenlik olaylarının (`audit_logs`) kaydedilmesi.
- [ ] **Gelişmiş Oturum Güvenliği & Cihaz Yönetimi:** Çalınan refresh token tekrar kullanıldığında tüm oturum ailesini iptal eden *Token Reuse Detection* mekanizması ve `user_agent` / IP takibiyle aktif oturumları listeleme (`GET /sessions`) ve uzaktan sonlandırma (`DELETE /sessions/{id}`).
- [ ] **E-Posta Doğrulama & Şifre Sıfırlama Akışı:** `net/smtp` ve `html/template` ile harici SDK kullanmadan e-posta doğrulama (`POST /verify-email`) ve tek kullanımlık token tabanlı şifre sıfırlama (`POST /forgot-password`, `POST /reset-password`).
- [ ] **Çoklu Uygulama (Multi-App) Metadata & Auth Hooks:** `json.RawMessage` ile uygulamaya özel dinamik veri saklama (`user_app_metadata`) ve HMAC imzalı senkron/asenkron Webhook (`validation_url` / `event_url`) doğrulama kancaları.
- [ ] **Yetkilendirme (RBAC) & M2M API Key:** Rol bazlı erişim kontrolü (`admin`/`user` middleware) ve mikroservisler arası iletişim için SHA-256 hash'li `X-API-Key` doğrulaması.
- [ ] **İki Aşamalı Doğrulama (2FA - TOTP) & OAuth2:** Harici kütüphane kullanmadan Go standart `crypto` paketleriyle RFC 6238 uyumlu TOTP + kurtarma kodları ve Authorization Code Flow ile sosyal giriş (GitHub/Google) veya Magic Link desteği.
- [ ] **Gömülü Admin Paneli (`//go:embed`):** Go `embed` paketiyle tek binary içine gömülen web yönetim arayüzü (`/admin`) üzerinden kullanıcı, oturum, uygulama, webhook ve audit log yönetimi.
- [ ] **İstemci SDK & Hazır Middleware Paketleri:** Harici Go servisleri için tak-çalıştır doğrulama middleware paketi ve frontend projeleri için hafif, sıfır bağımlılıklı TypeScript/JS istemci kütüphanesi.
- [ ] **Containerization & Release (Docker v1.0):** `CGO_ENABLED=0` statik binary derlemesi ile multi-stage `Dockerfile`, `docker-compose.yml` ve açık kaynak v1.0 sürüm paketlemesi.

## Screenshots

### JWT Doğrulama & Korumalı Profil Erişimi
![JWT Auth](./.github/assets/screenshot.png)
> *Kayıtlı olan bir kullanıcının JWT ile tanınması*

### Access & Refresh Token Rotation ve Güvenli Çıkış
![Token Rotation](./.github/assets/token-rotation.png)
> *`/refresh` ile token rotasyonu, eski refresh token'ın replay saldırısına karşı reddedilmesi ve `/logout` sonrası oturum iptali*

### Mikroservis Doğrulama (`/verify`) & CORS
![Verify and CORS](./.github/assets/verify-cors.png)
> *Servisler arası token doğrulama (`X-User-ID` / `X-Username` header'ları), standart JSON hata/yanıt zarfları ve CORS preflight kontrolü*