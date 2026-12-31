package config

type Config struct {
	DaysAhead int
}

func GetDefaultConfig() Config {
	return Config{
		DaysAhead: 7,
	}
}
