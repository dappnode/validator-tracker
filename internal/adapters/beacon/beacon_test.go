package beacon

import (
	"context"
	"net"
	"net/http"
	"testing"

	"github.com/dappnode/validator-tracker/internal/application/domain"
)

// TestBeaconAdapter_DelayedStart checks that the adapter works when the beacon node starts after it
func TestBeaconAdapter_DelayedStart(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()

	adapter, err := NewBeaconAdapter("http://" + address)
	if err != nil {
		t.Fatalf("expected no error without a beacon node, got %v", err)
	}
	ctx := context.Background()
	if _, err := adapter.GetSyncStatus(ctx); err == nil {
		t.Error("expected an error for the sync status without a beacon node")
	}
	if _, err := adapter.GetJustifiedEpoch(ctx); err == nil {
		t.Error("expected an error for the justified epoch without a beacon node")
	}

	listener, err = net.Listen("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	const checkpoint = `{"epoch":"7","root":"0x0000000000000000000000000000000000000000000000000000000000000000"}`
	responses := map[string]string{
		"/eth/v1/node/syncing":                            `{"data":{"head_slot":"100","sync_distance":"40","is_syncing":true,"is_optimistic":true}}`,
		"/eth/v1/node/version":                            `{"data":{"version":"test/v1.0.0"}}`,
		"/eth/v1/beacon/states/head/finality_checkpoints": `{"data":{"previous_justified":` + checkpoint + `,"current_justified":` + checkpoint + `,"finalized":` + checkpoint + `}}`,
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(responses[r.URL.Path]))
	})}
	go server.Serve(listener)
	defer server.Close()

	status, err := adapter.GetSyncStatus(ctx)
	if want := (domain.SyncStatus{IsSyncing: true, IsOptimistic: true, SlotsBehind: 40}); err != nil || status != want {
		t.Errorf("expected %+v, got %+v, error %v", want, status, err)
	}
	if epoch, err := adapter.GetJustifiedEpoch(ctx); err != nil || epoch != 7 {
		t.Errorf("expected epoch 7, got %d, error %v", epoch, err)
	}
}
