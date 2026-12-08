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
	defer send("unsubscribe")
	send("subscribe")
	status(onStatus, "Waiting for subscription acknowledgment")
	lastSent := time.Now()
	acknowledged := false
	renew := time.NewTicker(30 * time.Second)
	defer renew.Stop()
	buffer := make([]byte, 2048)
	for ctx.Err() == nil {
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
