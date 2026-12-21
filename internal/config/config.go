package config

type Config struct {
	Addr string
}

func LoadConfig(getenv func(string) string) (Config, error) {
	cfg := Config{
		Addr: getenv("ADDR"),
	}
	if cfg.Addr == "" {
		cfg.Addr = ":8080" // default address
	}

	return cfg, nil
}
