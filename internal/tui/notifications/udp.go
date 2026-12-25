// [DEMO FLOW 4 & 7 - TUI UDP ALERT SUBSCRIBER (:9091)]
// Uses ONE OS-assigned local UDP socket for both sending "subscribe" and receiving "new_chapter"
// so the backend records the exact listening IP:port from ReadFromUDP (supports multiple TUIs per host).
// Retries every 3s if ACK is lost, renews every 30s (vs 90s server TTL), and sends "unsubscribe" on Logout.
package notifications

import (
	"context"
	"encoding/json"
	"net"
	"time"
)

type Message struct {
	Type      string `json:"type"`
	Token     string `json:"token,omitempty"`
	MangaID   string `json:"manga_id,omitempty"`
	Chapter   int    `json:"chapter,omitempty"`
	ExpiresAt string `json:"expires_at,omitempty"`
}

// RunUDP keeps one UDP socket open for both subscription requests and alerts.
func RunUDP(ctx context.Context, address, token string, onAlert func(Message), onStatus func(string)) {
	server, err := net.ResolveUDPAddr("udp", address)
	if err != nil {
		status(onStatus, "Invalid UDP address")
		return
	}
	// Step 1: Bind an OS-assigned ephemeral local port (IPv4zero, port 0) so multiple TUI instances
	// on the same device do not collide and backend replies reach this exact socket.
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4zero})
	if err != nil {
		status(onStatus, "UDP socket unavailable")
		return
	}
	defer conn.Close()
	send := func(kind string) {
		data, _ := json.Marshal(Message{Type: kind, Token: token})
		_, _ = conn.WriteToUDP(data, server)
	}
	// Step 2: Ensure best-effort unsubscribe is sent to backend when ctx is canceled on Logout.
	defer send("unsubscribe")
	// Step 3: Send initial authenticated subscribe datagram and wait for "subscribed" ACK.
	send("subscribe")
	status(onStatus, "Waiting for subscription acknowledgment")
	lastSent := time.Now()
	acknowledged := false
	// Renew every 30s (well below the backend's 90s TTL, tolerating up to 2 dropped renewals).
	renew := time.NewTicker(30 * time.Second)
	defer renew.Stop()
	buffer := make([]byte, 2048)
	for ctx.Err() == nil {
		// Step 4: Use a short 1s read deadline so this loop wakes up promptly for renewals,
		// 3s ACK retries, and Logout cancellation without busy-waiting.
		_ = conn.SetReadDeadline(time.Now().Add(time.Second))
		n, _, err := conn.ReadFromUDP(buffer)
		if err == nil {
			var message Message
			if json.Unmarshal(buffer[:n], &message) == nil {
				switch message.Type {
				case "subscribed":
					acknowledged = true
					status(onStatus, "Subscribed")
				case "new_chapter":
					if onAlert != nil {
						onAlert(message)
					}
				}
			}
		} else if networkError, ok := err.(net.Error); !ok || !networkError.Timeout() {
			status(onStatus, "UDP connection ended")
			return
		}
		// Step 5: Periodic 30s renewal or exit immediately if Logout canceled ctx.
		select {
		case <-ctx.Done():
			return
		case <-renew.C:
			send("subscribe")
			lastSent = time.Now()
			if acknowledged {
				status(onStatus, "Renewing subscription")
			}
		default:
		}
		// Step 6: If the initial "subscribe" or its "subscribed" ACK was lost on UDP, retry every 3s.
		if !acknowledged && time.Since(lastSent) > 3*time.Second {
			status(onStatus, "No UDP acknowledgment; retrying")
			send("subscribe")
			lastSent = time.Now()
		}
	}
}

func status(callback func(string), value string) {
	if callback != nil {
		callback(value)
	}
}
