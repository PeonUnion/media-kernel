package plugin

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/peon-union/media-kernel/internal/log"
	"github.com/peon-union/media-kernel/internal/media"
	"github.com/peon-union/media-kernel/internal/model"
	"github.com/peon-union/media-kernel/internal/repository"
)

// Manager 插件管理器。
type Manager struct {
	mu         sync.RWMutex
	plugins    map[string]Plugin
	registry   *repository.PluginRegistryRepository
	dispatcher *media.Dispatcher
	logger     log.Logger
}

// NewManager 创建插件管理器。
func NewManager(
	registry *repository.PluginRegistryRepository,
	dispatcher *media.Dispatcher,
	logger log.Logger,
) *Manager {
	return &Manager{
		plugins:    make(map[string]Plugin),
		registry:   registry,
		dispatcher: dispatcher,
		logger:     logger,
	}
}

func (m *Manager) Register(p Plugin) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	name := p.Manifest().Name
	if _, exists := m.plugins[name]; exists {
		return fmt.Errorf("插件 %q 已存在", name)
	}
	m.plugins[name] = p
	m.logger.Info("插件已注册", log.String("plugin", name))
	return nil
}

func (m *Manager) InitializePlugins(pluginConfigs map[string]map[string]interface{}) error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for name, p := range m.plugins {
		cfg := pluginConfigs[name]
		if cfg == nil {
			cfg = make(map[string]interface{})
		}
		pl := m.logger.With(log.String("plugin", name))
		if err := p.Init(cfg, pl); err != nil {
			return fmt.Errorf("初始化插件 %q 失败: %w", name, err)
		}
		manifest := p.Manifest()
		now := time.Now().UTC()
		m.registry.Upsert(&model.PluginRegistry{
			Name: name, Enabled: true, ManifestVersion: manifest.Version, LoadedAt: now,
		})
		m.logger.Info("插件已初始化",
			log.String("plugin", name), log.String("version", manifest.Version),
			log.String("channel", manifest.Channel))
	}
	return nil
}

func (m *Manager) Execute(channel string, req *ActionRequest) (*ActionResult, error) {
	p, err := m.getPlugin(channel)
	if err != nil {
		return nil, err
	}
	manifest := p.Manifest()
	ctx := &ActionContext{
		Context:    context.Background(),
		Logger:     m.logger.With(log.String("plugin", channel), log.String("action", req.Action)),
		Dispatcher: m.dispatcher,
		Channel:    manifest.Channel,
	}
	return p.Execute(ctx, req)
}

func (m *Manager) getPlugin(name string) (Plugin, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, exists := m.plugins[name]
	if !exists {
		return nil, fmt.Errorf("插件 %q 未注册", name)
	}
	return p, nil
}

func (m *Manager) ListPlugins() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	names := make([]string, 0, len(m.plugins))
	for name := range m.plugins {
		names = append(names, name)
	}
	return names
}

// GetManifest 获取指定插件的 Manifest。
func (m *Manager) GetManifest(name string) *Manifest {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if p, ok := m.plugins[name]; ok {
		m := p.Manifest()
		return &m
	}
	return nil
}

func (m *Manager) ShutdownAll() {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for name, p := range m.plugins {
		if err := p.Shutdown(); err != nil {
			m.logger.Warn("插件关闭失败", log.String("plugin", name), log.ErrorField(err))
		}
	}
}
