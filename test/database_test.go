// test/database_test.go
package test

import (
    "context"
    "testing"
    "time"
    
    "HallloIM/pkg/config"
    "HallloIM/pkg/database"
    
    "github.com/stretchr/testify/assert"
    "gopkg.in/yaml.v2"
    "os"
)

func loadTestConfig() (*config.Config, error) {
    data, err := os.ReadFile("config/database_test.yaml")
    if err != nil {
        return nil, err
    }
    
    var cfg config.Config
    err = yaml.Unmarshal(data, &cfg)
    return &cfg, err
}

func TestMySQLConnection(t *testing.T) {
    // 加载测试配置
    cfg, err := loadTestConfig()
    assert.NoError(t, err)
    
    // 测试 MySQL 连接
    db, err := database.NewMySQL(cfg.MySQL)
    assert.NoError(t, err, "MySQL连接失败")
    assert.NotNil(t, db, "MySQL数据库对象为空")
    
    // 获取底层 sql.DB 对象
    sqlDB, err := db.DB()
    assert.NoError(t, err)
    
    // 测试 Ping
    err = sqlDB.Ping()
    assert.NoError(t, err, "MySQL Ping 失败")
    
    // 测试查询
    var version string
    err = db.Raw("SELECT VERSION()").Scan(&version).Error
    assert.NoError(t, err, "MySQL查询失败")
    assert.NotEmpty(t, version, "MySQL版本为空")
    
    t.Logf("MySQL连接成功，版本: %s", version)
    
    // 关闭连接
    sqlDB.Close()
}

func TestRedisConnection(t *testing.T) {
    // 加载测试配置
    cfg, err := loadTestConfig()
    assert.NoError(t, err)
    
    // 测试 Redis 连接
    rdb, err := database.NewRedis(cfg.Redis)
    assert.NoError(t, err, "Redis连接失败")
    assert.NotNil(t, rdb, "Redis客户端对象为空")
    
    ctx := context.Background()
    
    // 测试 Ping
    pong, err := rdb.Ping(ctx).Result()
    assert.NoError(t, err, "Redis Ping 失败")
    assert.Equal(t, "PONG", pong, "Redis Ping 响应不正确")
    
    // 测试设置和获取
    testKey := "test:connection"
    testValue := "hello redis"
    
    err = rdb.Set(ctx, testKey, testValue, time.Minute).Err()
    assert.NoError(t, err, "Redis SET 失败")
    
    result, err := rdb.Get(ctx, testKey).Result()
    assert.NoError(t, err, "Redis GET 失败")
    assert.Equal(t, testValue, result, "Redis值不匹配")
    
    // 清理测试数据
    rdb.Del(ctx, testKey)
    
    t.Logf("Redis连接成功，测试通过")
    
    // 关闭连接
    rdb.Close()
}

func TestBothConnections(t *testing.T) {
    // 加载测试配置
    cfg, err := loadTestConfig()
    assert.NoError(t, err)
    
    // 同时测试 MySQL 和 Redis
    db, err := database.NewMySQL(cfg.MySQL)
    assert.NoError(t, err)
    
    rdb, err := database.NewRedis(cfg.Redis)
    assert.NoError(t, err)
    
    ctx := context.Background()
    
    // 模拟真实场景：从数据库查询，缓存到Redis
    var count int64
    err = db.Raw("SELECT 1").Scan(&count).Error
    assert.NoError(t, err)
    assert.Equal(t, int64(1), count)
    
    // 缓存结果
    err = rdb.Set(ctx, "test:db_result", count, time.Minute).Err()
    assert.NoError(t, err)
    
    // 从缓存读取
    cachedResult, err := rdb.Get(ctx, "test:db_result").Int64()
    assert.NoError(t, err)
    assert.Equal(t, count, cachedResult)
    
    t.Log("MySQL和Redis联合测试通过")
    
    // 清理
    rdb.Del(ctx, "test:db_result")
    sqlDB, _ := db.DB()
    sqlDB.Close()
    rdb.Close()
}