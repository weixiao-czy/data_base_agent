package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/weixiao-czy/data_base_agent/internal/planning"
	"github.com/weixiao-czy/data_base_agent/internal/search"
)

type Settings struct {
	Key          string `json:"openai_api_key"`
	Base         string `json:"openai_base_url"`
	Model        string `json:"openai_model"`
	SciKey       string `json:"scimaster_api_key"`
	SciURL       string `json:"scimaster_base_url"`
	Rounds       int    `json:"max_rounds"`
	Limit        int    `json:"search_default_limit"`
	Timeout      int    `json:"search_timeout"`
	ModelTimeout int    `json:"model_timeout"`
	CLI          bool   `json:"enable_cli"`
	Prefetch     bool   `json:"prefetch"`
}
type Preferences struct {
	Version string   `json:"version"`
	Values  Settings `json:"values"`
	HasKey  bool     `json:"has_key"`
	HasSci  bool     `json:"has_sci"`
	MCP     string   `json:"mcp"`
}

func (a *App) LoadSettings() (Preferences, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	cfg := Settings{Base: "https://models.sjtu.edu.cn/api/v1", Model: "deepseek-reasoner", SciURL: "https://scimaster.bohrium.com/api/v1", Rounds: 10, Limit: 10, Timeout: 30, Prefetch: true}
	raw, err := os.ReadFile(filepath.Join(a.root, "config.json"))
	if err == nil {
		if err = json.Unmarshal(raw, &cfg); err != nil {
			return Preferences{}, errors.New("无法读取原配置，请检查 .databaseagent/config.json")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return Preferences{}, err
	}
	if cfg.ModelTimeout < 30 || cfg.ModelTimeout > 600 {
		cfg.ModelTimeout = 180
	}
	a.config = cfg
	return a.preferences(), nil
}

func (a *App) preferences() Preferences {
	cfg := a.config
	p := Preferences{Version: currentTag, HasKey: cfg.Key != "", HasSci: cfg.SciKey != "", MCP: a.executable}
	cfg.Key, cfg.SciKey = "", ""
	p.Values = cfg
	return p
}

func (a *App) SaveSettings(cfg Settings, clearKey, clearSci bool) (Preferences, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if cfg.ModelTimeout == 0 {
		cfg.ModelTimeout = 180
	}
	if cfg.ModelTimeout < 30 || cfg.ModelTimeout > 600 {
		return Preferences{}, errors.New("模型超时范围为 30–600 秒")
	}
	if cfg.Rounds < 1 || cfg.Rounds > 20 || cfg.Limit < 1 || cfg.Limit > 50 || cfg.Timeout < 5 || cfg.Timeout > 120 {
		return Preferences{}, errors.New("请检查轮次、结果数量和超时范围")
	}
	cfg.Key = strings.TrimSpace(cfg.Key)
	cfg.SciKey = strings.TrimSpace(cfg.SciKey)
	if clearKey {
		cfg.Key = ""
	} else if cfg.Key == "" && a.config.Key != "" {
		if a.config.Base != cfg.Base {
			return Preferences{}, errors.New("更换模型地址时需重新输入或清除密钥")
		}
		cfg.Key = a.config.Key
	}
	if clearSci {
		cfg.SciKey = ""
	} else if cfg.SciKey == "" && a.config.SciKey != "" {
		if a.config.SciURL != cfg.SciURL {
			return Preferences{}, errors.New("更换 SciMaster 地址时需重新输入或清除密钥")
		}
		cfg.SciKey = a.config.SciKey
	}
	if cfg.SciKey != "" && cfg.SciURL != "" && !strings.HasPrefix(search.SafeLink(cfg.SciURL), "https://") {
		return Preferences{}, errors.New("SciMaster 需要 HTTPS 地址")
	}
	if err := saveJSON(filepath.Join(a.root, "config.json"), cfg); err != nil {
		return Preferences{}, err
	}
	a.config = cfg
	return a.preferences(), nil
}

func (a *App) settings() Settings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.config
}

func (cfg Settings) modelClient() *planning.Client {
	return &planning.Client{
		APIKey: cfg.Key, BaseURL: cfg.Base, Model: cfg.Model,
		Timeout: time.Duration(cfg.ModelTimeout) * time.Second,
	}
}

func (cfg Settings) searchClient() *search.Client {
	return &search.Client{
		SciMasterKey: cfg.SciKey, SciMasterURL: cfg.SciURL,
		Timeout: time.Duration(cfg.Timeout) * time.Second, EnableCLI: cfg.CLI,
	}
}
