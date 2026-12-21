package config

import "testing"

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{"all set", map[string]string{"ADDR": ":3000"}, Config{Addr: ":3000"}, false},
		{"default address", map[string]string{}, Config{Addr: ":8080"}, false},
		{"empty address", map[string]string{"ADDR": ""}, Config{Addr: ":8080"}, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := LoadConfig(func(k string) string { return test.env[k] })
			if (err != nil) != test.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, test.wantErr)
			}
			if got != test.want {
				t.Fatalf("got = %v, want = %v", got, test.want)
			}
		})
	}
}
