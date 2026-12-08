package handler

import (
	"encoding/json"
	"testing"
)

func TestChangeBalanceRequestDecode(t *testing.T) {
	tests := []struct {
		name       string
		json       string
		wantAmount *int64
		wantErr    bool
	}{
		{
			name:       "valid amount",
			json:       `{"walletId":"abc","operationType":"DEPOSIT","amount":100}`,
			wantAmount: int64Ptr(100),
		},
		{
			name: "missing amount",
			json: `{"walletId":"abc","operationType":"DEPOSIT"}`,
		},
		{
			name: "null amount",
			json: `{"walletId":"abc","operationType":"DEPOSIT","amount":null}`,
		},
		{
			name:       "zero amount",
			json:       `{"walletId":"abc","operationType":"DEPOSIT","amount":0}`,
			wantAmount: int64Ptr(0),
		},
		{
			name:    "string instead of number",
			json:    `{"walletId":"abc","operationType":"DEPOSIT","amount":"100"}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req ChangeBalanceRequest

			err := json.Unmarshal([]byte(tt.json), &req)

			if (err != nil) != tt.wantErr {
				t.Fatalf("Unmarshal() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			if tt.wantAmount == nil && req.Amount != nil {
				t.Fatalf("Amount = %v, want nil", *req.Amount)
			}

			if tt.wantAmount != nil {
				if req.Amount == nil {
					t.Fatal("Amount = nil, want non-nil")
				}

				if *req.Amount != *tt.wantAmount {
					t.Errorf("Amount = %d, want %d", *req.Amount, *tt.wantAmount)
				}
			}
		})
	}
}

func int64Ptr(v int64) *int64 {
	return &v
}
