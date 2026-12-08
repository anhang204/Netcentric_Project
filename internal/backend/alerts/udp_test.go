package alerts

import (
	"encoding/json"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/anhang204/Netcentric_Project/internal/contract"
)

func TestSubscribeReceiveAlertAndUnsubscribe(t *testing.T) {
	identity := contract.Identity{UserID: 7, Username: "alice", SessionID: "test-session", ExpiresAt: time.Now().Add(time.Minute)}
	server, err := Start("127.0.0.1:0", func(token string) (contract.Identity, error) {
		if token != "valid-token" {
			return contract.Identity{}, errors.New("invalid token")
		}
		return identity, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.Close() })
	remote, err := net.ResolveUDPAddr("udp", server.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	client, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4zero})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.SetReadDeadline(time.Now().Add(time.Second))
	send := func(kind string) {
		t.Helper()
		data, _ := json.Marshal(Message{Type: kind, Token: "valid-token"})
		if _, err := client.WriteToUDP(data, remote); err != nil {
			t.Fatal(err)
		}
	}
	read := func() Message {
		t.Helper()
		buffer := make([]byte, 1024)
		n, _, err := client.ReadFromUDP(buffer)
		if err != nil {
			t.Fatal(err)
		}
		var message Message
		if err := json.Unmarshal(buffer[:n], &message); err != nil {
			t.Fatal(err)
		}
		return message
	}

	send("subscribe")
	if ack := read(); ack.Type != "subscribed" || ack.ExpiresAt == "" {
		t.Fatalf("unexpected subscription acknowledgment: %+v", ack)
	}
	server.Publish(contract.Manga{ID: "one-piece", TotalChapters: 101})
	if alert := read(); alert.Type != "new_chapter" || alert.MangaID != "one-piece" || alert.Chapter != 101 {
		t.Fatalf("unexpected alert: %+v", alert)
	}
	send("unsubscribe")
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		server.mu.Lock()
		remaining := len(server.subs)
		server.mu.Unlock()
		if remaining == 0 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	client.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	server.Publish(contract.Manga{ID: "one-piece", TotalChapters: 102})
	if _, _, err := client.ReadFromUDP(make([]byte, 1024)); err == nil {
		t.Fatal("received an alert after unsubscribing")
	} else if timeout, ok := err.(net.Error); !ok || !timeout.Timeout() {
		t.Fatalf("unexpected UDP read error: %v", err)
	}
}
