package config

/**
* 配置文件
 */
type Config struct {
	difficulty          int
	maxTransactionCount int
	accountCount        int
	initAccountAmount   int64
}

func (c *Config) GetDifficulty() int {
	return c.difficulty
}

func (c *Config) GetMaxTransactionCount() int {
	return c.maxTransactionCount
}

// 账户相关配置的Getter
func (c *Config) GetAccountCount() int {
	return c.accountCount
}

func (c *Config) GetInitAccountAmount() int64 {
	return c.initAccountAmount
}

var MiniChainConfig = Config{
	difficulty:          4,
	maxTransactionCount: 2,
	accountCount:        100,
	initAccountAmount:   10000,
}
