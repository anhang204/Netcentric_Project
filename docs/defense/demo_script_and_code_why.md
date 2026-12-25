# Hướng Dẫn Demo Chi Tiết & Giải Thích "Tại Sao Viết Như Vậy?" Cho Từng Đoạn Code — MangaHub

> Tài liệu này kết hợp **2 phần để cầm tay chỉ việc lúc bảo vệ**:
> - **Phần A:** Kịch bản thao tác demo từng phút (copy-paste lệnh chạy ngay cho cả chế độ 1 máy lẫn 2 máy LAN).
> - **Phần B:** Giải thích 18 đoạn code cốt lõi xuyên suốt toàn bộ 31 file nguồn — trả lời trực diện câu hỏi yêu thích của giảng viên: **"Tại sao chỗ này em lại viết như vậy mà không viết cách khác?"**

---

# PHẦN A — KỊCH BẢN DEMO CHI TIẾT TỪNG BƯỚC (~7 PHÚT)

## 0. Chuẩn bị trước khi bước lên thuyết trình (60 giây)

1. **Mở sẵn 4–5 cửa sổ PowerShell** tại thư mục gốc `Netcentric_Project`:
   - **Terminal 1:** chạy `cmd/catalog` (cổng gRPC `:9092`)
   - **Terminal 2:** chạy `cmd/backend` (cổng HTTP/WS `:8080`, TCP `:9090`, UDP `:9091`)
   - **Terminal 3:** chạy **TUI A** (máy An — màn hình chính)
   - **Terminal 4:** chạy **TUI B** (máy Vy hoặc cửa sổ thứ 2)
   - **Terminal 5:** chạy lệnh PowerShell bắn **Admin Release** & kiểm tra lỗi
2. **Xóa dữ liệu cũ trước khi demo (nếu muốn bắt đầu từ DB trắng để chứng minh seed 30 truyện):**
   ```powershell
   Remove-Item -Force -ErrorAction SilentlyContinue data\users.db*, data\catalog.db*
   ```
3. **Chọn chế độ mạng:**
   - **Demo 1 máy (an toàn nhất nếu Wi-Fi trường chặn LAN):** giữ nguyên `127.0.0.1`.
   - **Demo 2 máy (An + Vy):** kết nối cả 2 máy vào cùng **Mobile Hotspot điện thoại** (tránh Wi-Fi trường hay bật AP Client Isolation), chạy `ipconfig` trên máy An lấy IPv4 (ví dụ `192.168.1.20`), nhớ mở Windows Firewall Private cho `8080/TCP`, `9090/TCP`, `9091/UDP`.

---

## Chặng 0 (0:00 – 0:40): Khởi động 3 tiến trình độc lập

**Terminal 1 — Khởi động Catalog gRPC (chạy ĐẦU TIÊN, luôn để loopback):**
```powershell
$env:CGO_ENABLED = '1'
$env:CATALOG_ADDR = '127.0.0.1:9092'
$env:CATALOG_DB_PATH = 'data/catalog.db'
go run ./cmd/catalog
```
> **Chỉ cho thầy thấy:** Log `Catalog gRPC listening at 127.0.0.1:9092`. File `data/catalog.db` vừa tự tạo và seed 30 bộ manga (15 thể loại).

**Terminal 2 — Khởi động Gin Backend (HTTP/WS + TCP + UDP):**
- *Chế độ 1 máy:*
```powershell
$env:CGO_ENABLED = '1'
$env:API_ADDR = '127.0.0.1:8080'
$env:TCP_ADDR = '127.0.0.1:9090'
$env:UDP_ADDR = '127.0.0.1:9091'
$env:CATALOG_ADDR = '127.0.0.1:9092'
$env:USERS_DB_PATH = 'data/users.db'
$env:JWT_SECRET = 'replace-with-a-local-secret-of-32-or-more-bytes'
$env:ADMIN_DEMO_KEY = 'local-demo-key'
go run ./cmd/backend
```
- *Chế độ 2 máy LAN (thay `192.168.1.20` bằng IPv4 thật máy An; `CATALOG_ADDR` vẫn giữ `127.0.0.1:9092`!):*
```powershell
$demoHost = '192.168.1.20'
$env:CGO_ENABLED = '1'
$env:API_ADDR = "${demoHost}:8080"
$env:TCP_ADDR = "${demoHost}:9090"
$env:UDP_ADDR = "${demoHost}:9091"
$env:CATALOG_ADDR = '127.0.0.1:9092'
$env:USERS_DB_PATH = 'data/users.db'
$env:JWT_SECRET = 'replace-with-a-local-secret-of-32-or-more-bytes'
$env:ADMIN_DEMO_KEY = 'local-demo-key'
go run ./cmd/backend
```
> **Chỉ cho thầy thấy:** Log in rõ 3 cổng (`:8080`, `:9090`, `:9091`) và file `data/users.db` nằm **tách biệt hoàn toàn** với `data/catalog.db`.

**Terminal 3 & 4 — Mở 2 TUI client (trên máy Vy, đặt `$demoHost` bằng IP máy An và kiểm tra `/api/health` trước):**
```powershell
# Nếu demo 2 máy, bỏ comment 4 dòng dưới và thay IP của máy An:
# $demoHost = '192.168.1.20'
# $env:API_ADDR = "${demoHost}:8080"; $env:TCP_ADDR = "${demoHost}:9090"; $env:UDP_ADDR = "${demoHost}:9091"
# Invoke-RestMethod "http://${demoHost}:8080/api/health"
go run ./cmd/tui
```

---

## Chặng 1 (0:40 – 1:40): Tài khoản, Xác thực & Cách ly Phiên (HTTP + SQLite + JWT)

1. Trên **TUI A**: nhập `alice` / `demo-password` → bấm **`Register`** → thấy thông báo `"Account created. Select Log in to continue."`.
2. **Test âm tính nhanh (ghi điểm):** nhập sai mật khẩu `wrong-pass` → bấm **`Log in`** → thấy lỗi `Incorrect username or password. (HTTP 401)`.
3. Sửa lại đúng `demo-password` → bấm **`Log in`** → vào giao diện chính.
4. **Chỉ thanh trạng thái đáy màn hình:** `Connections: TCP Connected · UDP Subscribed · chat Disconnected` (nhấn mạnh: TCP & UDP tự mở sau login, còn Chat chỉ mở khi vào phòng).
5. Trên **TUI B**: đăng nhập **cùng tài khoản `alice`** (`demo-password`) → nhấn mạnh 2 máy dùng chung 1 tài khoản nhưng mỗi lần login được cấp 1 `SessionID` (`sid`) khác nhau trong JWT.

---

## Chặng 2 (1:40 – 2:30): Tìm kiếm & Thêm truyện (HTTP → gRPC → Catalog SQLite)

1. Trên **TUI A** (đang ở **`F1 Discover`**):
   - Gõ `One Piece` rồi bấm **`Enter`** → kết quả hiện ra, khung bên phải hiện đủ **7 trường** (`Title`, `Author`, `Genres`, `Status`, `Total chapters: 1130`, `ID: one-piece`, `Description`), focus tự nhảy xuống danh sách kết quả.
   - Bấm **`Enter`** trên dòng `One Piece` → thông báo `"Added One Piece to My Library."`.
   - *(Mở rộng nếu thầy muốn xem)*: bấm `Esc` quay lên ô tìm kiếm, gõ `xyznotfound` + `Enter` → hiện `"No manga matched that title."` (HTTP 200 mảng rỗng, TUI không treo).

---

## Chặng 3 (2:30 – 3:40): Đồng bộ tiến độ đọc Real-Time qua Raw TCP

1. Bấm **`F2`** (My Library) trên **cả TUI A và TUI B**.
   - Nếu TUI B chưa thấy dòng `one-piece` vừa thêm từ TUI A (vì TUI B login trước khi TUI A bấm Add): giải thích rằng `Add` dùng HTTP, còn `Save progress` sẽ tự đẩy TCP và tạo/cập nhật ngay dòng đó sang TUI B!
2. Trên **TUI A**: chọn `One Piece` → bấm **`Enter`** để vào form `Reading Progress` → sửa `Current chapter` thành **`17`**, đổi `Status` thành **`reading`** → bấm **`Save progress`**.
3. **Khoảnh khắc ăn điểm:** Nhìn sang **TUI B** — không hề bấm refresh, màn hình TUI B **tự nhảy ngay lên `Chapter 17 · reading`** kèm dòng thông báo `"Updated one-piece to chapter 17 from another session."`!
4. **Test âm tính (Validation qua gRPC):** Trên TUI A thử nhập chapter **`9999`** (vượt 1130) → bấm `Save progress` → hiện lỗi `"Chapter exceeds the catalog total. (HTTP 400)"` và TUI B **không hề thay đổi**.
5. *(Tùy chọn nếu mở TUI C đăng nhập `charlie`)*: chỉ cho thầy thấy TUI C hoàn toàn trống, không nhận bất kỳ gói TCP nào của `alice`.

---

## Chặng 4 (3:40 – 4:50): Phát hành Chapter mới & Thông báo UDP

1. Bấm **`F4`** (Alerts) trên **cả TUI A và TUI B** — xác nhận cả 2 đều hiện `UDP: Subscribed`.
2. Mở **Terminal 5** (nếu demo 2 máy, thay `$api` bằng `http://<IP_An>:8080`):
   ```powershell
   $api = 'http://127.0.0.1:8080'
   $env:ADMIN_DEMO_KEY = 'local-demo-key'
   $login = Invoke-RestMethod "$api/api/auth/login" -Method Post -ContentType 'application/json' -Body '{"username":"alice","password":"demo-password"}'

   # Bước 4a (Test âm tính): Gửi sai X-Admin-Demo-Key -> phải trả JSON 403 (không bị TCP Reset!)
   try {
     Invoke-RestMethod "$api/api/admin/manga/one-piece/release" -Method Post `
       -Headers @{ Authorization = "Bearer $($login.token)"; 'X-Admin-Demo-Key' = 'wrong-key' } `
       -ContentType 'application/json' -Body '{"total_chapters":1131}'
   } catch { Write-Host "Wrong key blocked as expected: $($_.Exception.Message)" }

   # Bước 4b (Release thật): Tự lấy tổng chapter hiện tại + 1 rồi phát hành
   $headers = @{ Authorization = "Bearer $($login.token)"; 'X-Admin-Demo-Key' = $env:ADMIN_DEMO_KEY }
   $manga = Invoke-RestMethod "$api/api/manga/one-piece"
   $release = @{ total_chapters = [int]$manga.total_chapters + 1 } | ConvertTo-Json -Compress
   Invoke-RestMethod "$api/api/admin/manga/one-piece/release" -Method Post -Headers $headers -ContentType 'application/json' -Body $release
   ```
3. **Khoảnh khắc ăn điểm:** Cả **TUI A** và **TUI B** cùng bật lên dòng `one-piece — New chapter: 1131` qua gói UDP!

---

## Chặng 5 (4:50 – 5:50): Chat Phòng Real-Time qua WebSocket

1. Trên **TUI B**: bấm **`F6`** (về thanh menu) → chọn **`Logout`** → đăng ký & đăng nhập tài khoản **`bob`** (`demo-password`). *(Nhấn mạnh: Logout vừa tự hủy TCP/WS và gửi UDP unsubscribe cho phiên `alice` cũ!)*.
2. Trên **cả TUI A (`alice`) và TUI B (`bob`)**: bấm **`F3`** (Discussion) → để phòng `general` → bấm **`Join room`** → đáy màn hình hiện `chat Connected`.
3. `alice` gửi `"Chapter 1131 is out!"` → `bob` thấy ngay `alice: Chapter 1131 is out!` và trả lời `"Got the release alert."` → `alice` thấy ngay.
4. *(Chứng minh cách ly phòng & disconnect)*: nếu có TUI C vào phòng `other` sẽ không thấy gì; nếu TUI B tắt/Logout thì `alice` vẫn nhắn tiếp trong `general` mà server không lỗi.

---

## Chặng 6 (5:50 – 7:00): Sập Catalog (Outage `503`), Phục hồi & Bền vững SQLite (Restart)

1. **Dừng riêng tiến trình Catalog:** qua **Terminal 1** (`cmd/catalog`), bấm **`Ctrl+C`**.
2. Trên **TUI A**, bấm **`F1`** (Discover) → tìm `One Piece` → **hiện ngay lỗi có kiểm soát `The manga catalog is unavailable. (HTTP 503)` trong vài mili-giây** (không treo app!).
3. **Chứng minh Fault Isolation (cô lập lỗi):** bấm **`F2`** (My Library) → thư viện `One Piece (Chapter 17)` **vẫn hiển thị bình thường**; đổi `Status` từ `reading` sang `completed` (không đổi chapter) rồi bấm `Save progress` → **vẫn lưu `200 OK` thành công** vì status-only chỉ dùng `users.db`!
4. **Phục hồi Catalog:** quay lại **Terminal 1**, chạy lại `go run ./cmd/catalog` (cùng `CATALOG_DB_PATH`). **Đợi 1–2 giây** sau khi thấy log `Catalog gRPC listening...` (để qua chu kỳ gRPC reconnect backoff ~1s), rồi bấm Search lại `One Piece` trên TUI A → **hồi phục `200 OK` và vẫn giữ `Total chapters: 1131`**!
5. **Chứng minh Backend Restart Persistence:** qua **Terminal 2** (`cmd/backend`), bấm **`Ctrl+C`** rồi chạy lại `go run ./cmd/backend` (giữ cùng `USERS_DB_PATH` và `JWT_SECRET`). Đăng nhập lại `alice` → vào `F2 My Library` thấy nguyên **`Chapter 17 · completed`**!

---

# PHẦN B — GIẢI THÍCH TỪNG ĐOẠN CODE: "TẠI SAO LẠI VIẾT NHƯ VẬY?"

Mỗi mục dưới đây gắn thẳng tới **đúng file code** bạn sẽ mở cho thầy xem trong IDE, giải thích rõ **tại sao phải thiết kế như vậy thay vì cách đơn giản hơn**.

---

## 1. Khởi động Backend: Lazy gRPC, `ReadHeaderTimeout` & Graceful Shutdown
**Mở file:** [`cmd/backend/main.go`](../../cmd/backend/main.go)

```go
catalog, err := catalogclient.New(setting("CATALOG_ADDR", "127.0.0.1:9092"), durationSetting("CATALOG_RPC_TIMEOUT", 2*time.Second))
...
server := &http.Server{Handler: app.Router, ReadHeaderTimeout: 5 * time.Second}
...
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
```

- **Tại sao viết như vậy?**
  1. `catalogclient.New` dùng `grpc.NewClient(...)` (kết nối lười / lazy dial) nên **backend không bị crash lúc khởi động nếu catalog chưa bật**. Nếu dùng dial chặn (blocking dial), chỉ cần bật nhầm thứ tự là backend sập ngay.
  2. `ReadHeaderTimeout: 5 * time.Second` chống tấn công **Slowloris** (client mở TCP rồi gửi header HTTP từng byte cực chậm làm cạn kiệt connection server).
  3. `signal.NotifyContext(..., os.Interrupt)` + `server.Shutdown(3s)` + chuỗi `defer` đảm bảo bấm `Ctrl+C` sẽ hoàn tất các HTTP request đang chạy dở rồi mới đóng sạch TCP/WS/UDP/gRPC/SQLite (không làm hỏng file SQLite).
- **Câu nói nhanh với thầy:** *"Em tách rõ vòng đời 3 tiến trình, dùng lazy gRPC dial để backend không phụ thuộc cứng lúc startup, có ReadHeaderTimeout chống Slowloris và Graceful Shutdown 3 giây khi Ctrl+C."*

---

## 2. Cấu hình SQLite: `SetMaxOpenConns(1)`, `_foreign_keys=on` & Không có FK cho `manga_id`
**Mở file:** [`internal/backend/store/store.go`](../../internal/backend/store/store.go) & [`internal/backend/store/schema.sql`](../../internal/backend/store/schema.sql)

```go
uri.RawQuery = "_foreign_keys=on&_busy_timeout=5000"
db, err := sql.Open("sqlite3", uri.String())
db.SetMaxOpenConns(1)
```

```sql
CREATE TABLE IF NOT EXISTS user_library (
    user_id INTEGER NOT NULL REFERENCES users(id),
    manga_id TEXT NOT NULL,
    ...
    PRIMARY KEY (user_id, manga_id)
);
```

- **Tại sao viết như vậy?**
  1. **Tại sao `SetMaxOpenConns(1)`?** SQLite chỉ cho phép **1 luồng ghi tại một thời điểm**. Trong Go, `database/sql` mặc định mở nhiều connection song song — nếu 2 request HTTP cùng gọi `UPDATE user_library` đồng thời, SQLite sẽ ném lỗi `SQLITE_BUSY: database is locked`. Giới hạn 1 connection biến pool thành hàng đợi tuần tự hóa lệnh ghi ngay trong Go, kết hợp `_busy_timeout=5000` giúp test ghi đồng thời pass 100%.
  2. **Tại sao phải có `_foreign_keys=on`?** Mặc định SQLite **TẮT** kiểm tra khóa ngoại trên mọi kết nối mới; phải bật tường minh mới ép được ràng buộc `user_id REFERENCES users(id)`.
  3. **Tại sao `manga_id` không có `FOREIGN KEY`?** Vì bảng `manga` nằm ở tiến trình và file SQLite khác (`catalog.db`). SQL không thể đặt khóa ngoại xuyên 2 file DB độc lập, nên tính toàn vẹn tham chiếu được kiểm tra ở **tầng ứng dụng** bằng cuộc gọi gRPC `GetManga` trước khi thêm/cập nhật chapter.
- **Câu nói nhanh với thầy:** *"Em đặt `SetMaxOpenConns(1)` để tránh `SQLITE_BUSY` khi nhiều goroutine ghi song song, bật `_foreign_keys=on` vì SQLite mặc định tắt, còn `manga_id` không có SQL FK vì dữ liệu truyện thuộc sở hữu riêng của tiến trình Catalog."*

---

## 3. Đọc JSON phòng thủ: `MaxBytesReader`, `DisallowUnknownFields` & Check EOF lần 2
**Mở file:** [`internal/backend/httpjson/json.go`](../../internal/backend/httpjson/json.go)

```go
c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16*1024)
decoder := json.NewDecoder(c.Request.Body)
decoder.DisallowUnknownFields()
if err := decoder.Decode(value); err != nil {
    return err
}
if err := decoder.Decode(new(any)); err != io.EOF {
    return errors.New("expected one JSON value")
}
```

- **Tại sao viết như vậy?**
  1. `MaxBytesReader(16 KB)`: chặn kẻ xấu gửi body hàng trăm MB làm tràn RAM (DoS).
  2. `DisallowUnknownFields()`: chặn gửi thừa trường lạ, đặc biệt chống **Parameter Tampering** (ví dụ kẻ xấu thử gửi `{"user_id": 1, "current_chapter": 2}` để sửa thư viện người khác → bị đá ngay `400 Bad Request`).
  3. Gọi `Decode(new(any))` lần 2 phải ra `io.EOF`: `json.NewDecoder` chỉ đọc xong 1 JSON object đầu rồi dừng; check lần 2 đảm bảo không có rác hay JSON thứ 2 nối đuôi phía sau.
- **Câu nói nhanh với thầy:** *"Hàm `httpjson.Read` dùng chung giúp toàn bộ REST API có 3 lớp phòng thủ: giới hạn 16KB chống DoS, cấm field lạ như giả mạo `user_id`, và đảm bảo body chỉ chứa đúng 1 JSON hợp lệ."*

---

## 4. Đăng ký & Đăng nhập: `bcrypt` 72 bytes và `ON CONFLICT DO NOTHING`
**Mở file:** [`internal/backend/accounts/http.go`](../../internal/backend/accounts/http.go)

```go
if input.Username == "" || len(input.Username) > 40 || len(input.Password) < 6 || len(input.Password) > 72 { ... }
...
INSERT INTO users (username, password_hash, created_at) VALUES (?, ?, ?)
ON CONFLICT(username) DO NOTHING
```

- **Tại sao viết như vậy?**
  1. **Tại sao mật khẩu tối đa đúng `72 bytes`?** Thuật toán Blowfish bên trong `bcrypt` chỉ xử lý tối đa **72 bytes** đầu; thư viện `golang.org/x/crypto/bcrypt` sẽ trả lỗi `ErrPasswordTooLong` nếu vượt 72 bytes. Chặn từ đầu giúp trả `400` rõ ràng thay vì lỗi `500`.
  2. **Tại sao không `SELECT` kiểm tra trùng username trước rồi mới `INSERT`?** Nếu 2 người bấm đăng ký trùng `alice` cùng 1 mili-giây, cả 2 đều `SELECT` thấy chưa có rồi cùng `INSERT` (lỗi **TOCTOU race condition**). Dùng `ON CONFLICT(username) DO NOTHING` + kiểm tra `RowsAffected() == 0` là thao tác nguyên tử ở DB, trả chuẩn `409 Conflict` mà không cần parse chuỗi lỗi đặc thù của driver SQLite.
  3. **Tại sao không dùng SHA-256 cho mật khẩu?** SHA-256 quá nhanh và không có salt ngẫu nhiên, dễ bị brute-force/rainbow table nếu lộ `users.db`. `bcrypt` có salt riêng cho từng user và độ chậm có chủ đích (`DefaultCost = 10`).
- **Câu nói nhanh với thầy:** *"Em giới hạn 72 bytes đúng giới hạn thuật toán bcrypt, và dùng `ON CONFLICT DO NOTHING` để tránh race condition TOCTOU khi 2 request đăng ký trùng tên cùng lúc."*

---

## 5. JWT: Khóa `>= 32 bytes`, `sid` ngẫu nhiên & Khóa cứng `HS256`
**Mở file:** [`internal/backend/accounts/token.go`](../../internal/backend/accounts/token.go)

```go
if len(secret) < 32 { return nil, errors.New("JWT_SECRET must have at least 32 bytes") }
...
rand.Read(sessionID[:]) // 16 byte ngẫu nhiên -> claim "sid"
...
jwt.ParseWithClaims(encoded, &data, ...,
    jwt.WithValidMethods([]string{"HS256"}),
    jwt.WithIssuer("mangahub"),
    jwt.WithExpirationRequired())
```

- **Tại sao viết như vậy?**
  1. `len(secret) >= 32`: đảm bảo khóa HMAC-SHA256 đủ 256-bit entropy.
  2. `WithValidMethods([]string{"HS256"})`: chống lỗ hổng kinh điển **JWT Algorithm Confusion** (`alg: none`).
  3. **Tại sao cần thêm claim `sid` (`SessionID`) bên cạnh `sub` (`UserID`)?** Khi Alice mở 2 máy A và B đăng nhập cùng 1 tài khoản, cả 2 đều có cùng `UserID = 1`, nhưng mỗi lần login sinh 1 `sid` ngẫu nhiên riêng. Nhờ `sid`, TCP Hub biết **chỉ gửi sự kiện sang Máy B (`sid2 != sid1`), không dội ngược lại Máy A**!
- **Câu nói nhanh với thầy:** *"Trong JWT em tách bạch `sub` để cách ly dữ liệu theo tài khoản trong SQLite, còn `sid` ngẫu nhiên để định tuyến TCP giữa nhiều máy của cùng 1 tài khoản; đồng thời khóa cứng `HS256` chống tấn công `alg=none`."*

---

## 6. Catalog SQLite: Seed 1 Transaction & Cập nhật Chapter Nguyên tử
**Mở file:** [`internal/catalog/store.go`](../../internal/catalog/store.go)

```go
result, err := s.db.ExecContext(ctx,
    `UPDATE manga SET total_chapters = ? WHERE id = ? AND total_chapters < ?`,
    total, id, total)
```

- **Tại sao viết như vậy?**
  1. **Seed chỉ chạy khi `COUNT(*) == 0` và bọc trong 1 `BeginTx/Commit`:** đảm bảo khởi động lại `cmd/catalog` không bao giờ nhân đôi thành 60 truyện hay ghi đè mất chapter mới đã phát hành, và nếu crash giữa chừng khi seed thì transaction rollback sạch.
  2. **Tại sao đưa `AND total_chapters < ?` vào thẳng `UPDATE`?** Thay vì `SELECT` lấy số cũ → so sánh trong Go → `UPDATE` (dễ dính race condition khi 2 admin cùng bắn release `1132` và `1131`), gộp điều kiện kiểm tra vào chính câu `UPDATE` khiến thao tác trở nên **nguyên tử (atomic)**: tổng chapter **chỉ có thể tăng nghiêm ngặt, không bao giờ giảm**. Nếu `RowsAffected() == 0` mới gọi `Get()` để phân biệt 404 (sai ID) vs 400 (số chapter không tăng).
- **Câu nói nhanh với thầy:** *"Em đặt điều kiện `total_chapters < ?` ngay trong câu lệnh `UPDATE` để đảm bảo tính nguyên tử, ngăn tuyệt đối việc 2 lệnh release đồng thời làm tụt số chapter."*

---

## 7. gRPC Adapter: Deadline 2s, Kiểm tra tràn `int32` & Tách lỗi miền
**Mở file:** [`internal/backend/catalogclient/client.go`](../../internal/backend/catalogclient/client.go)

```go
if total < 0 || int64(total) > int64(^uint32(0)>>1) {
    return contract.Manga{}, contract.ErrInvalidCatalogInput
}
callCtx, cancel := context.WithTimeout(ctx, c.timeout)
defer cancel()
```

- **Tại sao viết như vậy?**
  1. **Tại sao có `context.WithTimeout` (2s) nhưng khi tắt Catalog lại trả `503` chỉ trong ~3ms?** Khi tắt process Catalog, hệ điều hành trả ngay TCP RST (`Connection Refused`), nên gRPC fail-fast trong ~3ms (`codes.Unavailable`). Còn deadline 2s dùng để chặn trường hợp **Catalog bị treo (hang/deadlock) hoặc mạng drop gói im lặng** — đảm bảo request HTTP không bao giờ bị treo vĩnh viễn!
  2. **Tại sao kiểm tra `^uint32(0)>>1` (`2147483647`)?** Biến `total` trong Go là `int` 64-bit còn trường Protobuf là `int32`; kiểm tra chặn tràn số (integer overflow) trước khi ép kiểu `int32(total)`.
  3. **Tại sao dịch lỗi gRPC sang `contract.Err*`?** Để package `library` và `discovery` hoàn toàn không phải import `google.golang.org/grpc`, giúp cô lập kiến trúc và viết unit test bằng fake cực nhanh.
- **Câu nói nhanh với thầy:** *"Deadline 2s bảo vệ backend khi Catalog bị treo, còn khi tắt hẳn Catalog thì OS trả TCP RST nên fail-fast 503 trong 3ms. Việc map lỗi qua `contract.Err*` giúp tách rời tầng HTTP khỏi thư viện gRPC."*

---

## 8. Lưu Tiến Độ: Bỏ qua gRPC khi sửa Status, `COALESCE` + `version+1` & Commit trước khi Publish
**Mở file:** [`internal/backend/library/http.go`](../../internal/backend/library/http.go) & [`internal/backend/library/store.go`](../../internal/backend/library/store.go)

```go
if input.CurrentChapter != nil {
    ...
    manga, ok := h.findManga(c, id) // CHỈ gọi gRPC khi có sửa chapter!
    ...
}
```

```sql
UPDATE user_library
SET current_chapter = COALESCE(?, current_chapter),
    status = COALESCE(?, status),
    updated_at = ?,
    version = version + 1
WHERE user_id = ? AND manga_id = ?
RETURNING manga_id, status, current_chapter, updated_at, version
```

- **Tại sao viết như vậy?**
  1. **Tại sao `findManga` nằm trong `if input.CurrentChapter != nil`?** Chỉ khi đổi số chapter mới cần kiểm tra trần `total_chapters` từ Catalog. Nếu người dùng chỉ đổi trạng thái (`reading` → `completed`), backend bỏ qua gRPC và ghi thẳng `users.db` → **chức năng đổi status vẫn sống ngay cả khi Catalog bị sập**!
  2. **Tại sao dùng `COALESCE` + `version = version + 1`?** Khi Máy A chỉ gửi `chapter` (`status = nil`) còn Máy B vừa đổi `status = reading`, `COALESCE(NULL, status)` giữ nguyên giá trị `reading` của Máy B thay vì ghi đè mất! `version` tự tăng đơn điệu (v1 → v2 → v3) giúp mọi client sắp đúng thứ tự mới nhất.
  3. **Tại sao gọi `h.Publish(user, entry)` SAU `tx.Commit()`?** Nếu publish trước khi commit mà DB gặp lỗi rollback, Máy B sẽ hiện dữ liệu "ma" chưa hề tồn tại trong DB!
- **Câu nói nhanh với thầy:** *"Em áp dụng 3 nguyên tắc: chỉ gọi gRPC khi sửa chapter để sống sót qua Catalog outage, dùng `COALESCE` + `version+1` để gộp chỉnh sửa đồng thời khác trường, và luôn commit SQLite xong mới đẩy sự kiện TCP."*

---

## 9. Raw TCP Framing: Tại sao dùng `ReadSlice('\n')` thay vì `bufio.Scanner`? Và tại sao có `frames.ReadByte()`?
**Mở file:** [`internal/backend/progress/hub.go`](../../internal/backend/progress/hub.go)

```go
client.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
frames := bufio.NewReaderSize(client.conn, 8192)
line, err := frames.ReadSlice('\n')
...
client.conn.SetReadDeadline(user.ExpiresAt)
...
go h.write(client)
frames.ReadByte()
```

- **Tại sao viết như vậy?**
  1. **Tại sao bỏ `bufio.Scanner` sang `ReadSlice('\n')`?** TCP là **dòng byte liên tục (byte stream)** không có ranh giới gói tin. `bufio.Scanner` có 1 đặc tính nguy hiểm: nếu client gửi nửa chừng chuỗi JSON rồi đóng kết nối (`EOF`) mà **không gửi `\n`**, `Scanner` vẫn coi đó là 1 dòng hoàn chỉnh! Còn `ReadSlice('\n')` bắt buộc phải thấy đúng ký tự `\n` trong tối đa 8192 bytes (thiếu `\n` → trả `io.EOF` loại ngay; dài quá 8192B không `\n` → trả `ErrBufferFull` chống tràn RAM).
  2. **Tại sao sau khi auth xong lại gọi đúng 1 lệnh `frames.ReadByte()`?** Vì sau bước auth, luồng TCP chỉ đẩy 1 chiều từ Server → Client. Lệnh `ReadByte()` block với `SetReadDeadline(user.ExpiresAt)` làm **3 việc cùng lúc**: phát hiện ngay khi client đóng kết nối (`EOF`), đá văng client nếu gửi byte rác sai giao thức, và **tự động đóng socket đúng khoảnh khắc JWT hết hạn**!
- **Câu nói nhanh với thầy:** *"Em dùng `ReadSlice('\n')` buffer 8KB thay cho `bufio.Scanner` để từ chối gói đứt thiếu `\n` khi gặp EOF và chống OOM; sau auth em giữ `ReadByte()` với deadline bằng `JWT ExpiresAt` để phát hiện disconnect và tự ngắt khi hết hạn token."*

---

## 10. TCP Fan-out: Không Echo lại Máy Gửi & Xử lý Slow Consumer
**Mở file:** [`internal/backend/progress/hub.go`](../../internal/backend/progress/hub.go)

```go
if client.user.UserID != origin.UserID || client.user.SessionID == origin.SessionID || !client.user.ExpiresAt.After(now) {
    continue
}
select {
case client.events <- event:
default:
    h.removeLocked(client)
}
```

- **Tại sao viết như vậy?**
  1. `UserID == origin.UserID`: cách ly hoàn toàn tài khoản (Charlie không bao giờ nhận sự kiện của Alice).
  2. `SessionID != origin.SessionID`: không gửi dội lại chính Máy A (Máy A đã nhận kết quả ngay trong HTTP `200 OK`).
  3. **Tại sao `select/default` lại kick client nếu channel 16 phần tử đầy?** Hàm `Publish` chạy ngay trong luồng HTTP `PUT` và đang giữ mutex `h.mu`. Nếu 1 máy bị treo mạng làm đầy channel, nếu dùng gửi blocking (`client.events <- event`) sẽ **làm treo cả HTTP request và mọi user khác**. Kick kết nối chậm giúp server luôn nhanh; máy bị kick sẽ tự reconnect TCP sau 2s và gọi `GET /api/library` kéo lại trạng thái chuẩn!
- **Câu nói nhanh với thầy:** *"Kênh đệm 16 phần tử kèm `select/default` đảm bảo 1 client mạng chậm bị ngắt để tự reconnect + reload HTTP chứ tuyệt đối không bao giờ làm treo lệnh Save của các phiên khác."*

---

## 11. Admin Release Route: Tại sao đọc Body TRƯỚC khi kiểm tra `X-Admin-Demo-Key`?
**Mở file:** [`internal/backend/releases/http.go`](../../internal/backend/releases/http.go)

```go
readErr := httpjson.Read(c, &input)
if h.DemoKey == "" || c.GetHeader("X-Admin-Demo-Key") != h.DemoKey {
    httpjson.Error(c, http.StatusForbidden, "admin_key_required", "The demo admin key is invalid.")
    return
}
```

- **Tại sao viết như vậy? (Điểm sáng Report Mục 4!)**
  - Nếu kiểm tra `X-Admin-Demo-Key` và trả `403` ngay trước khi đọc body, khi client gửi header `Connection: close` (nhất là khi gửi header và body tách gói trên Windows), Go server đóng socket trong khi **TCP receive buffer của OS vẫn còn dữ liệu body chưa đọc**. Hệ điều hành sẽ bắn ngược gói **TCP RST**, làm client bị lỗi `Connection Reset` và **mất luôn phản hồi JSON `403`**!
  - Đọc sạch body (đã chặn an toàn tối đa 16 KB bởi `httpjson.Read`) trước khi trả `403` giải quyết triệt để lỗi này và đã có regression test `TestWrongAdminKeyReturnsJSONWithConnectionClose`.
  - Đồng thời kiểm tra `h.DemoKey == ""` đảm bảo **fail-closed**: nếu quên đặt env `ADMIN_DEMO_KEY`, API tự từ chối tất cả thay vì mở cửa tự do.
- **Câu nói nhanh với thầy:** *"Đây là bug thực tế nhóm em bắt được trên Windows: trả 403 trước khi đọc body với `Connection: close` gây TCP RST làm rớt JSON lỗi. Em đọc body có chặn 16KB trước rồi mới check demo key nên luôn trả JSON 403 ổn định."*

---

## 12. UDP Server: Key theo `remote.String()`, Silent Drop & Nhả Mutex trước khi `WriteToUDP`
**Mở file:** [`internal/backend/alerts/udp.go`](../../internal/backend/alerts/udp.go)

```go
if err != nil || !identity.ExpiresAt.After(time.Now()) {
    continue // Bỏ qua im lặng (silent drop)
}
...
s.mu.Lock()
// copy addresses còn hạn ra slice & xóa entry hết hạn
s.mu.Unlock()
for _, address := range addresses {
    _, _ = s.conn.WriteToUDP(data, address)
}
```

- **Tại sao viết như vậy?**
  1. **Lấy địa chỉ từ `remote` của `ReadFromUDP`:** không tin IP/port khai báo trong JSON (tránh giả mạo và hoạt động đúng qua NAT/ephemeral port).
  2. **Silent drop khi gói sai / token sai:** UDP không có bắt tay 3 bước nên rất dễ giả mạo IP nguồn; nếu server gửi JSON báo lỗi lại cho mọi gói rác sẽ bị lợi dụng làm **UDP Reflection / Amplification DDoS**.
  3. **Nhả `s.mu.Unlock()` trước khi gọi `WriteToUDP`:** nguyên tắc concurrency cốt lõi — không giữ mutex khi thực hiện I/O mạng để tránh chặn các luồng `subscribe` mới.
  4. **Lazy cleanup hết hạn TTL 90s:** nếu 1 máy tắt đột ngột không kịp gửi `unsubscribe`, server vẫn gửi best-effort không crash, và tự xóa khỏi RAM sau 90s không gia hạn.
- **Câu nói nhanh với thầy:** *"UDP server dùng địa chỉ nguồn thực tế từ `ReadFromUDP`, silent-drop gói sai để chống UDP amplification, và copy slice + mở khóa mutex trước khi gửi mạng."*

---

## 13. UDP Client trên TUI: 1 Socket duy nhất, Deadline 1s, Renew 30s & Retry 3s
**Mở file:** [`internal/tui/notifications/udp.go`](../../internal/tui/notifications/udp.go)

```go
conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4zero})
defer send("unsubscribe")
renew := time.NewTicker(30 * time.Second)
...
_ = conn.SetReadDeadline(time.Now().Add(time.Second))
```

- **Tại sao viết như vậy?**
  1. **Tại sao mở duy nhất 1 UDP socket cổng `0` (OS tự cấp)?** Vì server trả `subscribed` và `new_chapter` về đúng source port đã gửi `subscribe`; nếu dùng 2 socket riêng thì socket nghe sẽ không nhận được gì. Dùng port `0` cho phép chạy nhiều TUI trên cùng 1 laptop mà không đụng cổng.
  2. **Tại sao phải đặt `SetReadDeadline(1s)` trong vòng lặp?** `ReadFromUDP` là hàm block; đặt timeout 1s giúp vòng lặp thức dậy mỗi giây để chạy timer gia hạn **30s** (nhỏ hơn nhiều TTL **90s**, chịu được 2 lần rớt gói liên tiếp), retry sau **3s** nếu mất ACK, và thoát kịp khi Logout để `defer send("unsubscribe")` chạy!
- **Câu nói nhanh với thầy:** *"Client dùng đúng 1 UDP socket cổng động để server trả về đúng địa chỉ lắng nghe, đặt read deadline 1s để vừa nghe alert vừa kịp renew mỗi 30s, retry mỗi 3s khi mất ACK và gửi unsubscribe lúc Logout."*

---

## 14. WebSocket Chat: Xác thực trước Upgrade, Chống giả mạo `Sender` & Single Writer
**Mở file:** [`internal/backend/bootstrap/app.go`](../../internal/backend/bootstrap/app.go) & [`internal/backend/chat/hub.go`](../../internal/backend/chat/hub.go)

```go
router.GET("/ws", tokens.RequireUser(), func(c *gin.Context) {
    app.chat.Handle(c.Writer, c.Request, accounts.User(c))
})
```

```go
msg.Sender = c.username // Luôn ghi đè từ JWT!
for other, otherRoom := range h.rooms {
    if room == otherRoom {
        h.send(other, msg) // Đẩy vào channel c.out để goroutine write() ghi tuần tự
    }
}
```

- **Tại sao viết như vậy?**
  1. **`tokens.RequireUser()` chạy TRƯỚC `upgrader.Upgrade`:** kẻ chưa đăng nhập bị đá ngay HTTP `401`, chưa bao giờ tốn tài nguyên nâng cấp WebSocket hay tạo goroutine.
  2. **`msg.Sender = c.username`:** phớt lờ hoàn toàn tên gửi lên trong JSON của client, chống giả mạo danh tính (đã có test gửi `Sender: "spoofed"`).
  3. **Tại sao tách mỗi client 1 goroutine `write(c)` + channel `out`?** Thư viện `gorilla/websocket` **cấm tuyệt đối nhiều goroutine ghi song song lên cùng 1 `*websocket.Conn`** (sẽ hỏng frame/panic). Ngoài ra, mọi thao tác `send()` và `removeLocked()` (`delete` + `close(c.out)`) đều nằm dưới cùng khóa `h.mu` nên **không bao giờ dính panic `send on closed channel`** và pass sạch `go test -race`.
- **Câu nói nhanh với thầy:** *"JWT được kiểm tra trước khi nâng cấp HTTP 101; tên người gửi luôn bị ghi đè từ JWT chống spoofing; mỗi socket có đúng 1 writer goroutine riêng tuân thủ yêu cầu của gorilla/websocket và tránh giữ mutex lúc ghi mạng."*

---

## 15. TUI Shell: 2 Tầng Context, Sửa lỗi Keyboard Focus & Tránh Data Race trên `tview`
**Mở file:** [`internal/tui/shell/shell.go`](../../internal/tui/shell/shell.go)

```go
ctx, cancel := context.WithCancel(appContext)
*sessionCancel = cancel
...
showPage := func(name string) {
    pages.SwitchToPage(name)
    app.SetFocus(pages)
}
```

- **Tại sao viết như vậy?**
  1. **2 tầng context (`appContext` → `sessionContext`):** khi bấm Logout chỉ cần gọi `sessionCancel()` là toàn bộ HTTP in-flight, TCP reader, WS reader/writer và UDP subscriber của tài khoản cũ tự hủy sạch sẽ, không rò rỉ goroutine (goroutine leak) khi đổi từ `alice` sang `bob`.
  2. **`app.SetFocus(pages)`:** đây là bản sửa lỗi thực tế trong Report Mục 4 — `pages.SwitchToPage()` chỉ đổi trang hiển thị mà để kẹt con trỏ phím trên thanh menu `nav`. Gọi thêm `SetFocus(pages)` giúp người dùng gõ ngay được vào màn hình mới (và dùng `F6` để nhảy lại menu).
  3. **`app.QueueUpdateDraw` + check `ctx.Err() == nil`:** `tview` **không thread-safe**, mọi sửa đổi UI từ goroutine mạng đều phải đẩy về main UI event loop. Nhờ vậy map `states` cũng chỉ bao giờ bị sửa trên 1 goroutine duy nhất → không cần mutex, 0 data race.
- **Câu nói nhanh với thầy:** *"Em tách `sessionContext` con để Logout đóng sạch toàn bộ kết nối mạng của user cũ; mọi cập nhật UI từ goroutine nền đều đi qua `QueueUpdateDraw` kèm kiểm tra `ctx.Err() == nil` vì `tview` không thread-safe."*

---

## 16. TUI My Library: `formBase` Partial Update, Version Guard, Fallback `manga_id` & Bảo vệ Form đang gõ
**Mở file:** [`internal/tui/library/screen.go`](../../internal/tui/library/screen.go)

```go
if chapter != base.CurrentChapter { input.CurrentChapter = &chapter }
if status != base.Status { input.Status = &status }
...
if previous, exists := s.entries[entry.MangaID]; exists && previous.Version >= entry.Version {
    return false
}
...
if selected == "" || !s.form.HasFocus() {
    s.selectItem(active)
}
```

- **Tại sao viết như vậy?**
  1. **So sánh với `formBase`:** nếu Máy A mở form từ lúc `status = plan-to-read`, sau đó Máy B đổi sang `reading`, rồi Máy A chỉ sửa chapter thành `17` và bấm Save → Máy A chỉ gửi `{"current_chapter": 17}` (không gửi lại `plan-to-read` cũ), giúp giữ nguyên trạng thái `reading` của Máy B!
  2. **`previous.Version >= entry.Version`:** vì cùng 1 manga có thể nhận cập nhật từ 3 đường (HTTP Save, HTTP Reload, TCP Push) đến lệch thứ tự trên mạng, chỉ nhận bản ghi có `Version` lớn hơn hẳn để màn hình không bao giờ bị giật lùi.
  3. **Fallback `title = id` (ví dụ `one-piece` ở Figure 5):** để `My Library` hiển thị ngay tức thì chỉ từ `users.db` mà **không bị hỏng khi Catalog gRPC tắt**.
  4. **`!s.form.HasFocus()`:** khi TCP đẩy chapter mới tới đúng lúc người dùng đang gõ dở trong form bên phải, danh sách bên trái vẫn cập nhật ngay còn ô nhập liệu không bị ghi đè mất chữ đang gõ.
- **Câu nói nhanh với thầy:** *"Form chỉ gửi trường thực sự thay đổi so với `formBase` để không ghi đè máy khác, dùng `Version` chống gói đến trễ, và chỉ cập nhật ô nhập khi form đang rảnh để không cướp chữ người dùng đang gõ."*

---

## 17. TUI TCP Client: `context.AfterFunc` & Tại sao gọi `go s.reload()` tới 2 lần?
**Mở file:** [`internal/tui/library/tcp.go`](../../internal/tui/library/tcp.go)

```go
go s.reload() // Lần 1: ngay đầu RunTCP
...
stop := context.AfterFunc(s.ctx, func() { conn.Close() })
defer stop()
...
// Sau khi nhận auth_ok:
go s.reload() // Lần 2: đồng bộ bù sau mỗi lần kết nối / reconnect
```

- **Tại sao viết như vậy?**
  1. **`context.AfterFunc(s.ctx, conn.Close)`:** hàm `ReadSlice('\n')` không nhận `context.Context`. Gắn `AfterFunc` giúp khi bấm Logout (`s.ctx` bị hủy), socket TCP bị đóng tức thì làm `ReadSlice` trả lỗi và thoát goroutine ngay lập tức (không chờ timeout).
  2. **Tại sao gọi `go s.reload()` 2 lần?**
     - Lần 1 (đầu `RunTCP`): giúp user thấy ngay danh sách truyện qua HTTP kể cả khi cổng TCP `:9090` đang chậm hoặc chưa nối được.
     - Lần 2 (sau mỗi lần `auth_ok`): khi TCP bị rớt mạng rồi tự reconnect sau 2s, mọi cập nhật xảy ra trong lúc mất mạng đều bị bỏ lỡ trên TCP → gọi `GET /api/library` để đồng bộ bù đầy đủ (và hoàn toàn an toàn/idempotent nhờ hàm `accept()` so sánh `Version`).
- **Câu nói nhanh với thầy:** *"`context.AfterFunc` đảm bảo đóng socket giải phóng goroutine ngay khi Logout; còn gọi `reload()` sau mỗi lần `auth_ok` giúp bù toàn bộ thay đổi bị lỡ trong thời gian TCP bị ngắt."*

---

## 18. TUI WebSocket Client: Timeout 5s chờ `"joined"` rồi Xóa Deadline
**Mở file:** [`internal/tui/chat/ws.go`](../../internal/tui/chat/ws.go)

```go
conn.SetReadLimit(4096)
conn.SetReadDeadline(time.Now().Add(5 * time.Second))
for {
    var msg contract.ChatMessage
    if err := conn.ReadJSON(&msg); err != nil { return }
    if msg.Type == "joined" {
        conn.SetReadDeadline(time.Time{})
    }
    s.queue(ctx, func() { s.show(msg) })
}
```

- **Tại sao viết như vậy?**
  - Khi vừa bấm `Join room`, client chỉ chờ tối đa **5 giây** để server xác nhận `"joined"` (tránh giao diện kẹt mãi ở chữ `"Joining room…"` nếu kết nối bị treo nửa chừng).
  - Ngay khi nhận được `"joined"`, client gỡ read deadline (`time.Time{}`) để phòng chat có thể mở im lặng hàng giờ chờ người khác nhắn tin mà không tự ngắt (chỉ đóng khi server ngắt lúc hết hạn JWT 8 giờ, mất mạng, đổi phòng hoặc bấm Logout).
- **Câu nói nhanh với thầy:** *"Em đặt read deadline 5 giây cho bước xác nhận vào phòng để phát hiện lỗi sớm, sau khi nhận `joined` thì gỡ deadline để người dùng giữ phòng chat mở lâu dài."*

---

## Tóm Tắt Nhanh: 3 Câu Thần Chú Giúp Bạn Ghi Điểm Tuyệt Đối Khi Trình Bày

1. **Về Kiến Trúc:** *"3 tiến trình độc lập, 2 SQLite tách quyền sở hữu dữ liệu (`users.db` vs `catalog.db`), 5 giao thức đúng vai trò — tắt Catalog thì Discover trả 503 có kiểm soát, còn Library & Status-only vẫn sống bình thường."*
2. **Về Tính Nhất Quán & Đồng Thời:** *"Commit SQLite xong mới đẩy TCP; dùng `COALESCE` + `version+1` + partial diff từ `formBase` để không ghi đè lẫn nhau; dùng `ReadSlice('\n')` cho TCP stream và `QueueUpdateDraw` cho TUI; toàn bộ 15 test pass cả `go test -race`."*
3. **Về Mạng & Bảo Mật:** *"Mật khẩu bcrypt (`6–72B`), JWT `HS256` có `sid` phân biệt nhiều phiên cùng tài khoản và tự đóng TCP/WS khi hết hạn; WebSocket xác thực trước HTTP 101 Upgrade & chống spoof `sender`; UDP dùng 1 socket động, TTL 90s / renew 30s và silent-drop chống amplification; Release đọc body 16KB trước khi check admin key để tránh Windows TCP RST."*
