package main

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

// env represents the environment configuration
type env struct {
	logLevel slog.Level
	port     int
}

// parseEnv reads the environment file and returns the environment configuration
func parseEnv(path string) (env, error) {
	// open the file
	file, err := os.Open(path)
	if err != nil {
		return env{}, err
	}
	defer file.Close()

	// create a map to hold the key-value pairs
	configMap := make(map[string]string)

	// create a new Scanner for the file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		// skip empty lines and comments
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, err := parseConfigLine(line)
		if err != nil {
			return env{}, err
		}

		// add the key-value pair to the map
		configMap[key] = value
	}

	if err := scanner.Err(); err != nil {
		return env{}, err
	}

	errs := []string{}

	// parse the log level
	logLevel := slog.LevelInfo
	if levelStr := configMap["LOG_LEVEL"]; levelStr != "" {
		if err := logLevel.UnmarshalText([]byte(levelStr)); err != nil {
			errs = append(errs, fmt.Sprintf("invalid LOG_LEVEL: %s", levelStr))
		}
	}

	// parse the port number
	portStr := configMap["PORT"]
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1024 || port > 65535 {
		errs = append(errs, fmt.Sprintf("invalid PORT: %s", portStr))
	}

	if len(errs) > 0 {
		return env{}, fmt.Errorf("errors in environment file: %s", strings.Join(errs, ", "))
	}

	return env{
		logLevel: logLevel,
		port:     port,
	}, nil
}

// parseConfigLine parses a single non-empty, non-comment config line of the form "KEY=VALUE"
func parseConfigLine(line string) (key, value string, err error) {
	parts := strings.SplitN(line, "#", 2)
	parts = strings.SplitN(parts[0], "=", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid line: %s", line)
	}

	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), nil
}
