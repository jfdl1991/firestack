package doh

import "testing"

func TestParseOdohProxyURL(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantURL string
		wantErr bool
	}{
		{name: "optional", raw: ""},
		{name: "bare domain", raw: "proxy.example", wantURL: "https://proxy.example/proxy"},
		{name: "domain with port", raw: "proxy.example:8443", wantURL: "https://proxy.example:8443/proxy"},
		{name: "https URL", raw: "https://proxy.example", wantURL: "https://proxy.example/proxy"},
		{name: "uppercase HTTPS URL", raw: "HTTPS://proxy.example", wantURL: "https://proxy.example/proxy"},
		{name: "https URL with path", raw: "https://proxy.example/odoh", wantURL: "https://proxy.example/odoh"},
		{name: "http rejected", raw: "http://proxy.example", wantErr: true},
		{name: "invalid URL rejected", raw: "https://", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseOdohProxyURL(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseOdohProxyURL(%q) error = %v, wantErr %t", tt.raw, err, tt.wantErr)
			}
			if tt.wantErr || tt.wantURL == "" {
				if got != nil {
					t.Fatalf("parseOdohProxyURL(%q) = %v, want nil", tt.raw, got)
				}
				return
			}
			if got.String() != tt.wantURL {
				t.Errorf("parseOdohProxyURL(%q) = %q, want %q", tt.raw, got, tt.wantURL)
			}
		})
	}
}
