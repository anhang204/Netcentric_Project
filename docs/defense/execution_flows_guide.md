# Toàn Bộ Luồng Chạy (Runtime Execution Flows) & Code Trace — MangaHub

> [!TIP]
> **Mục đích tài liệu này:** Khi giảng viên yêu cầu *"Em mở code lên rồi trace cho thầy xem từ lúc bấm nút / gõ lệnh cho tới khi ra kết quả, chương trình chạy qua những file nào, hàm nào?"*, bạn chỉ cần đi đúng theo từng bước dưới đây. Mọi tên hàm và số dòng đều khớp 100% với mã nguồn hiện tại.

---

## Luồng 0: Khởi Động Hệ Thống (Startup Flow — 3 Tiến Trình Độc Lập)

Thứ tự khởi động chuẩn: **Catalog (`:9092`) → Backend (`:8080`, `:9090`, `:9091`) → TUI Client**.

```mermaid
flowchart LR
    subgraph P1["1. cmd/catalog (:9092)"]
        C1["catalog.Open(catalog.db)<br/>SetMaxOpenConns(1) + Seed 30 manga"] --> C2["net.Listen(:9092)<br/>grpc.NewServer()"]
        C2 --> C3["RegisterCatalogServiceServer<br/>go server.Serve()"]
    end

    subgraph P2["2. cmd/backend (:8080, :9090, :9091)"]
        B1["NewTokens(JWT_SECRET>=32B)<br/>store.Open(users.db)"] --> B2["catalogclient.New(:9092, 2s)<br/>(lazy gRPC channel)"]
        B2 --> B3["bootstrap.New()<br/>Gin + Progress TCP Hub + Chat WS Hub"]
        B3 --> B4["Register discovery & releases<br/>alerts.Start(:9091 UDP)"]
        B4 --> B5["go http.Serve(:8080)<br/>go Progress.Serve(:9090)"]
    end

    subgraph P3["3. cmd/tui"]
        T1["shell.Run()<br/>tview.NewApplication()"] --> T2["showLogin()<br/>accounts.NewScreen()"]
        T2 --> T3["app.Run()<br/>(Main UI Event Loop)"]
    end
```

### Trace từng dòng code khi thầy mở `cmd/`

1. **Catalog** — [cmd/catalog/main.go](../../cmd/catalog/main.go#L22-L49):
   - Gọi `catalog.Open(CATALOG_DB_PATH)` tại [internal/catalog/store.go](../../internal/catalog/store.go#L30-L71): mở SQLite với `_busy_timeout=5000`, `SetMaxOpenConns(1)`, tạo bảng `manga`. Nếu `SELECT COUNT(*) FROM manga == 0`, chạy `seed()` chèn 30 manga trong 1 SQL transaction.
   - Mở TCP listener tại `CATALOG_ADDR` (mặc định `127.0.0.1:9092`), đăng ký `catalog.NewService(db)` lên `grpc.NewServer()`, chạy `go server.Serve(listener)`.
   - Chờ tín hiệu `Ctrl+C` (`os.Interrupt`) để gọi `server.GracefulStop()`.

2. **Backend** — [cmd/backend/main.go](../../cmd/backend/main.go#L27-L84):
   - `accounts.NewTokens(JWT_SECRET)`: kiểm tra độ dài khóa `>= 32 bytes` (fail-fast ngay lúc start nếu thiếu).
   - `store.Open(USERS_DB_PATH)` tại [internal/backend/store/store.go](../../internal/backend/store/store.go#L18-L42): nạp `//go:embed schema.sql`, mở SQLite với `_foreign_keys=on&_busy_timeout=5000` và `SetMaxOpenConns(1)`, tạo bảng `users` và `user_library`.
   - `catalogclient.New(CATALOG_ADDR, CATALOG_RPC_TIMEOUT)` tại [internal/backend/catalogclient/client.go](../../internal/backend/catalogclient/client.go#L21-L30): gọi `grpc.NewClient` (**lazy dial** — chưa nối mạng ngay nên chạy backend trước catalog cũng không crash).
   - `bootstrap.New(db, tokens, catalog)` tại [internal/backend/bootstrap/app.go](../../internal/backend/bootstrap/app.go#L21-L40): tạo `gin.New()` + `gin.Recovery()`, khởi tạo `progress.Hub` (TCP) & `chat.Hub` (WS), gắn route `/api/health`, `/api/auth/*`, `/api/library*`, `/ws`.
   - Gắn tiếp `discovery.RegisterRoutes`, khởi động UDP server bằng `alerts.Start(UDP_ADDR, tokens.Verify)` (bật goroutine `go s.serve()`), rồi gắn `releases.RegisterRoutes`.
   - Mở 2 TCP listener (`:8080` cho HTTP/WS, `:9090` cho Progress TCP), chạy 2 goroutine song song `server.Serve` và `app.Progress.Serve`. Khi `Ctrl+C` → `server.Shutdown(3s)` + các `defer` đóng sạch TCP/WS/UDP/gRPC/SQLite.

3. **TUI Client** — [cmd/tui/main.go](../../cmd/tui/main.go#L9-L13) → [internal/tui/shell/shell.go](../../internal/tui/shell/shell.go#L18-L44):
   - Tạo `tview.NewApplication()`, `appContext`, `contract.NewHTTPClient(API_ADDR)`.
   - Gọi `showLogin()` nạp màn hình đăng nhập/đăng ký làm root, rồi gọi `app.Run()` để bắt đầu event loop.

---

## Luồng 1: Đăng Ký, Đăng Nhập & Khởi Tạo Phiên Đa Giao Thức (Auth + Session Bootstrap)

```mermaid
sequenceDiagram
    participant U as User / TUI Accounts
    participant B as Gin Backend
    participant DB as users.db
    participant S as TUI Shell (showSession)
    participant TCP as Backend TCP :9090
    participant UDP as Backend UDP :9091

    U->>B: POST /api/auth/login {username, password}
    B->>DB: SELECT id, password_hash FROM users WHERE username = ?
    DB-->>B: userID, hash
    Note over B: bcrypt.CompareHashAndPassword + Issue HS256 JWT (sub, sid, exp +8h)
    B-->>U: 200 OK {token}
    U->>S: QueueUpdateDraw -> onLogin(token) -> showSession()
    Note over S: Tạo sessionContext + 5 Pages (F1-F5) + F6 Menu
    par Khởi chạy nền tự động khi login
        S->>B: GET /api/library (initial reload)
    and
        S->>TCP: Dial :9090 -> {"type":"auth","token":"..."}\n
        TCP-->>S: {"type":"auth_ok"}\n (rồi TUI reload library lần nữa)
    and
        S->>UDP: Local UDP socket -> {"type":"subscribe","token":"..."}
        UDP-->>S: {"type":"subscribed","expires_at":"..."}
    end
```

### Trace từng bước (chỉ thẳng file khi thầy hỏi)

1. **TUI gửi request:** Trong [internal/tui/accounts/screen.go](../../internal/tui/accounts/screen.go#L20-L53), bấm `Register` hoặc `Log in` gọi `submit(path, login)` → đặt cờ `busy = true` (chống bấm đúp) → chạy **goroutine nền** gọi `api.Do(ctx, POST, path, "", credentials, output)`.
2. **Backend xử lý:**
   - **Register** ([accounts/http.go](../../internal/backend/accounts/http.go#L37-L65)): `credentials(c)` đọc JSON tối đa 16KB (`DisallowUnknownFields`), kiểm tra username `1–40B`, password `6–72B` → `bcrypt.GenerateFromPassword` (`DefaultCost = 10`) → `INSERT INTO users ... ON CONFLICT(username) DO NOTHING`. Nếu `RowsAffected == 0` trả `409 username_taken`, ngược lại trả `201 Created`.
   - **Login** ([accounts/http.go](../../internal/backend/accounts/http.go#L67-L87)): truy vấn `id, password_hash` → so khớp `bcrypt.CompareHashAndPassword` (sai trả `401`) → gọi `h.Tokens.Issue(userID, username)` ([accounts/token.go](../../internal/backend/accounts/token.go#L31-L48)) tạo `sid` 16 byte ngẫu nhiên từ `crypto/rand`, ký JWT `HS256` hạn **8 giờ** → trả `200 OK {"token": "..."}`.
3. **TUI dựng phiên làm việc (`showSession`):** Trong [internal/tui/shell/shell.go](../../internal/tui/shell/shell.go#L46-L133):
   - Callback `onLogin(token)` chạy trên UI loop qua `app.QueueUpdateDraw` → tạo `sessionContext` con bằng `context.WithCancel(appContext)`.
   - Dựng đủ 5 trang (`discover`, `library`, `chat`, `alerts`, `help`), thanh điều hướng `nav` và thanh trạng thái đáy màn hình (`TCP · UDP · chat`).
   - **Chú ý quan trọng thầy hay hỏi bẫy:** Ngay sau login, TUI tự động khởi chạy **2 luồng mạng nền**: `go library.RunTCP(...)` và `go notificationui.RunUDP(...)`. Riêng **WebSocket Chat KHÔNG tự kết nối lúc login** mà chỉ kết nối khi user vào `F3 Discussion` bấm `Join room`!

> **Câu nói miệng 20 giây:** *"Khi bấm Login, TUI gọi `POST /api/auth/login` trên goroutine nền. Backend kiểm tra bcrypt trong `users.db` và cấp HS256 JWT mang cả `sub` (UserID) lẫn `sid` (SessionID riêng cho lần đăng nhập đó). Nhận token xong, `shell.showSession` tạo một `sessionContext`, dựng 5 trang TUI, đồng thời bật sẵn goroutine TCP Progress và UDP Alerts chạy ngầm; còn WebSocket chỉ mở khi người dùng chọn Join room."*

---

## Luồng 2: Tìm Kiếm Truyện (Discover) & Thêm Vào Thư Viện (Add to Library)

```mermaid
sequenceDiagram
    participant TUI as TUI Discover / Library
    participant Gin as Gin Backend (:8080)
    participant Cat as Catalog gRPC (:9092)
    participant CDB as catalog.db
    participant UDB as users.db

    Note over TUI: F1 Discover -> Gõ "One Piece" + Enter
    TUI->>Gin: GET /api/manga?q=One+Piece (HTTP)
    Gin->>Cat: SearchManga(query="One Piece") [gRPC, timeout 2s]
    Cat->>CDB: SELECT ... FROM manga WHERE lower(title) LIKE '%one piece%'
    CDB-->>Cat: rows
    Cat-->>Gin: SearchMangaResponse (Protobuf)
    Gin-->>TUI: 200 OK {"items": [...]}
    Note over TUI: Render list + details + SetFocus(s.list)

    Note over TUI: Chọn kết quả + Enter -> library.Add(manga)
    TUI->>Gin: POST /api/library {"manga_id":"one-piece"} + Bearer JWT
    Gin->>Cat: GetManga(id="one-piece") [gRPC, timeout 2s]
    Cat->>CDB: SELECT ... FROM manga WHERE id = 'one-piece'
    CDB-->>Cat: Manga record
    Cat-->>Gin: Manga (xác nhận tồn tại)
    Gin->>UDB: INSERT INTO user_library (..., 'plan-to-read', 0, version=1) ON CONFLICT DO NOTHING
    UDB-->>Gin: RowsAffected = 1
    Gin-->>TUI: 201 Created (LibraryEntry)
    Note over TUI: Lưu s.titles["one-piece"]="One Piece", s.accept(), drawList()
```

### Trace từng dòng code

- **Bước 1 — Search:**
  1. [tui/discovery/screen.go](../../internal/tui/discovery/screen.go#L70-L101): `s.search()` escape query rồi chạy goroutine gọi `GET /api/manga?q=...`.
  2. [backend/discovery/http.go](../../internal/backend/discovery/http.go#L27-L38): `Handler.Search` gọi `h.Catalog.SearchManga(...)`.
  3. [backend/catalogclient/client.go](../../internal/backend/catalogclient/client.go#L34-L46): bọc `context.WithTimeout(ctx, c.timeout)` (2s), gọi RPC `SearchManga`, chuyển Protobuf sang `[]contract.Manga`.
  4. [catalog/service.go](../../internal/catalog/service.go#L19-L33) → [catalog/store.go](../../internal/catalog/store.go#L97-L115): query SQLite, parse JSON `genres` trả kết quả.
  5. TUI nhận kết quả trong `QueueUpdateDraw` → đổ vào `s.list`, gọi `s.showDetails(0)` hiện đủ 7 trường, và gọi `s.app.SetFocus(s.list)` để dùng phím mũi tên + `Enter` chọn ngay.
- **Bước 2 — Add to Library:**
  1. Bấm `Enter` trên `s.list` gọi `s.add()` ([tui/discovery/screen.go](../../internal/tui/discovery/screen.go#L115-L135)) → gọi callback `library.Add(item, done)` ([tui/library/screen.go](../../internal/tui/library/screen.go#L70-L87)) gửi `POST /api/library`.
  2. Middleware `tokens.RequireUser()` xác thực JWT và gắn `Identity` vào context.
  3. [backend/library/http.go](../../internal/backend/library/http.go#L36-L56): gọi `h.findManga` (gRPC `GetManga`) xác nhận `manga_id` tồn tại thật trong catalog → gọi `h.add` ([library/store.go](../../internal/backend/library/store.go#L31-L48)) chèn dòng mới (`status: plan-to-read`, `current_chapter: 0`, `version: 1`) với `ON CONFLICT(user_id, manga_id) DO NOTHING` (trùng trả `409`).
  4. TUI A nhận `201`, cache `s.titles["one-piece"] = "One Piece"`, gọi `s.accept(entry)` & `s.drawList()`.

---

## Luồng 3: Cập Nhật Tiến Độ Đọc & Đồng Bộ Real-Time Qua TCP (Trọng Tâm Số 1!)

```mermaid
sequenceDiagram
    participant A as TUI A (Alice, sid=1)
    participant Gin as Gin Backend (:8080)
    participant Cat as Catalog gRPC (:9092)
    participant UDB as users.db
    participant Hub as Progress TCP Hub (:9090)
    participant B as TUI B (Alice, sid=2)
    participant C as TUI C (Charlie, sid=3)

    Note over A: F2 My Library -> sửa chapter 17 (status giữ nguyên) -> Save
    A->>Gin: PUT /api/library/one-piece/progress {"current_chapter":17} + JWT(sid=1)
    Note over Gin: RequireUser() -> UserID=1, SessionID=sid1
    Gin->>Cat: GetManga("one-piece") [chỉ gọi khi có current_chapter!]
    Cat-->>Gin: Manga {total_chapters: 1130}
    Note over Gin: Kiểm tra 0 <= 17 <= 1130 (OK)
    Gin->>UDB: BEGIN TX -> UPDATE user_library SET current_chapter=COALESCE(17,...), status=COALESCE(NULL,status), version=version+1 RETURNING ... -> COMMIT
    UDB-->>Gin: entry {chapter:17, status:"plan-to-read", version:2}
    Gin->>Hub: Publish(origin=Alice/sid1, entry)
    Note over Hub: Lọc sessions:<br/>- TUI A (sid1 == sid1): BỎ QUA<br/>- TUI C (UserID != 1): BỎ QUA<br/>- TUI B (UserID==1 & sid2!=sid1): GỬI!
    par Phản hồi song song
        Gin-->>A: HTTP 200 OK (entry v2) -> s.accept(v2)
    and
        Hub-->>B: TCP Frame: {"type":"progress_updated","manga_id":"one-piece","chapter":17,...,"version":2}\n
        Note over B: ReadSlice('\n') -> QueueUpdateDraw -> s.accept(v2) -> drawList()
    end
```

### Trace từng bước chi tiết (để đọc vanh vách trước thầy)

1. **TUI A chuẩn bị Partial Payload** ([tui/library/screen.go](../../internal/tui/library/screen.go#L89-L144)):
   - `s.save()` kiểm tra số nguyên `>= 0`, so sánh với snapshot gốc `s.formBase`.
   - Chỉ gán con trỏ khác `nil` cho trường thực sự thay đổi (`input.CurrentChapter = &chapter`, `input.Status = nil`) để tránh ghi đè sửa đổi đồng thời từ phiên khác.
   - Bật goroutine gửi `PUT /api/library/one-piece/progress` kèm JWT.
2. **Backend kiểm tra hợp lệ** ([backend/library/http.go](../../internal/backend/library/http.go#L58-L90)):
   - `httpjson.Read` đảm bảo JSON hợp lệ, `DisallowUnknownFields`, ít nhất 1 trường được gửi.
   - Nếu `Status != nil` → kiểm tra enum 3 giá trị.
   - Nếu `CurrentChapter != nil` → kiểm tra `>= 0`, gọi `h.findManga` (gRPC `GetManga`), kiểm tra `<= manga.TotalChapters` (vượt → `400`, catalog tắt → `503`). **Nếu chỉ sửa `Status` thì KHÔNG gọi gRPC!**
3. **Commit nguyên tử vào `users.db`** ([backend/library/store.go](../../internal/backend/library/store.go#L50-L68)):
   - Mở transaction `BeginTx`, chạy `UPDATE ... SET current_chapter = COALESCE(?, current_chapter), status = COALESCE(?, status), updated_at = ?, version = version + 1 WHERE user_id = ? AND manga_id = ? RETURNING ...`.
   - Không có dòng nào → `404 entry_not_found`. Thành công → `tx.Commit()`.
4. **Đẩy sự kiện TCP SAU KHI commit** ([backend/progress/hub.go](../../internal/backend/progress/hub.go#L85-L106)):
   - `Publish()` duyệt `h.sessions` dưới mutex `h.mu`, lọc `UserID == origin.UserID && SessionID != origin.SessionID && ExpiresAt.After(now)`.
   - Đẩy `ProgressEvent` vào channel buffer 16 của TUI B bằng `select/default` (nếu đầy thì kick client chậm để không chặn HTTP handler).
   - Goroutine `write(clientB)` ([progress/hub.go](../../internal/backend/progress/hub.go#L70-L83)) gọi `json.NewEncoder(conn).Encode(event)` (tự gắn ký tự `\n` cuối dòng, write deadline 2s).
5. **TUI A & TUI B đồng bộ UI an toàn:**
   - **TUI A** nhận bản ghi từ chính HTTP `200 OK` response.
   - **TUI B** ([tui/library/tcp.go](../../internal/tui/library/tcp.go#L77-L98)): goroutine `receive()` gom byte stream bằng `frames.ReadSlice('\n')`, unmarshal JSON, đẩy vào UI loop qua `s.queue(...)`.
   - Cả hai đều đi qua `s.accept(entry)` ([tui/library/screen.go](../../internal/tui/library/screen.go#L162-L168)): chỉ nhận khi `entry.Version > previous.Version`.
   - TUI B vẽ lại danh sách (`drawList()`), **chỉ cập nhật form nếu `!s.form.HasFocus()`** (không cướp chữ user đang gõ dở).
6. **Nếu TCP đứt giữa chừng:** `receive()` trả lỗi → trạng thái báo `Disconnected` → `RunTCP` chờ 2s → kết nối lại → gửi `auth` → nhận `auth_ok` → gọi ngay `go s.reload()` (`GET /api/library`) để đồng bộ bù các cập nhật bị lỡ!

---

## Luồng 4: Phát Hành Chapter Mới & Thông Báo UDP (Release Alerts)

```mermaid
sequenceDiagram
    participant TUI as TUI A & B (UDP local socket)
    participant Adm as Admin PowerShell
    participant Gin as Gin Backend (:8080)
    participant Cat as Catalog gRPC (:9092)
    participant CDB as catalog.db
    participant UDP as Backend UDP Server (:9091)

    Note over TUI,UDP: Giai đoạn 1: Đăng ký định kỳ (tự chạy sau khi login)
    TUI->>UDP: {"type":"subscribe","token":"<jwt>"} (mỗi 30s, retry 3s nếu mất ACK)
    Note over UDP: Verify JWT -> lưu subs[remote.String()] TTL=min(90s, exp)
    UDP-->>TUI: {"type":"subscribed","expires_at":"..."}

    Note over Adm,TUI: Giai đoạn 2: Trigger Release
    Adm->>Gin: POST /api/admin/manga/one-piece/release {"total_chapters":1131}<br/>Headers: Bearer JWT + X-Admin-Demo-Key
    Note over Gin: 1) RequireUser() (JWT)<br/>2) Đọc tối đa 16KB body trước (tránh TCP RST)<br/>3) So khớp X-Admin-Demo-Key (sai -> 403)
    Gin->>Cat: UpdateChapters("one-piece", 1131) [gRPC, timeout 2s]
    Cat->>CDB: UPDATE manga SET total_chapters=1131 WHERE id='one-piece' AND total_chapters < 1131
    CDB-->>Cat: RowsAffected = 1 -> SELECT updated manga
    Cat-->>Gin: Manga {id:"one-piece", total_chapters:1131}
    Gin->>UDP: alerts.Publish(manga)
    Note over UDP: Lock -> lọc & xóa subs hết TTL -> copy addresses -> Unlock
    UDP-->>TUI: Best-effort UDP datagram: {"type":"new_chapter","manga_id":"one-piece","chapter":1131}
    Gin-->>Adm: HTTP 200 OK (updated Manga)
    Note over TUI: ReadFromUDP -> QueueUpdateDraw -> alerts.Add() hiển thị trên F4 Alerts
```

### Trace từng bước

1. **Đăng ký UDP ở client** ([tui/notifications/udp.go](../../internal/tui/notifications/udp.go#L18-L76)): mở duy nhất 1 socket `net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4zero})` → gửi `subscribe` → vòng lặp `ReadFromUDP` với `SetReadDeadline(1s)`: nhận `subscribed` thì đánh dấu `acknowledged = true`, mỗi 30s gia hạn lại, nếu chưa nhận ACK sau 3s thì retry.
2. **Tiếp nhận đăng ký ở server** ([backend/alerts/udp.go](../../internal/backend/alerts/udp.go#L60-L93)): `ReadFromUDP` lấy địa chỉ nguồn thật `remote`, verify JWT (lỗi thì **silent drop** chống UDP reflection), tính `expires = min(now + 90s, identity.ExpiresAt)`, lưu `s.subs[remote.String()]`, gửi trả `subscribed`.
3. **Trigger Release** ([backend/releases/http.go](../../internal/backend/releases/http.go#L32-L69)):
   - `tokens.RequireUser()` check JWT (`401`).
   - Đọc JSON body bằng `httpjson.Read` **trước** khi check `X-Admin-Demo-Key` (`403`) để tránh bug TCP Reset với `Connection: close`.
   - Gọi `catalogclient.UpdateChapters` (check tràn `int32`, deadline 2s) → Catalog chạy câu SQL atomic `WHERE id = ? AND total_chapters < ?` ([catalog/store.go](../../internal/catalog/store.go#L127-L147)). Nếu `total <= hiện tại` → `400` và **0 gói UDP được gửi**.
4. **Phát UDP** ([backend/alerts/udp.go](../../internal/backend/alerts/udp.go#L96-L116)): khóa mutex, xóa entry hết TTL (lazy cleanup), copy danh sách `*net.UDPAddr` ra slice, **nhả mutex trước khi gửi mạng**, rồi lặp `WriteToUDP` best-effort tới từng subscriber. TUI nhận được thì đẩy qua `QueueUpdateDraw` hiện lên trang `F4 Alerts`.

---

## Luồng 5: Thảo Luận Phòng Chat Qua WebSocket (Discussion)

```mermaid
sequenceDiagram
    participant Alice as TUI Alice (F3)
    participant Gin as Gin :8080 (/ws)
    participant Hub as Chat Hub (in-memory)
    participant Bob as TUI Bob (general)
    participant Charlie as TUI Charlie (other)

    Note over Alice: Chọn Room="general" -> bấm Join room
    Alice->>Gin: GET /ws (Upgrade: websocket + Authorization: Bearer <jwt>)
    Note over Gin: RequireUser() verify JWT TRƯỚC khi Upgrade!
    Gin->>Hub: upgrader.Upgrade() -> 101 Switching Protocols
    Note over Hub: SetReadLimit(4096), SetReadDeadline(exp), rooms[Alice]="", go write(Alice)
    Alice->>Hub: {"type":"join","room":"general"}
    Hub-->>Alice: {"type":"joined","room":"general"} (TUI xóa read deadline 5s)

    Note over Alice: Gõ "Hello" -> bấm Send
    Alice->>Hub: {"type":"chat","room":"general","text":"Hello"}
    Note over Hub: 1) Check rooms[Alice] == "general"<br/>2) Ghi đè msg.Sender = "alice" từ JWT<br/>3) Broadcast mọi client có room == "general"
    Hub-->>Alice: {"type":"chat","room":"general","sender":"alice","text":"Hello"}
    Hub-->>Bob: {"type":"chat","room":"general","sender":"alice","text":"Hello"}
    Note over Charlie: rooms[Charlie]=="other" -> KHÔNG nhận gì!
```

### Trace từng bước

1. **Bấm `Join room` trên TUI** ([tui/chat/screen.go](../../internal/tui/chat/screen.go#L48-L67)): hủy kết nối WS cũ (nếu có), tạo channel `s.out` (size 8), đẩy trước gói `join` vào `s.out`, bật goroutine `go s.run(...)`.
2. **Bắt tay nâng cấp WS** ([tui/chat/ws.go](../../internal/tui/chat/ws.go#L22-L49) ↔ [backend/bootstrap/app.go](../../internal/backend/bootstrap/app.go#L33-L35)):
   - TUI gửi `GET /ws` kèm header `Authorization: Bearer <jwt>`.
   - Middleware `tokens.RequireUser()` chặn ngay với `401` nếu token lỗi. Hợp lệ mới gọi `app.chat.Handle(...)` ([backend/chat/hub.go](../../internal/backend/chat/hub.go#L29-L54)) để `Upgrade`, giới hạn `ReadLimit(4096)`, đặt `ReadDeadline(user.ExpiresAt)`, chạy `go h.write(c)` riêng cho mỗi client.
3. **Vào phòng & gửi tin** ([backend/chat/hub.go](../../internal/backend/chat/hub.go#L56-L91)):
   - Nhận `join` → gán `h.rooms[c] = msg.Room` → trả `joined`.
   - Nhận `chat` → kiểm tra đã join đúng phòng (`room != "" && msg.Room == room`), độ dài `1–500B`, **ghi đè `msg.Sender = c.username`**, đẩy vào `other.out` của tất cả thành viên cùng phòng qua non-blocking `select/default` (đầy thì kick client chậm).
4. **Khi 1 người thoát:** `conn.ReadJSON` trả lỗi → `defer h.remove(c)` xóa khỏi `h.rooms`, đóng `c.out`, đóng socket. Các thành viên còn lại chat tiếp không gián đoạn.

---

## Luồng 6: Khi Catalog Bị Tắt (Outage) & Khi Khởi Động Lại (Recovery)

```mermaid
flowchart TD
    Stop["Tắt tiến trình cmd/catalog (:9092)"] --> A["TUI gọi Discover Search / Add Manga / Đổi Chapter / Release"]
    Stop --> B["TUI gọi GET /api/library / Đổi Status-only / Chat WS / Login"]

    A --> A1["catalogclient (timeout 2s)"]
    A1 --> A2["OS trả TCP RST (connection refused)<br/>gRPC codes.Unavailable (~3ms)<br/>(Nếu catalog treo -> DeadlineExceeded sau 2s)"]
    A2 --> A3["mapError() -> contract.ErrCatalogUnavailable"]
    A3 --> A4["Gin trả HTTP 503 JSON catalog_unavailable"]
    A4 --> A5["TUI hiện lỗi kiểm soát trên feedback bar (không crash/treo)"]

    B --> B1["Không gọi gRPC!<br/>Chỉ dùng users.db / RAM hubs"]
    B1 --> B2["Vẫn chạy 200 OK & TCP sync bình thường!"]

    Restart["Bật lại cmd/catalog với cùng catalog.db"] --> R1["gRPC channel tự reconnect ở RPC kế tiếp"]
    R1 --> R2["Discover & Release hoạt động lại với đúng tổng chapter đã lưu"]
```

- **Điểm đắt giá cần chỉ rõ trong code:** Ở [backend/library/http.go](../../internal/backend/library/http.go#L74-L87), lời gọi `h.findManga(c, id)` nằm **bên trong** `if input.CurrentChapter != nil`. Vì vậy khi người dùng chỉ đổi `status` (ví dụ `reading` → `completed`), request không chạm gRPC và vẫn thành công `200 OK` lúc catalog đang sập!

---

## Luồng 7: Đăng Xuất (Logout), Chuyển Tài Khoản & Hết Hạn Token (Teardown Flow)

| Sự kiện | Chuyện gì xảy ra tuần tự trong code? |
|---|---|
| **1. Người dùng bấm `Logout`** | `shell.showLogin()` ([shell.go](../../internal/tui/shell/shell.go#L31-L43)) gọi `sessionCancel()`:<br/>• **TCP ([tui/library/tcp.go](../../internal/tui/library/tcp.go#L55)):** `context.AfterFunc` lập tức gọi `conn.Close()` → thoát `receive()` & `RunTCP()`; server nhận `EOF` ở `frames.ReadByte()` và xóa session.<br/>• **WebSocket ([tui/chat/ws.go](../../internal/tui/chat/ws.go#L35)):** `context.AfterFunc` gọi `conn.Close()` → dừng `run()` & `writeMessages()`; server xóa khỏi phòng chat.<br/>• **UDP ([tui/notifications/udp.go](../../internal/tui/notifications/udp.go#L34-L44)):** tối đa trong 1s (`SetReadDeadline(1s)`) thấy `ctx.Err() != nil` → thoát vòng lặp → `defer send("unsubscribe")` gửi gói hủy kèm JWT → server verify khớp `(remote, userID, sessionID)` rồi xóa khỏi `subs` → `defer conn.Close()`.<br/>• **UI Guard:** mọi callback đang chờ trong `QueueUpdateDraw` đều kiểm tra `if ctx.Err() == nil` nên không bao giờ rò dữ liệu của tài khoản cũ sang tài khoản mới. |
| **2. JWT hết hạn sau 8 giờ** | • **HTTP & WS mới:** `tokens.RequireUser()` trả `401`.<br/>• **TCP đang mở:** server chạm `SetReadDeadline(user.ExpiresAt)` ở `frames.ReadByte()` → đóng socket; TUI tự reconnect gửi token hết hạn → server trả `{"type":"auth_rejected"}` → TUI dừng vòng lặp reconnect và hiện `"Sign in again"`.<br/>• **WS đang mở:** server chạm `SetReadDeadline(user.ExpiresAt)` ở `ReadJSON` → đóng socket → TUI báo `"Chat disconnected"`.<br/>• **UDP:** server hết hạn đúng lúc `min(now+90s, user.ExpiresAt)` và bỏ qua mọi gói gia hạn dùng token hết hạn. |

---

## Mẹo "Chỉ Code Trong 3 Giây" Khi Thầy Hỏi Bất Kỳ Luồng Nào

Nếu thầy hỏi *"Chỗ này code nằm ở đâu?"*, nhớ ngay **bản đồ 8 file xương sống**:

| Thầy hỏi về... | Mở ngay file này |
|---|---|
| Khởi động toàn bộ backend & gắn port/route | [cmd/backend/main.go](../../cmd/backend/main.go) & [internal/backend/bootstrap/app.go](../../internal/backend/bootstrap/app.go) |
| Đăng ký, đăng nhập, bcrypt, JWT & `sid` | [internal/backend/accounts/http.go](../../internal/backend/accounts/http.go) & [token.go](../../internal/backend/accounts/token.go) |
| Lưu tiến độ, `COALESCE`, `version + 1` | [internal/backend/library/http.go](../../internal/backend/library/http.go) & [store.go](../../internal/backend/library/store.go) |
| TCP framing `\n`, lọc same-account, slow consumer | [internal/backend/progress/hub.go](../../internal/backend/progress/hub.go) & [internal/tui/library/tcp.go](../../internal/tui/library/tcp.go) |
| UDP subscribe/TTL 90s/renew 30s & release 403 fix | [internal/backend/alerts/udp.go](../../internal/backend/alerts/udp.go) & [internal/backend/releases/http.go](../../internal/backend/releases/http.go) |
| WebSocket upgrade, chống spoof sender, room isolation | [internal/backend/chat/hub.go](../../internal/backend/chat/hub.go) & [internal/tui/chat/ws.go](../../internal/tui/chat/ws.go) |
| gRPC contract, deadline 2s, error map, atomic chapter SQL | [proto/catalog.proto](../../proto/catalog.proto), [catalogclient/client.go](../../internal/backend/catalogclient/client.go), [catalog/store.go](../../internal/catalog/store.go) |
| Vòng đời TUI, phím tắt `F1–F6`, cleanup khi Logout | [internal/tui/shell/shell.go](../../internal/tui/shell/shell.go) & [internal/tui/library/screen.go](../../internal/tui/library/screen.go) |
