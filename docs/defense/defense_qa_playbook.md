# Bộ Câu Hỏi Phản Biện & Đáp Án Chuẩn — MangaHub (Group 13, IT096IIU)

> [!IMPORTANT]
> **Vai trò mô phỏng:** Giảng viên môn **Netcentric Programming (IT096IIU)** trực tiếp đọc báo cáo [Nguyễn Xuân An_Đặng Nguyễn Nhật Vy_Group13.pdf](../../Nguyễn%20Xuân%20An_Đặng%20Nguyễn%20Nhật%20Vy_Group13.pdf), xem slide [MangaHub-Group13-Defense-EN.pptx](../../MangaHub-Group13-Defense-EN.pptx) và mở thẳng mã nguồn trong IDE để hỏi vặn hai thành viên (**Nguyễn Xuân An** và **Đặng Nguyễn Nhật Vy**).
>
> **Cấu trúc buổi review theo spec môn học:** Demo trực tiếp (~7 phút) → Hỏi đáp kỹ thuật & hỏi chéo (~3 phút) → Yêu cầu chỉnh sửa/debug nhỏ tại chỗ (~2–5 phút).

---

## Phần 0: 5 "Điểm Lệch / Điểm Nhạy Cảm" Thầy Rất Dễ Soi Ngay Đầu Buổi

Trước khi vào phần chuyên môn, giảng viên đọc kỹ report và slide sẽ **chú ý ngay** những điểm sau. Bạn nên nắm trước để sửa kịp (nếu chưa chốt slide) hoặc trả lời cực kỳ bình tĩnh, thẳng thắn:

| # | Điểm thầy sẽ soi | Nguồn phát hiện | Cách xử lý / Trả lời thông minh |
|---|---|---|---|
| **1** | **Slide trích dẫn "Appendix K" và "Appendices A–M"**, nhưng bản PDF nộp chỉ có **15 trang với Appendices A, B, C**. | Slide 13 (`Reported · Appendix K`), Slide 21 (`Appendices A–M`) vs Report PDF (15 trang, chỉ có Appendix A–C) | Nếu kịp sửa slide trước lúc thuyết trình: sửa lại thành `Appendix C` và `Appendices A–C`. Nếu thầy hỏi ngay lúc chấm: thừa nhận thẳng rằng bản nháp trước dài 20 trang (commit `1936cf7`), sau đó nhóm rút gọn thành bản 15 trang cô đọng đúng format nộp nên còn sót chữ `Appendix K` / `A–M` trên slide, toàn bộ nội dung kiểm chứng nằm ở **Section 3 & Appendix C**. |
| **2** | **Báo cáo ghi mới test trên 1 máy Windows** (*"The two-device LAN rehearsal is pending"*). | Report Section 4 (tr. 7), Appendix B (tr. 10), Slide 13 | Không bao giờ nói dối là đã test 2 máy nếu trong báo cáo ghi chưa. Trả lời rõ: *"Kết quả ghi trong báo cáo là số liệu đo trung thực trên 1 máy Windows với 3 process riêng và real loopback sockets. Nhóm đã thiết kế cấu hình LAN IP sẵn trong `README.md` và hôm nay sẵn sàng demo 2 máy qua LAN (hoặc fallback 1 host nếu Wi-Fi trường chặn client isolation)."* |
| **3** | **Screenshot Figure 5 (Appendix A, tr. 8) ở My Library hiện `one-piece` thay vì `One Piece`**. | Report tr. 8 (Figure 5) & [screen.go](../../internal/tui/library/screen.go#L179-L185) | Đây là **thiết kế có chủ đích**, không phải bug! Giải thích: backend `user_library` chỉ lưu `manga_id` để giữ ranh giới dữ liệu độc lập với Catalog. Session 1 gọi `Add()` từ Discover nên cache được `titles["one-piece"] = "One Piece"` trong RAM; còn Session 2 nhận `progress_updated` qua TCP hoặc load từ `GET /api/library` nên fallback sang `manga_id` để đảm bảo **My Library vẫn hoạt động ngay cả khi Catalog bị sập**. |
| **4** | **Package `internal/catalog` không có file `*_test.go` riêng**. | Cây thư mục `internal/catalog/` (chỉ có `seed.go`, `service.go`, `store.go`) | Thừa nhận điểm thiếu này một cách chuyên nghiệp: nhóm đã test `catalog` gián tiếp qua **separate-process live probe** (khởi chạy thật `cmd/catalog` + `cmd/backend`) và test client mapping ở [client_test.go](../../internal/backend/catalogclient/client_test.go). Nếu cải thiện, sẽ thêm unit test riêng cho `internal/catalog/store.go` (seed idempotency, atomic `UpdateChapters`). |
| **5** | **AI Use Record (Section 4) & Hỏi chéo An ↔ Vy**. | Report tr. 7 | Thầy chắc chắn sẽ hỏi **An** về gRPC/UDP và hỏi **Vy** về TCP framing/JWT/WebSocket để đảm bảo cả hai đều thực sự hiểu code chứ không chỉ copy từ AI. Cả hai bắt buộc phải đọc kỹ toàn bộ bộ Q&A dưới đây! |

---

## Phần 1: Kiến Trúc Hệ Thống, Tách Process & Data Ownership

### Câu 1.1: Tại sao nhóm tách thành 3 tiến trình Go độc lập (`cmd/tui`, `cmd/backend`, `cmd/catalog`) và 2 file SQLite riêng (`users.db`, `catalog.db`) thay vì làm 1 server + 1 database cho đơn giản?
- **Ý đồ thầy:** Kiểm tra hiểu biết về **service boundary**, **fault isolation** (cô lập lỗi) và **data ownership**.
- **Đáp án chuẩn:**
  1. **Tách biệt quyền sở hữu dữ liệu (Data Ownership):** [cmd/backend/main.go](../../cmd/backend/main.go) chỉ sở hữu `users.db` (tài khoản, mật khẩu hash, tiến độ đọc). [cmd/catalog/main.go](../../cmd/catalog/main.go) chỉ sở hữu `catalog.db` (metadata manga và tổng số chapter). Không tiến trình nào được chạm trực tiếp vào file SQLite của tiến trình kia — mọi giao tiếp đều đi qua contract gRPC ([catalog.proto](../../proto/catalog.proto)).
  2. **Cô lập lỗi (Fault Isolation / Graceful Degradation):** Khi tiến trình `catalog` bị sập hoặc bảo trì, người dùng vẫn đăng nhập được, xem được `My Library` (`GET /api/library`), cập nhật được trạng thái đọc (`status`-only edit), và chat WebSocket bình thường; chỉ các tính năng cần catalog (Discover search, thêm manga mới, đổi chapter cần kiểm tra giới hạn) mới trả lỗi có kiểm soát `HTTP 503`.
  3. **Khả năng mở rộng & thay thế độc lập:** Có thể thay thế `catalog` bằng database khác (Postgres) hoặc triển khai lên máy khác mà không đổi logic backend, miễn giữ đúng `.proto`.

### Câu 1.2: Trong `schema.sql`, bảng `user_library` có `FOREIGN KEY` tới `users(id)`, nhưng cột `manga_id` lại KHÔNG có khóa ngoại sang bảng `manga`. Vậy làm sao đảm bảo tính toàn vẹn tham chiếu (Referential Integrity)?
- **Ý đồ thầy:** Kiểm tra tư duy hệ thống phân tán / microservice khi không thể dùng SQL Foreign Key xuyên database.
- **Đáp án chuẩn:**
  - Trong [schema.sql](../../internal/backend/store/schema.sql#L8-L16), vì bảng `manga` nằm ở một tiến trình và một file SQLite khác (`catalog.db`), SQLite không thể đặt `FOREIGN KEY` xuyên tiến trình.
  - Thay vào đó, nhóm đảm bảo tính toàn vẹn ở **tầng ứng dụng (Application-level Integrity)**:
    - Trước khi thêm vào thư viện (`POST /api/library`) trong [internal/backend/library/http.go](../../internal/backend/library/http.go#L43-L45), backend bắt buộc gọi gRPC `GetManga(ctx, id)`. Nếu catalog báo `NotFound` → trả `404`, từ chối chèn vào `user_library`.
    - Trước khi đổi `current_chapter` (`PUT /api/library/:mangaId/progress`), backend gọi lại `GetManga` để kiểm tra `0 <= chapter <= manga.TotalChapters`.
  - Đồng thời catalog không có thao tác xóa manga và chỉ cho phép `total_chapters` tăng đơn điệu, nên `manga_id` và `current_chapter` đã lưu luôn hợp lệ.

### Câu 1.3: Tại sao trong mô hình demo 2 máy, tiến trình Catalog gRPC chỉ chạy trên `127.0.0.1:9092` (loopback) trên máy An chứ không mở ra LAN?
- **Ý đồ thầy:** Kiểm tra hiểu biết về network exposure, attack surface và internal vs external interface.
- **Đáp án chuẩn:**
  - Trong kiến trúc MangaHub, TUI client **không bao giờ** gọi trực tiếp tới Catalog; chỉ có Gin backend là client duy nhất của gRPC Catalog.
  - Vì Gin backend và Catalog đều chạy trên máy Host A (máy An), binding Catalog vào `127.0.0.1:9092` giúp:
    1. **Giảm bề mặt tấn công (Attack Surface):** Do gRPC nội bộ đang dùng `insecure.NewCredentials()` ([client.go](../../internal/backend/catalogclient/client.go#L25)) và chưa gắn lớp auth riêng trên gRPC, để loopback đảm bảo máy bên ngoài trên LAN không thể gọi trực tiếp `UpdateChapters` vượt mặt xác thực JWT + `X-Admin-Demo-Key` của Gin.
    2. **Giảm độ phức tạp firewall:** Máy Host A chỉ cần mở 3 cổng LAN (`8080/TCP`, `9090/TCP`, `9091/UDP`).
  - **Follow-up thầy có thể hỏi:** *"Nếu phải tách Catalog sang một máy thứ 3 thì em phải đổi gì?"* → Đổi `CATALOG_ADDR` sang IP máy 3 và bắt buộc bật **TLS / mTLS** (thay `insecure.NewCredentials()`) để mã hóa và xác thực backend trước khi cho gọi `UpdateChapters`.

### Câu 1.4: Trạng thái nào được lưu xuống đĩa (Persistent) và trạng thái nào chỉ giữ trên RAM (In-memory)? Nếu backend restart đột ngột thì chuyện gì xảy ra với từng giao thức?
- **Ý đồ thầy:** Kiểm tra phân biệt durable state vs ephemeral session state và cơ chế phục hồi.
- **Đáp án chuẩn:**
  - **Persistent (SQLite):**
    - `users.db`: tài khoản (`users`) và thư viện + tiến độ + `version` (`user_library`).
    - `catalog.db`: 30 đầu truyện seed và các lần nâng `total_chapters`.
  - **In-memory (mất khi restart backend):**
    - Danh sách kết nối TCP đang online (`progress.Hub.sessions`).
    - Danh sách phòng chat WebSocket & nội dung tin nhắn (`chat.Hub.rooms`, không lưu lịch sử chat).
    - Danh sách đăng ký nhận thông báo UDP (`alerts.Server.subs`).
  - **Khi backend restart:**
    - **HTTP:** JWT là stateless ký bằng `JWT_SECRET`. Nếu restart giữ cùng `JWT_SECRET` và `USERS_DB_PATH`, token cũ còn hạn vẫn dùng tiếp được ngay.
    - **TCP:** Client phát hiện EOF/đứt kết nối, tự reconnect sau mỗi 2s ([tcp.go](../../internal/tui/library/tcp.go#L45)), gửi lại `auth` frame và tự gọi `GET /api/library` để đồng bộ lại toàn bộ trạng thái mới nhất.
    - **UDP:** Client tự gửi lại gói `subscribe` mỗi 30s ([udp.go](../../internal/tui/notifications/udp.go#L39)), nên sau tối đa 30s (hoặc khi đăng nhập lại) sẽ tự khôi phục subscription trên server mới!
    - **WebSocket:** Client hiển thị `"Chat disconnected. Select Join room to try again."` và người dùng bấm `Join room` để kết nối lại.

### Câu 1.5: Tại sao không khởi động backend bằng `gin.Default()` mà dùng `gin.New()` + `gin.Recovery()`?
- **Ý đồ thầy:** Kiểm tra xem sinh viên có thực sự hiểu từng dòng trong [app.go](../../internal/backend/bootstrap/app.go#L22-L23) không.
- **Đáp án chuẩn:**
  - `gin.Default()` tự động gắn cả `Logger()` và `Recovery()`. Dùng `gin.New()` + `gin.Recovery()` giúp:
    1. Giữ cơ chế bắt `panic` (`Recovery`) để một lỗi bất ngờ ở 1 HTTP request không làm sập toàn bộ tiến trình backend (vốn đang giữ cả TCP, UDP và WebSocket).
    2. Tránh `gin.Logger()` làm nhiễu output khi chạy bộ 15 test tự động và giữ log gọn gàng theo chủ đích của server.

### Câu 1.6: Khi bấm `Ctrl+C` tắt `cmd/backend` hoặc `cmd/catalog`, tiến trình tắt đột ngột hay Graceful Shutdown?
- **Ý đồ thầy:** Kiểm tra kỹ năng quản lý vòng đời tiến trình mạng.
- **Đáp án chuẩn:**
  - Cả hai đều xử lý **Graceful Shutdown** qua `signal.NotifyContext(context.Background(), os.Interrupt)`:
    - Ở [cmd/backend/main.go](../../cmd/backend/main.go#L72-L83): gọi `server.Shutdown` với timeout 3 giây để hoàn tất các HTTP request đang chạy dở, sau đó các lệnh `defer` lần lượt đóng `tcpListener`, `httpListener`, `udp.Close()`, `app.Close()` (đóng mọi TCP/WS client), `catalog.Close()` và `db.Close()`.
    - Ở [cmd/catalog/main.go](../../cmd/catalog/main.go#L38-L43): gọi `server.GracefulStop()` để hoàn tất các RPC đang xử lý rồi mới đóng `db.Close()`.

---

## Phần 2: So Sánh 5 Giao Thức Mạng (Trọng Tâm Môn Netcentric!)

### Câu 2.1: Tại sao lại dùng tới 5 giao thức khác nhau? Nếu dùng HTTP Polling cho tiến độ đọc và WebSocket cho tất cả các luồng push thì có tốt hơn không?
- **Ý đồ thầy:** Đánh giá tư duy **protocol-to-workload fit** (chọn đúng giao thức cho đúng bản chất lưu lượng).
- **Đáp án chuẩn:**
  - **Không dùng HTTP Polling cho Progress Sync:** Polling tạo request dư thừa liên tục khi user không đọc truyện (lãng phí băng thông, CPU, SQLite read) hoặc có độ trễ lớn nếu tăng chu kỳ poll. Một kết nối **TCP dài hạn** cho phép server push ngay khi commit với độ trễ gần như bằng 0.
  - **Phân tách TCP (Progress Sync) và WebSocket (Room Chat):**
    - Progress sync là luồng **server-push 1 chiều** sau bước auth; dùng raw TCP giúp kiểm soát framing nhẹ gọn (NDJSON — newline-delimited JSON) mà không cần overhead framing/masking của WebSocket và tách biệt fault domain với chat.
    - Chat là tương tác **hai chiều bất đồng bộ (full-duplex)** (vừa gõ gửi vừa nhận tin từ nhiều người); WebSocket có sẵn **message framing** ở tầng giao thức (không cần tự tách newline), dùng chung cổng `8080` qua HTTP Upgrade, rất hợp với room messaging.
  - **UDP cho Release Alerts:** Tin báo ra chapter mới là gói tin nhỏ (< 200 bytes), tần suất thấp, mang tính **broadcast/fan-out** tới nhiều client mà không cần giữ trạng thái TCP connection dài hạn cho hàng loạt client chỉ ngồi chờ alert. Mất 1 datagram không làm sai lệch dữ liệu gốc vì `catalog.db` mới là source of truth.
  - **gRPC cho Backend ↔ Catalog:** Giao tiếp service-to-service cần **hợp đồng định kiểu chặt (Protobuf)**, sinh mã tự động giảm lỗi tích hợp giữa hai thành viên, hỗ trợ **deadline propagation** và multiplex trên HTTP/2 tốt hơn REST/JSON rời rạc.

### Câu 2.2: So sánh cách xử lý ranh giới thông điệp (Message Framing) giữa 4 giao thức: HTTP, TCP, UDP và WebSocket trong dự án của em?
- **Ý đồ thầy:** Kiểm tra kiến thức nền tảng tầng Transport vs Application.
- **Đáp án chuẩn:**
  - **Raw TCP** là **byte stream liên tục**, không có khái niệm gói tin (1 lệnh `Write` có thể bị tách thành nhiều `Read`, hoặc 2 `Write` bị gộp lại thành 1 `Read`). Do đó nhóm tự định nghĩa ứng dụng framing bằng **ký tự xuống dòng `\n` (NDJSON)** ở [progress/hub.go](../../internal/backend/progress/hub.go#L53) và [tui/library/tcp.go](../../internal/tui/library/tcp.go#L62).
  - **UDP** là **message/datagram-oriented**: mỗi lần `WriteToUDP` tương ứng đúng 1 datagram nhận được qua `ReadFromUDP`, nên mỗi JSON object nằm gọn trong 1 datagram (không cần delimiter `\n`, chỉ cần đảm bảo kích thước nhỏ hơn buffer 2048 bytes và tốt nhất nhỏ hơn MTU ~1500 bytes).
  - **WebSocket** chạy trên TCP nhưng bản thân giao thức WebSocket (RFC 6455) đã có sẵn **frame header (opcode + payload length)** nên `ReadJSON`/`WriteJSON` của Gorilla WebSocket tự tách từng message trọn vẹn.
  - **HTTP/1.1** dùng `\r\n\r\n` tách header và dùng `Content-Length` (hoặc chunked encoding) để biết điểm kết thúc body.

### Câu 2.3: Tại sao dự án dùng HTTP để ghi tiến độ (`PUT /api/library/:id/progress`) rồi mới đẩy sự kiện qua TCP, thay vì cho TUI gửi trực tiếp lệnh cập nhật tiến độ lên socket TCP?
- **Ý đồ thầy:** Kiểm tra mẫu kiến trúc **Command over HTTP + Event Fan-out over TCP**.
- **Đáp án chuẩn:**
  1. **Phản hồi tức thì & mã lỗi rõ ràng cho người gửi:** Giao dịch HTTP request–response trả ngay status code chuẩn (`200`, `400`, `401`, `404`, `503`) cùng bản ghi `LibraryEntry` đã commit kèm `version` mới cho chính TUI khởi tạo.
  2. **Đơn giản hóa giao thức TCP:** Socket TCP chỉ làm đúng 1 nhiệm vụ: auth 1 lần rồi nhận luồng push 1 chiều từ server, tránh phải tự thiết kế cơ chế correlation ID / request-response / retry phức tạp trên raw TCP.
  3. **Tránh trùng lặp validation:** Logic kiểm tra JWT, kiểm tra catalog gRPC và transaction SQLite tập trung tại một điểm duy nhất là HTTP handler.

### Câu 2.4: Nếu mất gói tin hoặc rớt mạng đột ngột, cơ chế xử lý lỗi ở từng giao thức khác nhau thế nào?
- **Đáp án chuẩn:**
  - **HTTP:** Client đặt timeout 5s ([http_client.go](../../internal/contract/http_client.go#L22)), trả lỗi rõ lên thanh feedback của TUI; người dùng có thể bấm lại mà không làm hỏng dữ liệu cũ.
  - **TCP:** Mạng tự retransmit gói mất trong khi sống; nếu đứt hẳn kết nối, TUI tự reconnect sau 2s và gọi `GET /api/library` để kéo lại toàn bộ trạng thái bị lỡ.
  - **UDP:** Mất gói `subscribe` hoặc `subscribed` ACK → TUI retry mỗi 3s ([notifications/udp.go](../../internal/tui/notifications/udp.go#L68)). Mất gói `new_chapter` → chấp nhận **best-effort**, không replay; người dùng xem lại tổng chapter chuẩn trong Discover (gRPC → `catalog.db`).
  - **WebSocket:** Phát hiện đứt qua `ReadJSON` error hoặc `WriteDeadline` 2s; server xóa client khỏi room để người khác chat tiếp; TUI báo `Disconnected` để người dùng bấm `Join room` kết nối lại.
  - **gRPC:** Bounded deadline (`CATALOG_RPC_TIMEOUT`, mặc định 2s); lỗi kết nối/timeout ánh xạ sang HTTP `503 Service Unavailable`.

### Câu 2.5: Các giao thức trong dự án có chạy qua TLS/mã hóa không? Nếu triển khai thật ra Internet thì em phải nâng cấp gì?
- **Ý đồ thầy:** Kiểm tra nhận thức bảo mật mạng thực tế.
- **Đáp án chuẩn:**
  - Hiện tại đây là bản demo chạy trên loopback / private LAN nên chưa bật TLS (HTTP, WS, TCP thuần, UDP thuần, gRPC `insecure`).
  - **Rủi ro nếu đưa ra mạng công cộng:** Mật khẩu khi login/register, JWT trong `Authorization` header, TCP auth frame và UDP subscribe datagram đều đi dạng **plaintext** → dễ bị nghe lén (sniffing) hoặc MITM.
  - **Cách nâng cấp lên Production:**
    - HTTP & WebSocket → **HTTPS / WSS** (TLS 1.3 hoặc đặt sau reverse proxy như Nginx/Caddy).
    - Raw TCP → bọc bằng **`crypto/tls`** (`tls.Listen` / `tls.Dial`).
    - UDP → dùng **DTLS** (hoặc chuyển sang cơ chế có mã hóa/HMAC hoặc SSE/Push service có TLS).
    - gRPC → bật **mTLS** bằng `credentials.NewTLS(...)` nếu tách Catalog sang máy chủ riêng.

---

## Phần 3: HTTP REST, Bảo Mật, Xác Thực JWT & SQLite

### Câu 3.1: Giải thích lỗi `Connection: close` gây TCP Reset ở `POST /api/admin/manga/:id/release` mà nhóm ghi trong Section 4 của Report! Tại sao đọc body trước khi trả 403 lại sửa được?
- **Ý đồ thầy:** Đây là **defect thực tế cực hay** được nhóm nêu trong Report (tr. 7) — thầy 99% sẽ hỏi sâu để xem nhóm có thực sự hiểu cơ chế TCP/HTTP đằng sau không!
- **Đáp án chuẩn:**
  - **Triệu chứng:** Khi client gửi `POST /api/admin/manga/one-piece/release` với `X-Admin-Demo-Key` sai và header `Connection: close` (đặc biệt khi headers và body gửi tách biệt trên Windows), client bị lỗi **TCP Connection Reset (`WSAECONNRESET`)** thay vì nhận được phản hồi JSON `403`.
  - **Nguyên nhân gốc ở tầng TCP/HTTP:** Handler cũ kiểm tra `X-Admin-Demo-Key` và trả `403` ngay **trước khi đọc phần request body** mà client đang gửi. Khi Go `net/http` server trả response với `Connection: close` và đóng socket trong khi trong **TCP receive buffer của OS vẫn còn dữ liệu chưa đọc** từ client (hoặc body client vừa gửi tới sau khi server đóng), TCP stack (đặc biệt rất rõ trên Windows) gửi ngược gói **TCP RST** cho client. Gói RST đó xóa sổ dữ liệu `403` chưa kịp đọc ở phía client!
  - **Cách sửa trong [releases/http.go](../../internal/backend/releases/http.go#L35-L42):** Luôn gọi `readErr := httpjson.Read(c, &input)` (đã giới hạn an toàn `16 KB` bằng `http.MaxBytesReader`) để rút sạch request body trước khi kiểm tra `DemoKey` và trả `403`.
  - **Regression test:** [TestWrongAdminKeyReturnsJSONWithConnectionClose](../../internal/backend/releases/http_test.go#L34-L81) cố tình gửi HTTP header trước qua raw TCP socket, đợi 150ms xác nhận server **không trả sớm / không đóng sớm**, rồi mới gửi body và kiểm tra nhận đủ JSON `403` `admin_key_required`.

### Câu 3.2: Tại sao hàm `httpjson.Read` lại dùng `http.MaxBytesReader(..., 16*1024)`, `DisallowUnknownFields()`, và gọi `decoder.Decode(new(any))` thêm lần thứ 2?
- **Ý đồ thầy:** Đọc code [internal/backend/httpjson/json.go](../../internal/backend/httpjson/json.go#L13-L24) để kiểm tra trình độ lập trình phòng thủ (defensive coding).
- **Đáp án chuẩn:**
  1. `http.MaxBytesReader(..., 16*1024)`: Giới hạn request body tối đa 16 KB, chống tấn công **Memory Exhaustion / DoS** bằng payload khổng lồ (đặc biệt quan trọng vì release handler đọc body trước khi check admin key).
  2. `decoder.DisallowUnknownFields()`: Từ chối ngay bất kỳ trường JSON lạ nào không thuộc contract — vừa bắt lỗi typo của client, vừa chống **parameter tampering / Mass Assignment** (ví dụ kẻ tấn công cố chèn `{"user_id": 1, "current_chapter": 2}` như đã test trong [app_test.go](../../internal/backend/bootstrap/app_test.go#L156) sẽ bị trả `400`).
  3. `decoder.Decode(new(any)) != io.EOF`: Đảm bảo body chỉ chứa **đúng 1 JSON object duy nhất**, không cho phép gửi rác hoặc nối 2 JSON object phía sau (`{"a":1}{"b":2}`).

### Câu 3.3: Tại sao mật khẩu giới hạn độ dài `6–72 bytes` và dùng `bcrypt` chứ không dùng `SHA-256`?
- **Ý đồ thầy:** Kiểm tra hiểu biết về mật mã học ứng dụng và đặc thù thuật toán `bcrypt`.
- **Đáp án chuẩn:**
  - **Tại sao không dùng SHA-256:** SHA-256 là hàm băm nhanh (tính hàng tỷ hash/giây trên GPU) và không tự gắn salt → dễ bị brute-force / rainbow table nếu lộ file `users.db`. `bcrypt` có **salt ngẫu nhiên cho từng mật khẩu** và **cost factor** (`bcrypt.DefaultCost = 10`, làm chậm tính toán có chủ đích) chống brute-force.
  - **Tại sao tối đa 72 bytes ([accounts/http.go](../../internal/backend/accounts/http.go#L31)):** Thuật toán Blowfish bên trong `bcrypt` chỉ xử lý tối đa **72 bytes** đầu vào; thư viện `golang.org/x/crypto/bcrypt` trả lỗi `bcrypt.ErrPasswordTooLong` nếu mật khẩu vượt quá 72 bytes. Nhóm validate rõ ngay tầng HTTP để trả `400 Bad Request` thân thiện thay vì để lọt thành `500 Internal Server Error`.

### Câu 3.4: Mở `internal/backend/accounts/token.go`: Tại sao phải ép `len(secret) >= 32` và truyền `jwt.WithValidMethods([]string{"HS256"})`, `WithIssuer`, `WithExpirationRequired`?
- **Ý đồ thầy:** Kiểm tra kiến thức lỗ hổng JWT phổ biến (OWASP).
- **Đáp án chuẩn (xem [token.go](../../internal/backend/accounts/token.go#L24-L64)):**
  - `len(secret) >= 32`: Thuật toán HMAC-SHA256 cần khóa tối thiểu 256 bit (32 bytes) để đảm bảo đủ entropy, tránh secret yếu dễ bị offline brute-force.
  - `jwt.WithValidMethods([]string{"HS256"})`: Chặn **Algorithm Confusion Attack** (ví dụ kẻ tấn công sửa header JWT thành `alg: none` hoặc chuyển sang thuật toán khác để vượt qua kiểm tra chữ ký).
  - `jwt.WithIssuer("mangahub")` và `jwt.WithExpirationRequired()`: Đảm bảo token đúng do MangaHub cấp và bắt buộc phải có trường `exp` (không chấp nhận token vô thời hạn).
  - Ngoài ra, token còn chứa **`sid` (16 random bytes từ `crypto/rand`)**: mỗi lần đăng nhập sinh 1 `SessionID` mới duy nhất. Đây là chìa khóa để TCP hub phân biệt **2 tab/2 máy cùng đăng nhập 1 tài khoản Alice**!

### Câu 3.5: Trong `accounts/http.go` hàm `Login`, nếu username không tồn tại, code có chạy `bcrypt` không? Và khi user bấm Logout, JWT cũ có bị vô hiệu hóa ngay trên server không?
- **Ý đồ thầy:** Hỏi xoáy vào 2 giới hạn bảo mật thực tế của thiết kế hiện tại.
- **Đáp án chuẩn (thẳng thắn + chỉ ra cách khắc phục):**
  1. **Về Login timing:** Trong [accounts/http.go](../../internal/backend/accounts/http.go#L72-L77), cả trường hợp `sql.ErrNoRows` và sai mật khẩu đều trả cùng `HTTP 401` và cùng thông báo `"Incorrect username or password."` (chống user enumeration theo response). Tuy nhiên khi user không tồn tại thì nhánh `err != nil` short-circuit nên không chạy `bcrypt`, về lý thuyết có chênh lệch thời gian phản hồi (~50–100ms). Để chống timing attack tuyệt đối ở production, sẽ so sánh với một dummy bcrypt hash khi không tìm thấy user.
  2. **Về Logout / Revocation:** Do JWT mang tính stateless và nhóm không lưu session table/Redis denylist trên server, bấm **Logout** ở TUI sẽ hủy `sessionContext`, đóng ngay TCP/WS, gửi UDP `unsubscribe` và xóa token khỏi bộ nhớ client. Nếu token từng bị đánh cắp trước đó, nó vẫn hợp lệ đến khi hết `exp` (8 giờ). Để hỗ trợ thu hồi tức thì ở production, sẽ thêm bảng/Redis **revoked `sid` denylist** hoặc dùng **short-lived access token (15 phút) + refresh token**.

### Câu 3.6: Trong `store.go` của cả hai database, tại sao nhóm lại đặt `db.SetMaxOpenConns(1)` và `_busy_timeout=5000`? Tại sao `users.db` có `_foreign_keys=on` còn `catalog.db` không có?
- **Ý đồ thầy:** Kiểm tra hiểu biết về SQLite concurrency trong Go (`database/sql`).
- **Đáp án chuẩn (xem [store.go](../../internal/backend/store/store.go#L30-L36) & [catalog/store.go](../../internal/catalog/store.go#L43-L49)):**
  - SQLite chỉ cho phép **1 writer tại một thời điểm**. Trong Go, `database/sql` mặc định mở nhiều connection song song; nếu nhiều goroutine cùng mở transaction ghi đồng thời trên SQLite rất dễ văng lỗi `SQLITE_BUSY: database is locked`.
  - `db.SetMaxOpenConns(1)` biến connection pool thành một hàng đợi tuần tự hóa (serialize) các thao tác ghi ngay trong Go, kết hợp `_busy_timeout=5000` (chờ tối đa 5s nếu có tiến trình khác lock tạm) giúp test concurrent writes ([TestConcurrentProgressKeepsIncreasingVersions](../../internal/backend/bootstrap/tui_test.go#L320-L351)) luôn ổn định không lỗi lock.
  - `users.db` có quan hệ `user_library.user_id REFERENCES users(id)` và SQLite mặc định **tắt** kiểm tra khóa ngoại trên mỗi kết nối mới nên bắt buộc bật `_foreign_keys=on`. Còn `catalog.db` chỉ có 1 bảng `manga` độc lập nên không cần.
  - **Follow-up thầy:** *"Vậy `SetMaxOpenConns(1)` có làm nghẽn khi đọc song song nhiều không?"* → Đúng, với lưu lượng lớn ở production nên bật **WAL mode (`_journal_mode=WAL`)** và tách read pool / write pool (hoặc chuyển sang PostgreSQL). Với phạm vi local/LAN demo thì `SetMaxOpenConns(1)` là lựa chọn đơn giản và an toàn nhất.

### Câu 3.7: Tại sao khi đăng ký user hoặc thêm manga vào thư viện, nhóm dùng `INSERT ... ON CONFLICT DO NOTHING` rồi kiểm tra `RowsAffected() == 0` thay vì `SELECT` kiểm tra tồn tại trước rồi mới `INSERT`?
- **Ý đồ thầy:** Kiểm tra hiểu biết về **TOCTOU (Time-of-Check to Time-of-Use) race condition**.
- **Đáp án chuẩn:**
  - Nếu làm `SELECT` trước rồi mới `INSERT`, hai request đồng thời có thể cùng thấy "chưa tồn tại" rồi cùng chạy `INSERT` → request thứ hai vỡ lỗi `UNIQUE constraint failed` (dễ thành `500` nếu không parse mã lỗi riêng của từng driver SQLite).
  - Dùng `ON CONFLICT(...) DO NOTHING` ([accounts/http.go](../../internal/backend/accounts/http.go#L49-L63), [library/store.go](../../internal/backend/library/store.go#L35-L47)) là thao tác **atomic ở tầng DB**: kiểm tra `RowsAffected() == 0` trả về chính xác `409 Conflict` mà không phụ thuộc chuỗi lỗi đặc thù của driver SQLite.

### Câu 3.8: Trong `releases/http.go`, việc kiểm tra `X-Admin-Demo-Key` có lỗ hổng gì không? Tại sao route này vẫn phải đi qua `tokens.RequireUser()`?
- **Đáp án chuẩn:**
  - Route `POST /api/admin/manga/:id/release` dùng cơ chế **2 lớp bảo vệ** ([releases/http.go](../../internal/backend/releases/http.go#L29-L41)): trước hết phải có **JWT hợp lệ** (`401` nếu thiếu/sai), sau đó phải có **`X-Admin-Demo-Key`** khớp với env `ADMIN_DEMO_KEY` (`403` nếu sai hoặc nếu server quên cấu hình `ADMIN_DEMO_KEY == ""` — thiết kế **fail-closed**).
  - **Điểm có thể cải thiện nếu thầy soi sâu:** Hiện tại so sánh bằng `!=` thường; để chuẩn mật mã học hơn nên dùng `subtle.ConstantTimeCompare` chống timing side-channel, và ở production nên dùng RBAC (claim `role: "admin"` trong DB/JWT) thay vì shared demo header key.

---

## Phần 4: Raw TCP Progress Sync — Framing, Concurrent Edits & Backpressure

### Câu 4.1: Tại sao trong `progress/hub.go` nhóm bỏ `bufio.Scanner` mà chuyển sang dùng `bufio.NewReaderSize(conn, 8192).ReadSlice('\n')`?
- **Ý đồ thầy:** Kiểm tra defect thật nhóm đã phát hiện (ghi trong [backend-notes.md](../../docs/report/backend-notes.md#L50)) — câu hỏi cực đắt giá cho điểm A/A+!
- **Đáp án chuẩn:**
  - `bufio.Scanner` (với `ScanLines`) coi một đoạn dữ liệu cuối kết thúc bằng **EOF dù không có ký tự `\n`** là một dòng hợp lệ! Điều đó có nghĩa nếu client gửi nửa chừng `{"type":"auth","token":"..."}` rồi đóng kết nối (`CloseWrite`/EOF) mà không gửi `\n`, `bufio.Scanner` vẫn chấp nhận nhầm là frame hoàn chỉnh.
  - `frames.ReadSlice('\n')` ([progress/hub.go](../../internal/backend/progress/hub.go#L53)) **bắt buộc phải gặp đúng byte `\n`** trong vòng 8192 bytes:
    - Nếu client tách 1 frame thành nhiều lần `Write` (TCP fragmentation/split writes) → `ReadSlice` tự gom lại cho đến khi gặp `\n` (đã test trong [TestProgressReachesOnlySiblingTCP](../../internal/backend/bootstrap/app_test.go#L194-L202)).
    - Nếu kết thúc bằng EOF mà thiếu `\n` → trả lỗi `io.EOF` và từ chối frame (test dòng 226–237).
    - Nếu client độc hại gửi chuỗi dài > 8192 bytes không có `\n` → trả ngay `bufio.ErrBufferFull` và đóng kết nối, **chống cạn RAM (OOM)**.

### Câu 4.2: Làm thế nào server gửi cập nhật chapter từ Máy A sang Máy B (cùng tài khoản Alice), KHÔNG gửi dội lại cho Máy A, và KHÔNG rò rỉ sang tài khoản Charlie?
- **Ý đồ thầy:** Kiểm tra logic routing trong `Publish`.
- **Đáp án chuẩn:**
  - Khi đăng nhập, mỗi thiết bị nhận một JWT có cùng `UserID` (`sub`) nhưng **khác `SessionID` (`sid`)**.
  - Trong [progress/hub.go](../../internal/backend/progress/hub.go#L90-L106), hàm `Publish(origin, entry)` duyệt tất cả session trong `h.sessions` và chỉ enqueue nếu thỏa mãn đồng thời **3 điều kiện**:
    1. `client.user.UserID == origin.UserID` (cùng tài khoản — chặn Charlie).
    2. `client.user.SessionID != origin.SessionID` (khác phiên đăng nhập — không gửi dội lại Máy A vì Máy A đã nhận bản ghi đã lưu ngay trong HTTP `200 OK` response).
    3. `client.user.ExpiresAt.After(now)` (chỉ gửi cho phiên có JWT còn hạn).

### Câu 4.3: Trong `progress/hub.go` dòng 68, sau khi auth thành công, tại sao hàm `read()` lại chỉ gọi đúng 1 lệnh `frames.ReadByte()` rồi kết thúc?
- **Ý đồ thầy:** Kiểm tra độ hiểu sâu về goroutine & TCP connection lifecycle.
- **Đáp án chuẩn (xem [progress/hub.go](../../internal/backend/progress/hub.go#L61-L68)):**
  - Sau bước `auth`, giao thức tiến độ đọc là **1 chiều từ Server → Client**; client hợp lệ sẽ không bao giờ gửi thêm byte nào lên socket TCP nữa.
  - Lệnh `frames.ReadByte()` kết hợp với `client.conn.SetReadDeadline(user.ExpiresAt)` phía trên thực hiện **3 mục đích cùng lúc**:
    1. **Phát hiện client đóng kết nối (FIN/RST):** Khi client tắt hoặc logout, `ReadByte()` nhận `io.EOF` / error, thoát hàm và chạy `defer h.remove(client)` dọn dẹp session ngay lập tức.
    2. **Tự động ngắt phiên khi JWT hết hạn:** Đúng thời điểm `user.ExpiresAt`, `ReadByte()` trả timeout error → `defer h.remove(client)` đóng socket và xóa session (được verify bởi [TestExpiredLoginCannotKeepSocketsOpen](../../internal/backend/bootstrap/auth_session_test.go#L27-L63)).
    3. **Xử lý client vi phạm giao thức:** Nếu client gửi dữ liệu rác sau khi auth, `ReadByte()` trả về ngay và server đóng kết nối đó.

### Câu 4.4: Điều gì xảy ra nếu Máy B bị lag mạng / treo không đọc TCP socket (Slow Consumer)? Có làm treo luôn lệnh Save của Máy A không?
- **Ý đồ thầy:** Kiểm tra hiểu biết về **backpressure** và **non-blocking fan-out**.
- **Đáp án chuẩn:**
  - **Không bao giờ làm treo Máy A!** Vì:
    1. Mỗi TCP client có **1 goroutine writer riêng** (`go h.write(client)`) đọc từ buffered channel `events` (sức chứa 16 sự kiện) và đặt `SetWriteDeadline(2s)` cho mỗi lần ghi ([progress/hub.go](../../internal/backend/progress/hub.go#L70-L83)).
    2. Trong `Publish()`, server dùng **`select` non-blocking** với nhánh `default` ([progress/hub.go](../../internal/backend/progress/hub.go#L98-L104)): nếu channel 16 phần tử của Máy B đã đầy, server lập tức `h.removeLocked(client)` (đóng socket Máy B) thay vì chờ đợi.
    3. Khi mạng Máy B ổn định lại, vòng lặp `RunTCP` sẽ tự reconnect và gọi `GET /api/library` lấy lại toàn bộ trạng thái chuẩn từ SQLite.

### Câu 4.5: Giải thích cơ chế chống ghi đè khi 2 máy cùng chỉnh sửa 1 bộ truyện (Concurrent Edits) và cơ chế `version` chống dữ liệu cũ (Stale UI)!
- **Ý đồ thầy:** Đây là điểm ăn điểm **A/A+** về concurrency & consistency (Slide 9, Report tr. 14).
- **Đáp án chuẩn:**
  - **Tầng TUI (Partial Update — [tui/library/screen.go](../../internal/tui/library/screen.go#L104-L115)):** Khi chọn manga, TUI lưu snapshot gốc vào `s.formBase`. Khi bấm Save, TUI so sánh giá trị đang nhập với `s.formBase` và **chỉ gửi trường nào thực sự thay đổi** (nhờ struct `UpdateProgressRequest` dùng con trỏ `*int` và `*string` kèm `omitempty`).
  - **Tầng SQLite (Atomic Partial Merge & Version — [library/store.go](../../internal/backend/library/store.go#L56-L67)):** Câu lệnh chạy trong transaction:
    ```sql
    UPDATE user_library
    SET current_chapter = COALESCE(?, current_chapter),
        status = COALESCE(?, status),
        updated_at = ?,
        version = version + 1
    WHERE user_id = ? AND manga_id = ?
    RETURNING manga_id, status, current_chapter, updated_at, version
    ```
    - Nhờ `COALESCE`, nếu Máy A chỉ sửa `current_chapter` (gửi `status = nil`) trong khi Máy B vừa đổi `status = reading`, thay đổi `status` của Máy B **được giữ nguyên**, kết quả là bản ghi `version = 3` chứa cả 2 thay đổi!
    - Nếu cả 2 máy cùng sửa **cùng một trường** (ví dụ cùng sửa chapter), hệ thống áp dụng **Last-Commit-Wins** (tuần tự hóa nhờ `SetMaxOpenConns(1)` và mỗi commit có `version` tăng nghiêm ngặt: 2 rồi 3).
  - **Chống out-of-order ở Client ([tui/library/screen.go](../../internal/tui/library/screen.go#L162-L168)):** Mọi nguồn cập nhật (HTTP Save response, HTTP reload snapshot, TCP `progress_updated`) đều đi qua hàm `s.accept(entry)`:
    ```go
    if previous, exists := s.entries[entry.MangaID]; exists && previous.Version >= entry.Version {
        return false
    }
    ```
    Nhờ đó, một HTTP response hoặc TCP frame đến muộn có `version` nhỏ hơn hoặc bằng hiện tại sẽ bị bỏ qua, không bao giờ làm giật lùi chapter trên màn hình!

### Câu 4.6: Nếu Máy A đang mở form gõ dở chapter `17`, đúng lúc đó Máy B lưu chapter `13` đẩy TCP sang Máy A, thì ô nhập liệu trên Máy A có bị nhảy về `13` không?
- **Ý đồ thầy:** Kiểm tra UX & xử lý focus trong [tui/library/screen.go](../../internal/tui/library/screen.go#L190-L194).
- **Đáp án chuẩn:**
  - **Không!** Trong `drawList()`:
    - Danh sách `My Library` bên trái **vẫn cập nhật ngay** lên `Chapter 13` để người dùng biết có phiên khác vừa lưu.
    - Nhưng chỉ gọi `s.selectItem(active)` (ghi đè lại nội dung trong form bên phải) khi `!s.form.HasFocus()` (tức là form đang rảnh/idle). Khi người dùng đang đặt con trỏ gõ trong form, nội dung `17` được bảo toàn tuyệt đối! (Đã được kiểm chứng trong [TestLibraryScreenDisplaysTCPPush](../../internal/backend/bootstrap/tui_test.go#L114-L125)).

### Câu 4.7: Tại sao trong `tui/library/tcp.go` lại gọi `go s.reload()` tới 2 chỗ (dòng 19 ngay đầu `RunTCP` và dòng 76 sau khi `auth_ok`)?
- **Ý đồ thầy:** Soi chi tiết dòng code [tui/library/tcp.go](../../internal/tui/library/tcp.go#L19-L76).
- **Đáp án chuẩn:**
  - Lần 1 (dòng 19): Đảm bảo người dùng thấy ngay thư viện của mình qua HTTP ngay khi đăng nhập, **ngay cả khi cổng TCP 9090 đang bị lỗi hoặc chậm kết nối**.
  - Lần 2 (dòng 76, sau mỗi lần `auth_ok`): Đóng vai trò **state reconciliation (đồng bộ bù)** — bất kỳ thay đổi nào xảy ra trong khoảng thời gian TCP bị đứt (hoặc trong khoảng mili-giây giữa lúc load ban đầu và lúc TCP auth xong) đều sẽ được lấy về đủ. Nhờ có check `version` trong `s.accept()`, hai lần `reload()` chạy gần nhau hoàn toàn **idempotent** và an toàn!

### Câu 4.8: Trong `library/http.go`, nếu transaction SQLite `tx.Commit()` thành công nhưng ngay lập tức tiến trình backend bị kill trước khi kịp gọi `h.Publish(user, entry)` thì có mất đồng bộ vĩnh viễn không?
- **Đáp án chuẩn:**
  - **Không mất vĩnh viễn.** Vì `tx.Commit()` đã hoàn tất trước khi publish, trạng thái mới đã bền vững trong `users.db`. Khi backend khởi động lại, các TUI đang mở sẽ phát hiện TCP ngắt, tự động kết nối lại và gọi `GET /api/library` để nhận trạng thái đã commit. Ngược lại, nếu gọi `Publish` trước khi `tx.Commit()`, khi DB rollback các máy khác sẽ hiển thị dữ liệu ma (phantom data) — nên thứ tự **Commit trước, Publish sau** là bất biến bắt buộc.

---

## Phần 5: UDP Chapter Release Alerts — Connectionless, Lease/TTL & Reliability

### Câu 5.1: Tại sao client UDP chỉ mở DUY NHẤT một socket (`net.ListenUDP` với port do OS tự cấp) để vừa gửi `subscribe` vừa nhận `new_chapter`?
- **Ý đồ thầy:** Kiểm tra kiến thức socket UDP, ephemeral port và NAT traversal.
- **Đáp án chuẩn (xem [tui/notifications/udp.go](../../internal/tui/notifications/udp.go#L24-L47) & [backend/alerts/udp.go](../../internal/backend/alerts/udp.go#L72-L90)):**
  - Server không tin vào IP/port client tự khai báo trong JSON (tránh spoofing / UDP amplification và không hoạt động qua NAT), mà lấy **địa chỉ nguồn thực tế `remote`** từ `s.conn.ReadFromUDP(buffer)`.
  - Nếu client mở 2 socket khác nhau (1 socket gửi `subscribe`, 1 socket khác ngồi nghe), server sẽ đẩy gói `subscribed` và `new_chapter` về port của socket gửi → socket nghe không bao giờ nhận được! Dùng chung 1 socket giúp server gửi trả đúng IP:port đang lắng nghe, đồng thời cho phép **nhiều TUI chạy trên cùng một máy** mà không bị đụng cổng (vì mỗi TUI được OS cấp 1 ephemeral port riêng).

### Câu 5.2: Cơ chế quản lý vòng đời (Lease / TTL / Retry / Cleanup) của UDP subscription hoạt động như thế nào?
- **Ý đồ thầy:** Kiểm tra thiết kế trạng thái mềm (**soft-state**) trên giao thức phi kết nối (connectionless).
- **Đáp án chuẩn:**
  - **Đăng ký & Retry:** Ngay khi đăng nhập, TUI gửi `{"type":"subscribe","token":"..."}` và chờ ACK `{"type":"subscribed","expires_at":"..."}`. Do UDP có thể mất gói, nếu sau **3 giây** chưa nhận ACK (`!acknowledged`), TUI hiển thị `"No UDP acknowledgment; retrying"` và tự gửi lại.
  - **Gia hạn (Renewal) & TTL:** Server đặt hạn đăng ký `subscriptionTTL = 90s` (nhưng **không vượt quá `identity.ExpiresAt`** của JWT!). Client đặt `time.NewTicker(30s)` để tự gửi `subscribe` gia hạn định kỳ (30s < 90s nên cho phép chịu được tối đa 2 lần mất gói gia hạn liên tiếp mà vẫn không bị rớt đăng ký).
  - **Hủy đăng ký & Dọn dẹp:**
    - Khi Logout bình thường: `defer send("unsubscribe")` gửi gói hủy kèm JWT; server chỉ xóa nếu khớp cả `remote.String()`, `userID` và `sessionID` (chống người khác giả mạo hủy hộ).
    - Khi Client tắt đột ngột (crash / mất điện): Server không biết ngay; khi có release, server gửi best-effort UDP datagram (không lỗi, không ảnh hưởng subscriber khác). Sau 90s không gia hạn, hàm `Publish()` tự **lazy-cleanup** xóa entry hết hạn khỏi map `s.subs`.

### Câu 5.3: Tại sao trong `alerts/udp.go`, khi nhận gói tin sai định dạng hoặc JWT không hợp lệ, server lại `continue` (im lặng bỏ qua) chứ không gửi gói tin báo lỗi lại cho client?
- **Ý đồ thầy:** Câu hỏi bảo mật mạng cực hay về UDP!
- **Đáp án chuẩn:**
  - Trong giao thức UDP không có bước bắt tay 3 bước (3-way handshake), kẻ tấn công rất dễ **giả mạo địa chỉ IP nguồn (IP Spoofing)**.
  - Nếu server phản hồi lại mọi gói tin rác hoặc token sai bằng một gói JSON error, server có thể bị lợi dụng làm công cụ tấn công **UDP Reflection / Amplification DDoS** vào nạn nhân bị giả mạo IP.
  - Do đó, **silent drop** (bỏ qua im lặng) đối với gói tin chưa xác thực là thực hành chuẩn bảo mật cho dịch vụ UDP.

### Câu 5.4: Trong `alerts/udp.go` hàm `Publish()`, tại sao nhóm lại copy danh sách địa chỉ `addresses` ra một slice riêng, `s.mu.Unlock()`, rồi mới chạy vòng lặp `WriteToUDP`?
- **Ý đồ thầy:** Kiểm tra kỹ năng thiết kế lock concurrency trong Go.
- **Đáp án chuẩn (xem [alerts/udp.go](../../internal/backend/alerts/udp.go#L101-L115)):**
  - Nguyên tắc vàng trong concurrent programming: **không giữ mutex khi thực hiện Network I/O** (`WriteToUDP`).
  - Nếu giữ `s.mu` trong suốt vòng lặp gửi cho nhiều subscriber, các luồng `serve()` đang xử lý `subscribe`/`unsubscribe` sẽ bị chặn lại. Copy ra slice rồi nhả khóa ngay giúp giảm tối đa lock contention.

### Câu 5.5: Tại sao trong `tui/notifications/udp.go` lại đặt `conn.SetReadDeadline(time.Now().Add(time.Second))` trong vòng lặp `for`?
- **Đáp án chuẩn:**
  - Hàm `conn.ReadFromUDP` là lệnh **blocking**. Nếu không đặt read deadline ngắn (1 giây), vòng lặp sẽ bị treo vĩnh viễn ở `ReadFromUDP` khi không có alert nào, dẫn tới không kịp chạy nhánh `renew.C` (gia hạn 30s), không kịp retry sau 3s khi mất ACK, và không kiểm tra được `ctx.Err()` khi người dùng Logout.
  - Đặt deadline 1 giây giúp vòng lặp thức dậy mỗi giây để kiểm tra timer gia hạn, retry và context hủy, đồng thời không tốn CPU như busy-wait.

### Câu 5.6: UDP có giới hạn kích thước gói không? Nếu danh sách 10.000 người dùng đăng ký hoặc có 1 gói alert mất trên Wi-Fi thì sao?
- **Đáp án chuẩn:**
  - Kích thước 1 datagram thực tế nên giữ dưới **MTU (~1500 bytes, an toàn < 1200 bytes)** để tránh IP fragmentation (vì mất 1 mảnh sẽ mất cả datagram). Gói `new_chapter` của MangaHub chỉ ~65 bytes và gói `subscribe` kèm JWT chỉ ~300 bytes, nằm gọn trong 1 Ethernet frame và nhỏ hơn nhiều so với buffer `2048` bytes.
  - Nếu 1 gói alert bị mất trên Wi-Fi: đúng bản chất **best-effort**, client sẽ không hiện thông báo đó nhưng dữ liệu tổng chapter mới đã được commit bền vững ở `catalog.db` **trước** khi gửi UDP; người dùng mở Discover sẽ luôn thấy tổng chapter chính xác.
  - Nếu scale lên hàng chục nghìn subscriber: 1 vòng lặp tuần tự `WriteToUDP` trên goroutine HTTP release sẽ chậm → cần đẩy việc fan-out sang worker pool bất đồng bộ hoặc hệ thống pub/sub chuyên dụng.

---

## Phần 6: WebSocket Room Discussion — Upgrade, Concurrency & Isolation

### Câu 6.1: WebSocket dùng chung cổng `8080` với REST API bằng cách nào? Việc xác thực JWT diễn ra trước hay sau khi nâng cấp (Upgrade) kết nối?
- **Ý đồ thầy:** Kiểm tra hiểu biết giao thức HTTP Upgrade (RFC 6455) và bảo mật WebSocket.
- **Đáp án chuẩn:**
  - WebSocket khởi đầu là một HTTP GET request bình thường tới `GET /ws` kèm header `Connection: Upgrade`, `Upgrade: websocket` và `Authorization: Bearer <jwt>`.
  - Trong [app.go](../../internal/backend/bootstrap/app.go#L33-L35), route `GET /ws` đi qua middleware **`tokens.RequireUser()` TRƯỚC** khi gọi `app.chat.Handle(...)` (nơi gọi `upgrader.Upgrade`).
  - Do đó, mọi kết nối thiếu token, token sai chữ ký hoặc token hết hạn đều bị từ chối ngay bằng **`HTTP 401 Unauthorized`** trước khi nâng cấp sang WebSocket (không tốn tài nguyên nâng cấp socket hay tạo goroutine).

### Câu 6.2: Làm sao hệ thống ngăn chặn việc người dùng giả mạo tên người gửi (Sender Spoofing) hoặc gửi trộm tin nhắn sang phòng chat chưa tham gia?
- **Ý đồ thầy:** Kiểm tra server-side authority & room isolation.
- **Đáp án chuẩn (xem [chat/hub.go](../../internal/backend/chat/hub.go#L67-L87)):**
  1. **Chống giả mạo `sender`:** Khi upgrade thành công, server lưu `c.username = user.Username` lấy từ **JWT đã xác thực**. Khi nhận gói `chat`, server luôn **ghi đè `msg.Sender = c.username`**, hoàn toàn phớt lờ trường `sender` do client gửi lên (đã kiểm chứng trong [TestWebSocketRoomsAndDisconnect](../../internal/backend/bootstrap/app_test.go#L298-L303) bằng `Sender: "spoofed"`).
  2. **Cách ly phòng (Room Isolation):** Server giữ bản đồ `h.rooms[c] = roomName`. Khi nhận tin nhắn `chat`, server kiểm tra `if room == "" || msg.Room != room` → trả về `{"type":"error","text":"Join that room before sending messages."}` và không phát đi đâu cả. Khi phát, chỉ lặp qua các `other` có `otherRoom == room`.

### Câu 6.3: Tại sao trong `chat/hub.go`, mỗi client lại có riêng 1 goroutine `write(c)` và channel `out` thay vì gọi `other.conn.WriteJSON(msg)` trực tiếp trong vòng lặp broadcast?
- **Ý đồ thầy:** Kiểm tra hiểu biết về **Gorilla WebSocket concurrency contract** và deadlock/panic prevention.
- **Đáp án chuẩn:**
  1. **Yêu cầu bắt buộc của `gorilla/websocket`:** Tài liệu Gorilla quy định nghiêm ngặt mỗi kết nối chỉ được có **tối đa 1 concurrent reader và 1 concurrent writer**. Nếu nhiều client trong cùng phòng gửi tin cùng lúc mà gọi thẳng `other.conn.WriteJSON(msg)` từ các goroutine đọc khác nhau sẽ gây **data race / corrupt frame / panic**.
  2. **Không giữ mutex khi ghi mạng:** Vòng lặp broadcast đang giữ `h.mu`. Nếu gọi `WriteJSON` trực tiếp, 1 client mạng chậm sẽ khóa chặt toàn bộ chat hub cho mọi phòng! Đẩy vào buffered channel `c.out` (size 16) với non-blocking `select/default` giúp broadcast xong trong vài micro-giây; nếu client nào đầy buffer sẽ bị kick (`removeLocked`) để không ảnh hưởng người khác.

### Câu 6.4: Trong `chat/hub.go`, hàm `removeLocked` gọi `close(c.out)`. Có bao giờ xảy ra lỗi `panic: send on closed channel` không? Chứng minh!
- **Ý đồ thầy:** Câu hỏi kiểm tra trình độ Go concurrency thực thụ (đẳng cấp A+).
- **Đáp án chuẩn:**
  - **Không bao giờ xảy ra!** Chứng minh bất biến khóa (Lock Invariant):
    - Mọi thao tác **gửi** vào `c.out` (`h.send`) đều chỉ diễn ra khi đang giữ `h.mu` và chỉ gửi cho các client hiện diện trong map `h.rooms`.
    - Mọi thao tác **đóng** `c.out` (`h.removeLocked`) cũng chỉ diễn ra khi đang giữ `h.mu`, kiểm tra `if _, present := h.rooms[c]; present`, rồi lập tức `delete(h.rooms, c)` và `close(c.out)`.
    - Do `delete` và `close` nằm trong cùng 1 critical section với mọi lệnh gửi, một client đã bị xóa và đóng channel **không bao giờ** bị đóng lần 2 và cũng không bao giờ bị tìm thấy để gửi nữa! Bộ test cũng đã vượt qua **`go test -race`**.

### Câu 6.5: Chuyện gì xảy ra nếu 1 thành viên phòng chat bị rớt mạng cứng (rút dây mạng, không gửi gói TCP FIN/Close frame)? Server hiện tại phát hiện lúc nào?
- **Ý đồ thầy:** Soi giới hạn thực tế (half-open TCP) — kiểm tra độ trung thực kỹ thuật.
- **Đáp án chuẩn:**
  - Hiện tại `chat/hub.go` **chưa cài đặt WebSocket Ping/Pong heartbeat**.
  - Nếu client rút dây mạng đột ngột (half-open connection):
    - Nếu trong phòng có người gửi tin nhắn: goroutine `write(c)` đẩy tin tới client chết sẽ chạm `SetWriteDeadline(2s)` → trả lỗi → `defer h.remove(c)` dọn dẹp kết nối đó.
    - Nếu phòng hoàn toàn im lặng: kết nối sẽ bị đóng muộn nhất khi chạm `conn.SetReadDeadline(user.ExpiresAt)`.
  - **Cách nâng cấp chuẩn production:** Bổ sung vòng lặp gửi WebSocket **Ping control frame** định kỳ (ví dụ mỗi 30s) và `SetPongHandler` gia hạn read deadline (ví dụ 60s) để phát hiện kết nối chết chỉ trong vòng 1 phút kể cả khi phòng im lặng.

### Câu 6.6: Mở `internal/tui/chat/screen.go`: Khi người dùng chuyển từ phòng `general` sang phòng `manga`, client tái sử dụng kết nối WebSocket cũ hay mở kết nối mới? Tại sao?
- **Đáp án chuẩn (xem [tui/chat/screen.go](../../internal/tui/chat/screen.go#L48-L67)):**
  - Mặc dù server `chat/hub.go` hỗ trợ gửi lại gói `join` trên cùng 1 kết nối để đổi phòng (như test trong [app_test.go](../../internal/backend/bootstrap/app_test.go#L308-L310)), TUI client chọn cách **hủy context của kết nối WS cũ (`s.cancel()`) và mở kết nối WS mới** khi bấm `Join room`.
  - Lý do: Đơn giản hóa vòng đời khi kết nối cũ từng bị rớt/timeout — nút `Join room` đóng luôn vai trò **nút kết nối lại (Reconnect)** và xóa sạch channel/transcript cũ, tránh tin nhắn trễ từ phòng cũ trộn lẫn sang phòng mới.

---

## Phần 7: gRPC & Protobuf Catalog Boundary — Deadlines, Error Mapping & Outage

### Câu 7.1: Trong Report (tr. 5 & tr. 13) ghi: deadline gRPC là 700ms (mặc định 2s), nhưng khi tắt Catalog lại nhận được `HTTP 503` chỉ trong ~3ms! Tại sao không chờ đủ 700ms hay 2s?
- **Ý đồ thầy:** **Câu hỏi KINH ĐIỂN 99% sẽ hỏi!** Kiểm tra sinh viên có hiểu khác biệt giữa **fail-fast (`Connection Refused`)** và **hang (`Deadline Exceeded`)** không!
- **Đáp án chuẩn:**
  - Khi tắt tiến trình `cmd/catalog` trên loopback, không còn tiến trình nào lắng nghe trên cổng `9092`. Ngay khi gRPC client gửi TCP SYN, hệ điều hành lập tức trả về **TCP RST (`connection refused`)**.
  - gRPC nhận diện ngay lỗi `codes.Unavailable` và **fail-fast trong ~3ms** chứ không đợi hết deadline.
  - Ngược lại, **deadline (700ms / 2s)** dùng để bảo vệ backend khỏi tình huống **Catalog bị treo (deadlock / CPU 100% / query chậm) hoặc gói mạng bị drop im lặng (network blackhole / firewall drop)**. Trong tình huống đó OS không trả RST; nếu không có `context.WithTimeout(ctx, c.timeout)` ([catalogclient/client.go](../../internal/backend/catalogclient/client.go#L35)), HTTP request sẽ bị treo vô hạn làm cạn tài nguyên server! Với deadline, sau đúng 2 giây gRPC tự hủy RPC với `codes.DeadlineExceeded` và Gin trả ngay `503`.

### Câu 7.2: Nếu khởi động `cmd/backend` TRƯỚC khi khởi động `cmd/catalog`, backend có bị crash ngay lúc startup không? Tại sao?
- **Ý đồ thầy:** Kiểm tra hiểu biết về `grpc.NewClient` trong `google.golang.org/grpc` v1.75.
- **Đáp án chuẩn:**
  - **Không crash!** Trong [catalogclient/client.go](../../internal/backend/catalogclient/client.go#L25), nhóm dùng `grpc.NewClient(...)` (API chuẩn mới thay thế `grpc.Dial` đã deprecated). `grpc.NewClient` tạo kênh kết nối ở trạng thái `IDLE` (**lazy dialing**) và chỉ thực sự thiết lập kết nối TCP/HTTP2 khi có RPC đầu tiên gọi tới.
  - Nhờ đó, backend vẫn khởi động thành công, phục vụ được `/api/health`, auth, library đọc/đổi status và chat ngay cả khi catalog chưa bật; khi catalog bật lên, các RPC tiếp theo sẽ tự động kết nối và hoạt động trở lại bình thường!

### Câu 7.3: Tại sao tầng `catalogclient` lại ánh xạ lỗi gRPC sang `contract.ErrMangaNotFound`, `contract.ErrInvalidCatalogInput`, `contract.ErrCatalogUnavailable` thay vì trả thẳng `status.Error` của gRPC cho Gin handler?
- **Ý đồ thầy:** Kiểm tra kiến thức Clean Architecture / Dependency Inversion.
- **Đáp án chuẩn (xem [catalogclient/client.go](../../internal/backend/catalogclient/client.go#L79-L89)):**
  - Giúp **tách rời (decouple)** lớp HTTP/Library khỏi thư viện gRPC.
  - Package `internal/backend/library` chỉ định nghĩa một interface siêu nhỏ `type Catalog interface { GetManga(ctx context.Context, id string) (contract.Manga, error) }` — không hề import `google.golang.org/grpc` hay `gen/catalogpb`.
  - Lợi ích thực tế trong nhóm 2 người: An có thể viết và chạy toàn bộ bộ test tích hợp (`bootstrap/app_test.go`, `tui_test.go`) bằng một `testCatalog` giả lập đơn giản trả `contract.ErrMangaNotFound` song song trong khi Vy hoàn thiện server gRPC!

### Câu 7.4: Trong `internal/catalog/store.go`, làm sao đảm bảo 2 request `UpdateChapters` chạy đồng thời không bao giờ làm giảm `total_chapters` hoặc cập nhật sai?
- **Ý đồ thầy:** Kiểm tra tính nguyên tử (atomicity) trong SQL.
- **Đáp án chuẩn (xem [catalog/store.go](../../internal/catalog/store.go#L127-L147)):**
  - Thay vì `SELECT total_chapters` rồi so sánh trong Go rồi mới `UPDATE` (dễ dính race condition), nhóm đẩy điều kiện so sánh vào ngay mệnh đề `WHERE` của câu lệnh `UPDATE`:
    ```sql
    UPDATE manga SET total_chapters = ? WHERE id = ? AND total_chapters < ?
    ```
  - Kết hợp với `SetMaxOpenConns(1)`, thao tác kiểm tra + cập nhật là **hoàn toàn nguyên tử (atomic)**.
  - Nếu `RowsAffected() == 0`, lúc đó mới gọi `s.Get(ctx, id)` để phân biệt rõ 2 nguyên nhân:
    - Không có dòng nào → `ErrNotFound` → gRPC `NotFound` → HTTP `404`.
    - Có dòng nhưng `total <= current` → `ErrInvalid` → gRPC `InvalidArgument` → HTTP `400`.
  - Ngoài ra ở [catalogclient/client.go](../../internal/backend/catalogclient/client.go#L57), nhóm còn kiểm tra tràn số `int64(total) > int64(^uint32(0)>>1)` trước khi ép từ Go `int` (64-bit) sang Protobuf `int32`!

### Câu 7.5: Khi khởi động `cmd/catalog` lần thứ 2 với cùng file `catalog.db`, có bị seed trùng thêm 30 bộ truyện nữa thành 60 không?
- **Đáp án chuẩn (xem [catalog/store.go](../../internal/catalog/store.go#L61-L70)):**
  - **Không.** Hàm `Open()` chạy `SELECT COUNT(*) FROM manga` và chỉ gọi `seed()` khi `count == 0`.
  - Toàn bộ 30 bản ghi trong `seed()` được bọc trong **1 SQL transaction** (`BeginTx` / `Commit`), nên nếu crash giữa chừng khi seed thì transaction sẽ rollback sạch, không bao giờ để lại database bị seed dở dang (nửa chừng 10 bộ truyện).

### Câu 7.6: Trong `catalog/store.go` hàm `Search`, cách truy vấn SQL `lower(title) LIKE ?` có an toàn trước SQL Injection không? Có hạn chế gì không?
- **Đáp án chuẩn:**
  - **An toàn tuyệt đối trước SQL Injection** vì dùng parameterized query `?` với tham số `"%"+query+"%"` (SQLite bind giá trị làm dữ liệu chứ không ghép chuỗi SQL).
  - **Hạn chế trung thực nếu thầy hỏi sâu:**
    1. Hiện tại chỉ tìm theo `title`, chưa tìm theo `author` hay `genres`.
    2. Ký tự wildcard của SQLite (`%` và `_`) trong `query` chưa được escape (nếu gõ `%` sẽ khớp mọi truyện).
    3. `LIKE '%...%'` không tận dụng được B-Tree index nên quét toàn bảng (full table scan); với 30 truyện thì tức thì, nhưng với hàng trăm nghìn truyện nên dùng **SQLite FTS5** (Full-Text Search).

---

## Phần 8: Terminal UI (`tview`), Go Concurrency & Goroutine Lifecycle

### Câu 8.1: Trong ứng dụng `tview`, tại sao KHÔNG được gọi HTTP/TCP/UDP/WebSocket trực tiếp trong callback nút bấm, và tại sao mọi cập nhật UI từ goroutine nền phải đi qua `app.QueueUpdateDraw`?
- **Ý đồ thầy:** Kiểm tra kiến thức **Event-Loop Threading Model** (rất hay bị lỗi treo UI hoặc data race).
- **Đáp án chuẩn:**
  1. Các callback nút bấm của `tview` chạy trực tiếp trên **main event loop goroutine** (vốn xử lý vẽ màn hình và phím bấm). Nếu gọi I/O mạng blocking ở đây (như `api.Do` mất 2–5s), toàn bộ terminal sẽ **đơ cứng**, người dùng không thể bấm phím chuyển trang hay thoát. Vì vậy mọi network I/O đều chạy trên goroutine nền.
  2. Thư viện `tview` **không thread-safe**. Nếu goroutine nhận TCP/UDP/WS tự ý gọi `list.AddItem()` hay `feedback.SetText()` song song với vòng lặp vẽ của `tview`, sẽ xảy ra **data race** và vỡ giao diện. `app.QueueUpdateDraw(func() { ... })` đẩy closure vào hàng đợi an toàn để main event loop tự thực thi tuần tự và vẽ lại màn hình.
  3. Nhờ quy tắc này, map `states` trong [shell.go](../../internal/tui/shell/shell.go#L53-L57) cũng chỉ bao giờ bị sửa trên duy nhất main event loop goroutine → không cần mutex và pass sạch `go test -race`!

### Câu 8.2: Giải thích lỗi Keyboard Focus (Section 4 Report) và cách nhóm viết automated test cho giao diện Terminal (`tview`) mà không cần người bấm tay!
- **Ý đồ thầy:** Kiểm tra độ thật của defect và kỹ thuật test TUI.
- **Đáp án chuẩn:**
  - **Lỗi:** Khi bấm nút `Discover` trên thanh menu (`nav`), code cũ chỉ gọi `pages.SwitchToPage("discover")`. Giao diện Discover hiện ra, nhưng keyboard focus vẫn kẹt lại trên thanh `nav` nên bấm `Tab` cứ chạy vòng quanh các nút menu mà không xuống được ô tìm kiếm.
  - **Sửa ([shell.go](../../internal/tui/shell/shell.go#L84-L87) & [discovery/screen.go](../../internal/tui/discovery/screen.go#L95-L98)):** Thêm `app.SetFocus(pages)` ngay khi chuyển trang; và sau khi search thành công trong Discover, nếu màn hình đang có focus thì tự chuyển focus xuống danh sách kết quả (`s.app.SetFocus(s.list)`) để dùng phím mũi tên + `Enter` thêm truyện ngay; thêm phím tắt `F1–F5` chuyển nhanh trang và `F6` quay lại thanh menu.
  - **Cách test tự động ([shell_test.go](../../internal/tui/shell/shell_test.go#L45-L117)):** Dùng màn hình ảo `tcell.NewSimulationScreen("UTF-8")`, bơm các sự kiện phím thật qua `app.QueueEvent(tcell.NewEventKey(...))` (`Enter` → `Enter` → `KeyDown` → `Enter` → `F3` → `F6`), rồi kiểm tra trực tiếp `app.GetFocus()`, payload HTTP gửi lên mock server và ký tự thực sự được render trên `screen.GetContents()`.

### Câu 8.3: Khi Alice bấm Logout rồi Bob đăng nhập ngay trên cùng một cửa sổ TUI, làm sao đảm bảo không bị rò rỉ goroutine (Goroutine Leak) và không có dữ liệu trễ nào của Alice nhảy sang màn hình của Bob?
- **Ý đồ thầy:** Kiểm tra kỹ năng quản lý `context.Context` và session cleanup.
- **Đáp án chuẩn:**
  - Nhóm thiết kế cây context 2 tầng trong [shell.go](../../internal/tui/shell/shell.go#L20-L51): `appContext` sống suốt đời app, còn mỗi lần đăng nhập tạo mới một `ctx, cancel := context.WithCancel(appContext)` (`sessionCancel`).
  - Khi bấm **Logout (`showLogin`)**:
    1. Gọi `sessionCancel()` hủy ngay context của phiên Alice.
    2. Nhờ **`context.AfterFunc(s.ctx, func() { conn.Close() })`** ở cả [library/tcp.go](../../internal/tui/library/tcp.go#L55) và [chat/ws.go](../../internal/tui/chat/ws.go#L35), các socket đang block ở `ReadSlice`/`ReadJSON` bị đóng cưỡng bức ngay lập tức → goroutine thoát sạch!
    3. Goroutine UDP thoát vòng lặp và `defer send("unsubscribe")` hủy đăng ký trên server.
    4. Mọi hàm `queue()` đều kiểm tra kép `if ctx.Err() == nil` **cả trước và bên trong `QueueUpdateDraw`**, ngăn chặn hoàn toàn callback muộn của Alice ghi đè lên UI của Bob.
    5. Khi Bob đăng nhập, toàn bộ các screen instance (`library`, `chat`, `alerts`, `discovery`) đều được **khởi tạo mới hoàn toàn** — đã được test trong [TestLibraryScreenAddsAndSwitchesAccounts](../../internal/backend/bootstrap/tui_test.go#L252-L318).

### Câu 8.4: Nhìn Figure 5 trong Report (tr. 8): Tại sao My Library ở máy 2 lại hiển thị `one-piece` (ID) trong khi Figure 4 vừa thêm là `One Piece` (Title)?
- **Đáp án chuẩn:**
  - Bảng `user_library` trong `users.db` cố tình chỉ lưu `manga_id` (không duplicate metadata của Catalog).
  - Trong [tui/library/screen.go](../../internal/tui/library/screen.go#L76-L80), khi TUI thêm truyện từ Discover (`s.Add`), nó lưu tạm tên truyện vào map in-memory `s.titles[entry.MangaID] = manga.Title`.
  - Còn trên TUI thứ 2 (hoặc sau khi đăng nhập lại), danh sách lấy từ `GET /api/library` và TCP `progress_updated` chỉ mang `manga_id`, nên `drawList()` fallback hiển thị `id` (`one-piece`). Thiết kế này đảm bảo **`GET /api/library` và TCP sync không bao giờ bị lỗi hoặc chậm vì phụ thuộc vào Catalog gRPC** khi Catalog đang offline! (Nếu muốn hiển thị đẹp hơn khi Catalog online, TUI có thể gọi bất đồng bộ `GET /api/manga/:id` ở nền để điền vào `s.titles` mà không chặn hiển thị).

### Câu 8.5: Lệnh `go test -race -p 1 -count=1 ./...` dùng cờ `-race`, `-p 1`, `-count=1` để làm gì? Tại sao phải có GCC / `CGO_ENABLED=1`?
- **Đáp án chuẩn:**
  - `-race`: Bật Go **Data Race Detector** (ThreadSanitizer) phát hiện các truy cập đọc/ghi đồng thời không có đồng bộ hóa vào cùng vùng nhớ khi chạy multi-goroutine (HTTP, TCP, WS, UDP, `tview`).
  - `-count=1`: Tắt cache kết quả test của Go, ép chạy lại toàn bộ 15 test thực sự mỗi lần kiểm tra.
  - `-p 1`: Chạy tuần tự từng package test một (hạn chế áp lực CPU/I/O khi bật race detector kèm CGO SQLite trên Windows).
  - `CGO_ENABLED=1` + GCC: Bắt buộc cho cả driver SQLite `github.com/mattn/go-sqlite3` (biên dịch mã C của SQLite3) lẫn Go `-race` detector!

---

## Phần 9: Hỏi Xoáy Báo Cáo, Demo 2 Máy, AI Usage, Phân Công & Optional Redis

### Câu 9.1 (Hỏi An về phần của Vy — Hỏi chéo!): An hãy giải thích luồng đi của tính năng Release Alert từ lúc gọi API đến khi hiện lên màn hình Alerts của 2 máy!
- **Đáp án chuẩn cho An:**
  1. Admin gửi `POST /api/admin/manga/:id/release` kèm `Authorization: Bearer <jwt>`, `X-Admin-Demo-Key` và body `{"total_chapters": N}`.
  2. Middleware `tokens.RequireUser()` kiểm tra JWT (sai → `401`). Handler [releases/http.go](../../internal/backend/releases/http.go) đọc tối đa 16KB body trước (tránh TCP reset), kiểm tra `X-Admin-Demo-Key` (sai → `403`), kiểm tra ID & `total_chapters >= 0` (sai → `400`).
  3. Backend gọi `catalogclient.UpdateChapters` qua gRPC với timeout `CATALOG_RPC_TIMEOUT` (2s).
  4. Tiến trình `cmd/catalog` chạy câu lệnh SQL atomic `UPDATE manga SET total_chapters = ? WHERE id = ? AND total_chapters < ?` trên `catalog.db`. Nếu thành công mới trả về `Manga` mới qua gRPC; nếu không tăng trả `InvalidArgument` (→ `400`) và **không gửi UDP**.
  5. Sau khi gRPC trả thành công, backend gọi `alerts.Publish(item)`: gom danh sách địa chỉ UDP còn hạn TTL (90s) trong `s.subs`, nhả mutex, rồi gửi mỗi subscriber 1 datagram JSON `{"type":"new_chapter","manga_id":"...","chapter":N}` best-effort.
  6. TUI nhận gói trong `notifications.RunUDP`, đẩy qua `app.QueueUpdateDraw` để hiển thị trên màn hình `Alerts (F4)`.

### Câu 9.2 (Hỏi Vy về phần của An — Hỏi chéo!): Vy hãy giải thích cơ chế lưu tiến độ đọc, làm sao phòng chống 2 máy ghi đè nhau và tại sao TCP dùng `ReadSlice('\n')`!
- **Đáp án chuẩn cho Vy:**
  1. TUI gửi `PUT /api/library/:mangaId/progress` kèm JWT và chỉ những trường người dùng thực sự sửa (`current_chapter` và/hoặc `status`).
  2. Backend lấy `UserID` và `SessionID` từ JWT (không bao giờ tin body). Nếu có đổi chapter, gọi gRPC `GetManga` kiểm tra `0 <= chapter <= total_chapters` (nếu chỉ đổi `status` thì không cần gọi catalog!).
  3. Backend chạy SQL transaction trong `users.db`: dùng `COALESCE(?, current_chapter)` và `COALESCE(?, status)` để không ghi đè trường không gửi, đồng thời tăng `version = version + 1` và `RETURNING` bản ghi mới.
  4. **Chỉ sau khi `tx.Commit()` thành công**, backend gọi `Progress.Publish(user, entry)` đẩy sự kiện `progress_updated` (JSON kết thúc bằng `\n`) qua TCP chỉ cho các phiên có cùng `UserID` nhưng khác `SessionID`.
  5. Vì TCP là byte stream có thể tách/gộp gói, cả server và client dùng `bufio.Reader.ReadSlice('\n')` (buffer 8192B) — khác với `bufio.Scanner` vốn chấp nhận nhầm frame thiếu `\n` khi gặp EOF. Phía TUI nhận event so sánh `entry.Version > previous.Version` trước khi cập nhật UI để tránh dữ liệu cũ ghi đè dữ liệu mới.

### Câu 9.3: Trong Report có mục AI Use Record. Hãy nói thật một ví dụ cụ thể AI đã giúp gì, và một lần AI đề xuất sai hoặc các em phải tự kiểm chứng/sửa lại!
- **Ý đồ thầy:** Kiểm tra tính trung thực học thuật và năng lực đánh giá kỹ thuật (spec chấm điểm rõ mục này!).
- **Đáp án chuẩn (khớp Report tr. 7 & `backend-notes.md`):**
  - **Ví dụ cụ thể 1 (Framing EOF):** Khi rà soát TCP reader, AI chỉ ra rủi ro của `bufio.Scanner` với trường hợp kết nối đóng EOF mà thiếu `\n`. Nhóm không tin mù quáng mà viết một probe nhỏ kiểm chứng trên input `{"type":"auth"}` (không `\n`), thấy đúng là `Scanner` chấp nhận còn `ReadSlice('\n')` báo `io.EOF`, sau đó viết regression test thực tế trong [TestProgressReachesOnlySiblingTCP](../../internal/backend/bootstrap/app_test.go#L222-L237).
  - **Ví dụ cụ thể 2 (Windows `Connection: close` & Keyboard Focus):** Nhóm kiểm thử bằng socket TCP thô tách riêng header và body với `Connection: close` mới bắt được lỗi TCP reset ở release route, và dùng `tcell.NewSimulationScreen` để tái hiện lỗi focus không chuyển khỏi thanh menu trên TUI trước khi sửa. Tất cả code AI hỗ trợ tạo khung đều được nhóm kiểm chứng bằng 15 bài test thật (kể cả `-race`) và live separate-process probe.

### Câu 9.4: Khi demo 2 máy trên Wi-Fi trường (hoặc hotspot), nếu từ máy Vy gọi `http://<IP_An>:8080/api/health` bị timeout thì em debug theo thứ tự nào?
- **Ý đồ thầy:** Kiểm tra kỹ năng troubleshooting mạng thực tế (Appendix B).
- **Đáp án chuẩn (5 bước rõ ràng, có hệ thống):**
  1. **Kiểm tra địa chỉ IP & mạng chung:** Chạy `ipconfig` trên máy An xác nhận đúng IPv4 của card Wi-Fi/Hotspot (tránh nhầm IP ảo của WSL/Docker/VMware), kiểm tra 2 máy cùng subnet và không bị **AP Client Isolation** (Wi-Fi công cộng trường hay chặn máy này ping máy kia → chuyển ngay sang điện thoại phát Mobile Hotspot!).
  2. **Kiểm tra địa chỉ bind của Backend:** Xác nhận `API_ADDR`, `TCP_ADDR`, `UDP_ADDR` trên máy An đã bind vào `${demoHost}:8080` (hoặc `0.0.0.0:8080`), **không phải** `127.0.0.1:8080`!
  3. **Kiểm tra tự gọi trên máy An trước:** Gọi `Invoke-RestMethod http://<IP_An>:8080/api/health` ngay trên máy An để cô lập lỗi app vs lỗi mạng.
  4. **Kiểm tra Windows Defender Firewall trên máy An:** Xác nhận profile mạng là **Private** (không phải Public) và đã mở inbound rule cho **TCP 8080**, **TCP 9090**, **UDP 9091** (hoặc cho phép binary `backend.exe`/`go`).
  5. **Nếu HTTP `8080` được nhưng TCP/UDP không hiện Connected/Subscribed:** Kiểm tra riêng cổng `9090/TCP` (`Test-NetConnection <IP_An> -Port 9090`) và firewall rule cho `9091/UDP`, sau đó đăng nhập lại.

### Câu 9.5: Nhóm có làm tính năng tùy chọn F07 (Redis Cache cho `GET /api/manga/:id`) không? Nếu thầy yêu cầu thêm Redis vào thiết kế hiện tại thì em thiết kế Cache-Aside và chống Stale Cache khi có Release như thế nào?
- **Ý đồ thầy:** Câu hỏi phân loại điểm **A / A+**.
- **Đáp án chuẩn:**
  - Nhóm ưu tiên hoàn thiện vững chắc, sạch lỗi và kiểm chứng kỹ 100% tính năng cốt lõi F01–F06 trước nên chưa tích hợp Redis vào build nộp.
  - **Nếu triển khai Redis (Cache-Aside + Invalidation):**
    1. **Đọc (`GET /api/manga/:id`):** Tra key `manga:<id>` trong Redis với timeout ngắn (vd 200ms). Nếu **HIT** → trả JSON kèm header `X-Cache: HIT`. Nếu **MISS** → gọi gRPC `GetManga`, lưu vào Redis với **TTL 30 giây**, trả về kèm `X-Cache: MISS`.
    2. **Ghi (`POST /api/admin/manga/:id/release`):** Commit `UpdateChapters` vào `catalog.db` trước → **xóa (invalidate) key `manga:<id>`** trên Redis trước khi trả `200 OK` và gửi UDP alert.
    3. **Chống Race Condition (Stale Repopulation):** Nếu 1 request đọc cũ bị MISS đang chạy gRPC song song với 1 lệnh Release vừa commit và xóa cache, request đọc cũ có thể ghi đè ngược chapter cũ vào Redis! Cách chống: dùng **per-manga mutex / singleflight** hoặc **so sánh `total_chapters` / version** (hoặc Lua script trong Redis chỉ ghi khi `new_total >= cached_total`).
    4. **Fault Tolerance khi Redis sập:** Fall back gọi trực tiếp gRPC (coi như MISS), hệ thống vẫn sống bình thường. Nếu lệnh `DEL` sau release thất bại, dùng cơ chế **in-memory bypass map theo `manga_id`** (kết hợp TTL 30s) để bỏ qua cache cho manga đó đến khi TTL hết hạn.

### Câu 9.6: Còn nhược điểm / bug tiềm ẩn nào trong code hiện tại mà nhóm tự nhận thấy có thể cải thiện nếu có thêm thời gian?
- **Ý đồ thầy:** Kiểm tra độ sâu đọc hiểu code của chính mình (trả lời trúng điểm thật trong code thầy cực kỳ đánh giá cao!).
- **Đáp án chuẩn (chỉ đúng 4 điểm thật trong codebase):**
  1. **Stale Search Race ở TUI Discover ([tui/discovery/screen.go](../../internal/tui/discovery/screen.go#L70-L101)):** Nếu bấm Search 2 lần liên tiếp nhanh với 2 từ khóa khác nhau, chưa có sequence counter/request ID để hủy kết quả search cũ nếu nó về sau kết quả mới.
  2. **Thiếu WebSocket Ping/Pong Heartbeat ([chat/hub.go](../../internal/backend/chat/hub.go)):** Chưa phát hiện nhanh half-open TCP khi phòng chat im lặng.
  3. **Thiếu unit test riêng trong `internal/catalog`:** Nên bổ sung `internal/catalog/store_test.go` để test độc lập seed idempotency và concurrent `UpdateChapters`.
  4. **Bảo mật Transport & Revocation:** Bật TLS/WSS/mTLS khi ra mạng công cộng, dùng `subtle.ConstantTimeCompare` cho `ADMIN_DEMO_KEY`, và thêm cơ chế thu hồi session khi logout.

---

## Phần 10: Kịch Bản "Live Adaptation / Debug Tại Chỗ" (2–5 Phút)

> [!TIP]
> Trong buổi bảo vệ, giảng viên thường yêu cầu chỉnh sửa **1 thay đổi nhỏ trực tiếp trên IDE** và chạy lại test/demo để chứng minh bạn làm chủ codebase. Dưới đây là **6 đề bài có xác suất ra cao nhất** cùng vị trí file/dòng chính xác!

### Bài tập 1: *"Mở rộng tính năng tìm kiếm Discover để tìm được theo cả `author` (tác giả) hoặc `genres` (thể loại), không chỉ `title`!"*
- **File cần mở:** [internal/catalog/store.go](../../internal/catalog/store.go#L97-L115)
- **Đoạn code hiện tại (dòng 99–100):**
  ```sql
  SELECT id,title,author,genres,status,total_chapters,description
  FROM manga WHERE ? = '' OR lower(title) LIKE ? ORDER BY title
  ```
- **Cách sửa trong 30 giây:**
  ```sql
  SELECT id,title,author,genres,status,total_chapters,description
  FROM manga
  WHERE ? = '' OR lower(title) LIKE ? OR lower(author) LIKE ? OR lower(genres) LIKE ?
  ORDER BY title
  ```
  Truyền tham số: `query, "%"+query+"%", "%"+query+"%", "%"+query+"%"`.
- **Cách verify:** Restart `cmd/catalog` (không cần restart backend!), gõ `Oda` hoặc `Sports` trong TUI Discover → ra ngay `One Piece` / `Haikyu!!`, `Blue Lock`, `Initial D`!

### Bài tập 2: *"Chứng minh cho thầy thấy DeadlineExceeded trả về HTTP 503 sau đúng timeout (chứ không phải fail-fast 3ms khi tắt catalog)!"*
- **File cần mở:** [internal/catalog/service.go](../../internal/catalog/service.go#L19-L33)
- **Cách mô phỏng trong 30 giây:** Thêm một đoạn chờ tôn trọng `ctx.Done()` vào đầu hàm `SearchManga`:
  ```go
  select {
  case <-time.After(3 * time.Second):
  case <-ctx.Done():
      return nil, status.FromContextError(ctx.Err()).Err()
  }
  ```
- **Cách verify:** Để `CATALOG_RPC_TIMEOUT=1s` (hoặc mặc định `2s`), chạy `Measure-Command { try { Invoke-RestMethod http://127.0.0.1:8080/api/manga?q=one } catch { $_.Exception.Response.StatusCode } }` → đo thấy trả `503` sau đúng ~1s–2s (khác hẳn 3ms khi tắt hẳn server!).

### Bài tập 3: *"Chứng minh trực tiếp trên live demo rằng khi JWT hết hạn, server tự đá văng kết nối TCP và WebSocket đang mở!"*
- **File cần mở:** [internal/backend/accounts/token.go](../../internal/backend/accounts/token.go#L44)
- **Cách sửa nhanh:** Đổi `now.Add(8 * time.Hour)` thành `now.Add(15 * time.Second)`.
- **Cách verify:** Restart backend, đăng nhập trên TUI, vào Discussion join `general` (thấy `TCP Connected · UDP Subscribed · chat Connected`). Chờ đúng 15 giây không đụng gì → thanh trạng thái tự chuyển `TCP Sign in again` và `chat Disconnected`! (Hoặc chạy ngay test có sẵn: `go test -v ./internal/backend/bootstrap -run TestExpiredLoginCannotKeepSocketsOpen`).

### Bài tập 4: *"Cho phép người dùng xóa một manga khỏi thư viện (`DELETE /api/library/:mangaId`) hoặc gửi thêm `title` trong gói UDP alert `new_chapter`!"*
- **Nếu thầy yêu cầu thêm `title` vào UDP alert:**
  1. [internal/backend/alerts/udp.go](../../internal/backend/alerts/udp.go#L14-L20): thêm field `Title string \`json:"title,omitempty"\`` vào struct `Message`, và trong `Publish(manga)` truyền `Title: manga.Title`.
  2. [internal/tui/notifications/udp.go](../../internal/tui/notifications/udp.go#L10-L16): thêm `Title string \`json:"title,omitempty"\`` vào struct `Message`.
  3. [internal/tui/notifications/screen.go](../../internal/tui/notifications/screen.go#L33): đổi `message.MangaID` thành dùng `message.Title` (fallback về `message.MangaID` nếu rỗng).
  4. Chạy `go test -count=1 ./internal/backend/alerts/...` để verify không vỡ test cũ!

### Bài tập 5: *"Giả sử thầy muốn giới hạn mỗi tài khoản chỉ được có tối đa 1 kết nối TCP, hoặc muốn gửi luôn thông báo hệ thống `<username> joined <room>` vào phòng chat khi có người mới vào!"*
- **Nếu thầy yêu cầu thêm thông báo join room trong WebSocket:**
  - Mở [internal/backend/chat/hub.go](../../internal/backend/chat/hub.go#L67-L74): sau dòng `h.send(c, contract.ChatMessage{Type: "joined", Room: msg.Room})`, duyệt `for other, otherRoom := range h.rooms` và gửi `ChatMessage{Type: "chat", Room: msg.Room, Sender: "system", Text: c.username + " joined the room"}` (lưu ý: nếu sửa vậy có thể ảnh hưởng assertion đọc message kế tiếp trong `TestWebSocketRoomsAndDisconnect` — nhớ chủ động nói với thầy trước khi sửa để ghi điểm tư duy Regression Shield!).

### Bài tập 6: *"Thầy sửa sai 1 điều kiện validation (ví dụ bỏ check `*input.CurrentChapter > manga.TotalChapters`) — em hãy tìm lỗi và chạy đúng bài test phát hiện nó!"*
- **File cần chỉ ngay:** [internal/backend/library/http.go](../../internal/backend/library/http.go#L81-L86).
- **Lệnh chạy đúng 1 test mục tiêu (nhanh gọn):**
  ```powershell
  go test -v -count=1 ./internal/backend/bootstrap -run "TestAccountsLibraryAndRestart|TestProgressReachesOnlySiblingTCP"
  ```
  → Test sẽ fail ngay lập tức khi chapter `31` (vượt `TotalChapters = 30`) không trả về `400`!

---

## Bảng Tóm Tắt Nhanh Các Con Số & Thông Số Phải Thuộc Lòng Khi Bảo Vệ

| Thông số | Giá trị thực tế trong code | Nơi khai báo |
|---|---|---|
| Cổng mặc định | HTTP/WS `:8080`, TCP `:9090`, UDP `:9091`, gRPC `:9092` | `cmd/backend/main.go`, `cmd/catalog/main.go`, `.env.example` |
| Seed catalog | **30 manga** độc nhất, **15 thể loại** (`One Piece` = 1130 ch.) | `internal/catalog/seed.go` |
| Giới hạn JSON HTTP body | **16 KB** (`16*1024`) + `DisallowUnknownFields()` | `internal/backend/httpjson/json.go` |
| Độ dài Username / Password | Username `1–40 bytes`, Password `6–72 bytes` (bcrypt `DefaultCost = 10`) | `internal/backend/accounts/http.go` |
| JWT Secret & Lifetime | Secret `>= 32 bytes`, thuật toán `HS256`, Issuer `mangahub`, hạn **8 giờ**, `sid` = 16 random bytes | `internal/backend/accounts/token.go` |
| Buffer & Timeout TCP | Frame max **8192 bytes** (`ReadSlice('\n')`), Auth timeout **5s**, Write deadline **2s**, Channel size **16**, Reconnect **2s** | `internal/backend/progress/hub.go`, `internal/tui/library/tcp.go` |
| Thông số UDP Alerts | Server TTL **90s** (bị chặn bởi JWT exp), Client renew **30s**, Retry khi mất ACK **3s**, Buffer **2048 bytes** | `internal/backend/alerts/udp.go`, `internal/tui/notifications/udp.go` |
| Thông số WebSocket Chat | Read limit **4096 bytes**, Handshake **3s**, Write deadline **2s**, Channel size **16**, Room `1–32 bytes`, Text `1–500 bytes` | `internal/backend/chat/hub.go` |
| gRPC Timeout & SQLite | RPC timeout mặc định **2s** (probe dùng 700ms, stop trả 503 trong 3ms); SQLite `SetMaxOpenConns(1)`, `_busy_timeout=5000` | `internal/backend/catalogclient/client.go`, `store.go` |
| Bộ Test Tự Động | **15 test cases** pass cả `go test -count=1 ./...` và `go test -race -p 1 -count=1 ./...` | `bootstrap/`, `alerts/`, `catalogclient/`, `discovery/`, `releases/`, `shell/` |
