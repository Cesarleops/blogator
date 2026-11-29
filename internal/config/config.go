package config

import (
	"encoding/json"
	"fmt"
	"os"
	"os/user"
)

const CONFIG_FILE = ".config/blogator/blogator.json"

type Config struct {
	DbUrl    string `json:"db_url"`
	Username string `json:"username"`
}

func (cfg *Config) SetUser(username string) error {

	cfg.Username = username

	err := write(cfg)

	if err != nil {
		return err
	}

	return nil
}

func (cfg *Config) toJson() ([]byte, error) {
	json, err := json.MarshalIndent(cfg, "", " ")
	if err != nil {
		return nil, err
	}
	return json, nil
}

func Read() Config {

	path, err := getConfigFilePath()
	if err != nil {
		return Config{}
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return Config{}
	}

	config := Config{}

	err = json.Unmarshal(content, &config)

	if err != nil {
		return Config{}
	}

	return config
}

func Print() {
	path, err := getConfigFilePath()
	if err != nil {
		return
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return
	}

	fmt.Println(string(content))
}

func write(cfg *Config) error {
	path, err := getConfigFilePath()
	if err != nil {
		return err
	}
	json, err := cfg.toJson()
	if err != nil {
		return err
	}

	err = os.WriteFile(path, json, 0644)
	if err != nil {
		return err
	}
	return nil
}

func getConfigFilePath() (string, error) {

	u, err := user.Current()

	if err != nil {
		return "", err
	}

	configPath := u.HomeDir + "/" + CONFIG_FILE
	return configPath, nil
}
