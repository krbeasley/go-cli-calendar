package main

import (
	"cal/calendar"
	"cal/config"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Program struct {
	ConfigPath string
}

func main() {
	program := parseArgs()

	var cfg config.Config
	if c, ok := config.GetConfig(program.ConfigPath); !ok {
		fmt.Fprintf(os.Stderr, "Error: Failed to load config file %s\n", program.ConfigPath)
		os.Exit(1)
	} else {
		cfg = c
	}

	fmt.Println(cfg)
	os.Exit(0)

	currentDate := calendar.GetCurrentDate(cfg)
	calendar.PrintCalendar(currentDate)
}

func parseArgs() Program {
	configDir := ""

	if len(os.Args) > 1 {
		for _, arg := range os.Args[1:] {
			if strings.HasPrefix(arg, "--config=") {
				configDir = strings.TrimPrefix(arg, "--config=")
				configDir = strings.TrimPrefix(configDir, `"`)
				configDir = strings.TrimSuffix(configDir, `"`)

				if !strings.HasPrefix(configDir, string(os.PathSeparator)) {
					configDir = fmt.Sprintf("%c%s", os.PathSeparator, configDir)
				}
			}
		}
	}

	if configDir == "" {
		if xdgConfig := os.Getenv("XDG_CONFIG_HOME"); xdgConfig != "" {
			configDir = xdgConfig
		} else {
			homeDir := os.Getenv("HOME")

			if homeDir == "" {
				fmt.Fprintln(os.Stderr, "Error: The $HOME and $XDG_CONFIG_HOME environment varibles could not be found.")
				os.Exit(1)
			}

			configDir = fmt.Sprintf("%s%c.config", homeDir, os.PathSeparator)
		}
	}

	if !strings.HasSuffix(configDir, "cal.config") {
		// signifies the provided config location is a directory / not the cal.config file
		info, err := os.Stat(configDir)
		if errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "Error: The directory %s does not exist.\n", configDir)
			os.Exit(1)
		}

		if info.IsDir() {
			configDir = fmt.Sprintf("%s%ccal.config", configDir, os.PathSeparator)
		}
	}

	_prog := Program{
		ConfigPath: configDir,
	}

	return _prog
}
