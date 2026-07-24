package plugin

// mapConfig 是 Config 接口基于 map 的实现。
type mapConfig struct {
	data map[string]interface{}
}

// NewMapConfig 从 map 创建 Config 实例。
func NewMapConfig(data map[string]interface{}) Config {
	return &mapConfig{data: data}
}

func (c *mapConfig) GetString(key string) string {
	if v, ok := c.data[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func (c *mapConfig) GetInt(key string) int {
	if v, ok := c.data[key]; ok {
		switch val := v.(type) {
		case int:
			return val
		case float64:
			return int(val)
		}
	}
	return 0
}

func (c *mapConfig) GetBool(key string) bool {
	if v, ok := c.data[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}
