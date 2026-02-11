package config

import (
	"fmt"
	"os"
)

type Config struct {
	UseNATS    bool
	UseDB      bool
	DBURL      string
	NATSServer string
	JSONOutput bool
	LogFile    string
}

func Load(dbFlag, natsFlag, jsonFlag, logFileFlag string) (*Config, error) {
	envDB := os.Getenv("TALLYBIRD_DB")
	envNATS := os.Getenv("TALLYBIRD_NATS_SERVER")
	envLogFile := os.Getenv("TALLYBIRD_LOG_FILE")

	cfg := &Config{}

	if logFileFlag != "" {
		cfg.LogFile = logFileFlag
	} else if envLogFile != "" {
		cfg.LogFile = envLogFile
	}

	cfg.JSONOutput = jsonFlag == "true"

	if dbFlag != "" && natsFlag != "" {
		return nil, fmt.Errorf("cannot specify both --db and --nats flags - use only one")
	}

	if envDB != "" {
		cfg.UseDB = true
		cfg.DBURL = envDB
	} else if dbFlag != "" {
		cfg.UseDB = true
		cfg.DBURL = dbFlag
	} else if envNATS != "" {
		cfg.UseNATS = true
		cfg.NATSServer = envNATS
	} else if natsFlag != "" {
		cfg.UseNATS = true
		cfg.NATSServer = natsFlag
	} else {
		return nil, fmt.Errorf("no database or NATS server configured. Set TALLYBIRD_DB or TALLYBIRD_NATS_SERVER environment variable, or use --db or --nats flag")
	}

	return cfg, nil
}
