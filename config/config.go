package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	DaysAhead int
	TimeZone  string
}

func getDefaultConfig() Config {
	return Config{
		DaysAhead: 7,
		TimeZone:  getTimeZone(),
	}
}

func getTimeZone() string {
	timezone := "Local"
	if tz := os.Getenv("TZ"); tz != "" {
		timezone = strings.TrimPrefix(tz, ":")
		return timezone
	}

	tgt, err := os.Readlink("/etc/localtime")
	if err == nil {
		if idx := strings.Index(tgt, "zoneinfo/"); idx != -1 {
			timezone = tgt[idx+len("zoneinfo/"):]
		}
	}

	return timezone
}

func GetConfig(filepath string) (cfg Config, ok bool) {
	var _cfg Config
	var fileContents string
	if data, err := os.ReadFile(filepath); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return _cfg, false
		}
		_cfg = getDefaultConfig()
		writeConfig(filepath, _cfg)
	} else {
		// parse the existing config file
		fileContents = string(data)
		_cfg = parseConfig(fileContents)
	}

	return _cfg, true
}

func writeConfig(filepath string, cfg Config) {
	sb := strings.Builder{}
	fmt.Fprintf(&sb, "DaysAhead=%d\n", cfg.DaysAhead)
	fmt.Fprintf(&sb, "TimeZone=%s\n", cfg.TimeZone)

	os.WriteFile(filepath, []byte(sb.String()), 0644)
}

func parseConfig(fileContents string) Config {
	return getDefaultConfig()
}
