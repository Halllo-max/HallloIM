package util


import (
	"sync"
	"time"
)

// Snowflake ID 生成器
type Snowflake struct {
	mu        sync.Mutex
	timestamp int64
	workerID  int64
	sequence  int64
}

const (
	epoch          = 1609459200000 // 2021-01-01 00:00:00 UTC
	workerIDBits   = 5
	sequenceBits   = 12
	maxWorkerID    = -1 ^ (-1 << workerIDBits)
	maxSequence    = -1 ^ (-1 << sequenceBits)
	workerIDShift  = sequenceBits
	timestampShift = sequenceBits + workerIDBits
)

var (
	snowflake *Snowflake
	once      sync.Once
)

// GetSnowflake 获取单例雪花算法实例
func GetSnowflake() *Snowflake {
	once.Do(func() {
		snowflake = &Snowflake{
			workerID: 1, // 可以从配置中读取
		}
	})
	return snowflake
}

// GenerateID 生成唯一ID
func (s *Snowflake) GenerateID() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UnixMilli()
	if now == s.timestamp {
		s.sequence = (s.sequence + 1) & maxSequence
		if s.sequence == 0 {
			for now <= s.timestamp {
				now = time.Now().UnixMilli()
			}
		}
	} else {
		s.sequence = 0
	}
	s.timestamp = now

	return ((now - epoch) << timestampShift) | (s.workerID << workerIDShift) | s.sequence
}

// GenerateMessageId 生成消息ID的便捷函数
func GenerateMessageId() int64 {
	return GetSnowflake().GenerateID()
}