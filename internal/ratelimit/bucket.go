package ratelimit

import (
	"sync"
	"time"
)

// Bucket 令牌桶限流器，每个 channel 独立计数。
type Bucket struct {
	mu       sync.Mutex
	tokens   float64
	rate     float64   // 每秒补充的令牌数
	capacity float64   // 桶容量
	last     time.Time // 上次补充时间
}

// NewBucket 创建令牌桶。
// rate: 每秒允许的请求数（如 1.0 = 每秒1次，0.5 = 每2秒1次）
// burst: 突发容量（如 3 = 允许瞬时连续3次）
func NewBucket(rate, burst float64) *Bucket {
	return &Bucket{
		tokens:   burst,
		rate:     rate,
		capacity: burst,
		last:     time.Now(),
	}
}

// Allow 判断是否允许一次请求。消费一个令牌，返回 true 表示允许。
func (b *Bucket) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(b.last).Seconds()
	b.last = now

	// 补充令牌
	b.tokens += elapsed * b.rate
	if b.tokens > b.capacity {
		b.tokens = b.capacity
	}

	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

// Wait 阻塞直到获取到一个令牌。
func (b *Bucket) Wait() {
	for !b.Allow() {
		time.Sleep(time.Duration(1.0/b.rate*1000) * time.Millisecond)
	}
}

// ---------- 全局管理器 ----------

var (
	mu      sync.Mutex
	buckets = make(map[string]*Bucket)
)

// GetOrCreate 获取或创建指定 channel 的限流器。
func GetOrCreate(channel string, rate, burst float64) *Bucket {
	mu.Lock()
	defer mu.Unlock()
	if b, ok := buckets[channel]; ok {
		return b
	}
	b := NewBucket(rate, burst)
	buckets[channel] = b
	return b
}
