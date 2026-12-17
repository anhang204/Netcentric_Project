# MangaHub

## Prerequisites

- Go 1.25 or later and a C compiler available on `PATH` for `go-sqlite3`. Set `CGO_ENABLED=1` if your Go installation disables it.
- A terminal that supports `tview`. The integrated app uses the separate catalog process to supply manga details and chapter limits.

## Run

From the project root, use `.env.example` as the list of settings. Go reads environment variables from each process, so set the required values in each terminal. SQLite uses `go-sqlite3`; Windows needs GCC on `PATH` and CGO enabled.

Open three PowerShell terminals in the project root. Start the catalog first:

```powershell
$env:CGO_ENABLED = '1'
$env:CATALOG_ADDR = '127.0.0.1:9092'
go run ./cmd/catalog
```

In the second terminal, start the backend:

```powershell
$env:CGO_ENABLED = '1'
$env:JWT_SECRET = 'replace-with-a-local-secret-of-32-or-more-bytes'
$env:ADMIN_DEMO_KEY = 'local-demo-key'
go run ./cmd/backend
```

The default addresses are HTTP and WebSocket at `127.0.0.1:8080`, TCP at `127.0.0.1:9090`, UDP at `127.0.0.1:9091` and gRPC at `127.0.0.1:9092`. In the third terminal, start the TUI:

```powershell
go run ./cmd/tui
```

Register local synthetic users such as `alice`, `bob` and `charlie` with `demo-password` through the login/register screen. Use F1 for Discover, F2 for My Library, F3 for Discussion, F4 for Alerts, F5 for Help, and F6 to return to the menu. In Discover, use Enter to search, the arrow keys to select a result, Enter to add it, and Esc to return to the search form.

To trigger a release alert, set `$api` to the backend URL and `$env:ADMIN_DEMO_KEY` to the backend's demo key in the terminal issuing the request. For the two-device demo, use An's LAN IP in `$api`.

```powershell
$api = 'http://127.0.0.1:8080'
$login = Invoke-RestMethod "$api/api/auth/login" -Method Post -ContentType 'application/json' -Body '{"username":"alice","password":"demo-password"}'
$headers = @{ Authorization = "Bearer $($login.token)"; 'X-Admin-Demo-Key' = $env:ADMIN_DEMO_KEY }
$manga = Invoke-RestMethod "$api/api/manga/one-piece"
$release = @{ total_chapters = [int]$manga.total_chapters + 1 } | ConvertTo-Json -Compress
Invoke-RestMethod "$api/api/admin/manga/one-piece/release" -Method Post -Headers $headers -ContentType 'application/json' -Body $release
```

## Demo on two devices

Connect An's and Vy's devices to the same private Wi-Fi or hotspot. On An's device, run `ipconfig` and find the IPv4 address of the adapter on that network. Replace `192.168.1.20` below with that address.

Start the catalog on An's device at `127.0.0.1:9092` with `go run ./cmd/catalog`. In a second terminal on An's device, start the backend with these settings:

```powershell
$demoHost = '192.168.1.20'
$env:API_ADDR = "${demoHost}:8080"
$env:TCP_ADDR = "${demoHost}:9090"
$env:UDP_ADDR = "${demoHost}:9091"
$env:CATALOG_ADDR = '127.0.0.1:9092'
$env:JWT_SECRET = [guid]::NewGuid().ToString('N')
$env:ADMIN_DEMO_KEY = [guid]::NewGuid().ToString('N')
go run ./cmd/backend
```

Open a TUI terminal on each device. Use An's address in both terminals:

```powershell
$demoHost = '192.168.1.20'
$env:API_ADDR = "${demoHost}:8080"
$env:TCP_ADDR = "${demoHost}:9090"
$env:UDP_ADDR = "${demoHost}:9091"
Invoke-RestMethod "http://${demoHost}:8080/api/health"
go run ./cmd/tui
```

Check `/api/health` from Vy's device before the demo. If the request fails, check the IP, whether the devices can reach each other on the network, and whether inbound TCP `8080` and `9090` and UDP `9091` are allowed on An's private network. Catalog gRPC stays on An's device.

1. Log in as the same synthetic account on both devices. Find and add a manga, change its chapter on An's TUI, and show the update on Vy's TUI.
2. Open Alerts on both devices. The TUI subscribes at login. Wait for `UDP: Subscribed`, trigger a release with the commands above, and show the notification on each device.
3. Log Vy into a different synthetic account and join the same chat room from both devices. Exchange messages. Use a third TUI session on either device for the separate-account and separate-room checks.
4. Stop and restart the catalog to demonstrate the controlled discovery error and recovery. Restart the backend with the same database path and verify the account and reading progress.

## Verify

```powershell
go test -count=1 ./...
go vet ./...
go test -race -count=1 ./...
```

The automated tests use temporary data. The live demo uses the separate catalog process and the two SQLite databases. UDP alerts use best-effort delivery. Chat messages are held in memory for the live conversation.
