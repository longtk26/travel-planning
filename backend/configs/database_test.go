package configs

import "testing"

func TestDSN(t *testing.T) {
	fields := DatabaseConfig{Host: "localhost", Port: "5432", User: "postgres", Password: "pw", Name: "tp", SSLMode: "disable"}

	cases := []struct {
		name string
		cfg  DatabaseConfig
		want string
	}{
		{"fields when no URL", fields,
			"host=localhost user=postgres password=pw dbname=tp port=5432 sslmode=disable TimeZone=UTC"},
		{"URL wins and keeps sslmode", func() DatabaseConfig {
			c := fields
			c.URL = "postgresql://owner:p%40ss@ep-x.aws.neon.tech/neondb?sslmode=require"
			return c
		}(), "postgresql://owner:p%40ss@ep-x.aws.neon.tech/neondb?TimeZone=UTC&sslmode=require"},
		{"URL keeps its own time zone", DatabaseConfig{URL: "postgres://u:p@h:5433/db?timezone=Asia%2FHo_Chi_Minh"},
			"postgres://u:p@h:5433/db?timezone=Asia%2FHo_Chi_Minh"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.cfg.DSN()
			if err != nil {
				t.Fatalf("DSN() error = %v", err)
			}
			if got != tc.want {
				t.Fatalf("DSN() = %q, want %q", got, tc.want)
			}
		})
	}

	for _, bad := range []string{"localhost:5432", "mysql://u:p@h/db", "postgres://"} {
		if _, err := (DatabaseConfig{URL: bad}).DSN(); err == nil {
			t.Errorf("DSN(%q) should fail", bad)
		}
	}
}
