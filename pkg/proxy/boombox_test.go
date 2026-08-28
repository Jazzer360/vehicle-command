package proxy

import (
	"context"
	"testing"
)

func TestRemoteBoomboxCommand(t *testing.T) {
	tests := []struct {
		name    string
		params  RequestParameters
		wantErr bool
	}{
		{name: "default random fart", params: RequestParameters{}},
		{name: "explicit random fart", params: RequestParameters{"sound": float64(0)}},
		{name: "locate ping", params: RequestParameters{"sound": float64(2000)}},
		{name: "max uint32", params: RequestParameters{"sound": float64(4294967295)}},
		{name: "negative", params: RequestParameters{"sound": float64(-1)}, wantErr: true},
		{name: "fractional", params: RequestParameters{"sound": 1.5}, wantErr: true},
		{name: "too large", params: RequestParameters{"sound": float64(4294967296)}, wantErr: true},
		{name: "wrong type", params: RequestParameters{"sound": "fart"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			action, err := ExtractCommandAction(context.Background(), "remote_boombox", tt.params)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				if action != nil {
					t.Fatal("expected nil action on invalid input")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if action == nil {
				t.Fatal("expected remote boombox action")
			}
		})
	}
}
