package notifier

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dappnode/validator-tracker/internal/application/domain"
	"github.com/dappnode/validator-tracker/internal/application/ports"
)

func TestDutiesUnknownPayloads(t *testing.T) {
	domain.InitNotifications("hoodi")
	var got NotificationPayload
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = NotificationPayload{}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("failed to decode payload: %v", err)
		}
	}))
	defer server.Close()
	n := NewNotifier(server.URL, "", "", "hoodi", "web3signer-hoodi.dnp.dappnode.eth")

	if err := n.SendDutiesUnknownNot("the beacon node does not answer"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if *got.CorrelationId != "hoodi-validator-duties-unknown" || *got.Status != Triggered || *got.Priority != High || !*got.IsBanner {
		t.Errorf("unexpected payload: %+v", got)
	}
	if !strings.Contains(got.Body, "for 30 minutes: the beacon node does not answer.") {
		t.Errorf("unexpected body: %s", got.Body)
	}

	if err := n.SendDutiesKnownNot(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if *got.CorrelationId != "hoodi-validator-duties-unknown" || *got.Status != Resolved || *got.Priority != Low || *got.IsBanner {
		t.Errorf("unexpected payload: %+v", got)
	}
}

func TestSendNotification_Unreachable(t *testing.T) {
	domain.InitNotifications("hoodi")
	status, delay := http.StatusOK, time.Duration(0)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		w.WriteHeader(status)
	}))
	n := NewNotifier(server.URL, "", "", "hoodi", "web3signer-hoodi.dnp.dappnode.eth")
	n.HTTPClient.Timeout = 100 * time.Millisecond

	status = http.StatusInternalServerError
	if err := n.SendDutiesKnownNot(); err == nil || errors.Is(err, ports.ErrNotifierUnreachable) {
		t.Errorf("expected another error for a failed request, got %v", err)
	}
	status, delay = http.StatusOK, 200*time.Millisecond
	if err := n.SendDutiesKnownNot(); err == nil || errors.Is(err, ports.ErrNotifierUnreachable) {
		t.Errorf("expected another error for a request without answer, got %v", err)
	}
	server.Close()
	if err := n.SendDutiesKnownNot(); !errors.Is(err, ports.ErrNotifierUnreachable) {
		t.Errorf("expected ErrNotifierUnreachable for a closed port, got %v", err)
	}
	n.HTTPClient.Transport = &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}}
	if err := n.SendDutiesKnownNot(); !errors.Is(err, ports.ErrNotifierUnreachable) {
		t.Errorf("expected ErrNotifierUnreachable for a connection that is never opened, got %v", err)
	}
}
