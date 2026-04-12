package bootstrap

type Config struct {
	SQLitePath string
	HTTPAddr   string
}

func (c Config) withDefaults() Config {
	if c.HTTPAddr == "" {
		c.HTTPAddr = ":8080"
	}

	return c
}
