package hostup

import (
	"testing"
	"time"

	"github.com/libdns/libdns"
)

func TestToLibdnsRecord(t *testing.T) {
	const zone = "example.com"
	tests := []struct {
		name  string
		input hostupRecord
		want  libdns.RR
	}{
		{
			name: "A record",
			input: hostupRecord{
				ID:    "drr_123",
				Type:  "A",
				Name:  "www.example.com",
				Value: "192.0.2.1",
				TTL:   3600,
			},
			want: libdns.RR{
				Type: "A",
				Name: "www",
				Data: "192.0.2.1",
				TTL:  3600 * time.Second,
			},
		},
		{
			name: "TXT record at apex",
			input: hostupRecord{
				ID:    "drr_456",
				Type:  "TXT",
				Name:  "example.com",
				Value: "v=spf1 include:_spf.google.com ~all",
				TTL:   300,
			},
			want: libdns.RR{
				Type: "TXT",
				Name: "@",
				Data: "v=spf1 include:_spf.google.com ~all",
				TTL:  300 * time.Second,
			},
		},
		{
			name: "CNAME record",
			input: hostupRecord{
				ID:    "drr_789",
				Type:  "CNAME",
				Name:  "blog.example.com",
				Value: "blog.hostup.se",
				TTL:   3600,
			},
			want: libdns.RR{
				Type: "CNAME",
				Name: "blog",
				Data: "blog.hostup.se",
				TTL:  3600 * time.Second,
			},
		},
		{
			name: "MX record with priority",
			input: hostupRecord{
				ID:       "drr_mx",
				Type:     "MX",
				Name:     "example.com",
				Value:    "mail.example.com",
				TTL:      3600,
				Priority: func() *int { p := 10; return &p }(),
			},
			want: libdns.RR{
				Type: "MX",
				Name: "@",
				Data: "10 mail.example.com",
				TTL:  3600 * time.Second,
			},
		},
		{
			name: "ACME challenge record",
			input: hostupRecord{
				ID:    "drr_acme",
				Type:  "TXT",
				Name:  "_acme-challenge.example.com",
				Value: "token123",
				TTL:   120,
			},
			want: libdns.RR{
				Type: "TXT",
				Name: "_acme-challenge",
				Data: "token123",
				TTL:  120 * time.Second,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toLibdnsRecord(tt.input, zone)
			rr := got.RR()

			if rr.Type != tt.want.Type {
				t.Errorf("Type = %q, want %q", rr.Type, tt.want.Type)
			}
			if rr.Name != tt.want.Name {
				t.Errorf("Name = %q, want %q", rr.Name, tt.want.Name)
			}
			if rr.Data != tt.want.Data {
				t.Errorf("Data = %q, want %q", rr.Data, tt.want.Data)
			}
			if rr.TTL != tt.want.TTL {
				t.Errorf("TTL = %v, want %v", rr.TTL, tt.want.TTL)
			}
		})
	}
}

func TestToHostupRecord(t *testing.T) {
	const zone = "example.com"
	priority := 10
	tests := []struct {
		name  string
		input libdns.RR
		want  hostupRecord
	}{
		{
			name: "A record",
			input: libdns.RR{
				Type: "A",
				Name: "www",
				Data: "192.0.2.1",
				TTL:  3600 * time.Second,
			},
			want: hostupRecord{
				Type:  "A",
				Name:  "www.example.com",
				Value: "192.0.2.1",
				TTL:   3600,
			},
		},
		{
			name: "TXT record",
			input: libdns.RR{
				Type: "TXT",
				Name: "_acme-challenge",
				Data: "abcd1234",
				TTL:  120 * time.Second,
			},
			want: hostupRecord{
				Type:  "TXT",
				Name:  "_acme-challenge.example.com",
				Value: "abcd1234",
				TTL:   120,
			},
		},
		{
			name: "MX record with priority in data",
			input: libdns.RR{
				Type: "MX",
				Name: "@",
				Data: "10 mail.example.com",
				TTL:  3600 * time.Second,
			},
			want: hostupRecord{
				Type:     "MX",
				Name:     "example.com",
				Value:    "mail.example.com",
				TTL:      3600,
				Priority: &priority,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toHostupRecord(tt.input, zone)

			if got.Type != tt.want.Type {
				t.Errorf("Type = %q, want %q", got.Type, tt.want.Type)
			}
			if got.Name != tt.want.Name {
				t.Errorf("Name = %q, want %q", got.Name, tt.want.Name)
			}
			if got.Value != tt.want.Value {
				t.Errorf("Value = %q, want %q", got.Value, tt.want.Value)
			}
			if got.TTL != tt.want.TTL {
				t.Errorf("TTL = %d, want %d", got.TTL, tt.want.TTL)
			}
			if tt.want.Priority != nil {
				if got.Priority == nil {
					t.Error("Priority is nil, want non-nil")
				} else if *got.Priority != *tt.want.Priority {
					t.Errorf("Priority = %d, want %d", *got.Priority, *tt.want.Priority)
				}
			}
		})
	}
}

func TestParseMXValue(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantPrio int
		wantTgt  string
		wantOK   bool
	}{
		{
			name:     "valid MX value",
			input:    "10 mail.example.com",
			wantPrio: 10,
			wantTgt:  "mail.example.com",
			wantOK:   true,
		},
		{
			name:     "MX with priority 0",
			input:    "0 mail.example.com",
			wantPrio: 0,
			wantTgt:  "mail.example.com",
			wantOK:   true,
		},
		{
			name:     "MX with high priority",
			input:    "65535 backup.example.com",
			wantPrio: 65535,
			wantTgt:  "backup.example.com",
			wantOK:   true,
		},
		{
			name:     "no priority (plain target)",
			input:    "mail.example.com",
			wantPrio: 0,
			wantTgt:  "mail.example.com",
			wantOK:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prio, tgt, ok := parseMXValue(tt.input)
			if ok != tt.wantOK {
				t.Errorf("ok = %v, want %v", ok, tt.wantOK)
			}
			if prio != tt.wantPrio {
				t.Errorf("priority = %d, want %d", prio, tt.wantPrio)
			}
			if tgt != tt.wantTgt {
				t.Errorf("target = %q, want %q", tgt, tt.wantTgt)
			}
		})
	}
}
