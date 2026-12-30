package app

import (
	"context"
	"os"
	"strings"

	"litepan/internal/config"
	"litepan/internal/store"
	"litepan/pkg/secretkey"
)

// loadSecret 解析应用密钥。优先级：环境变量 > 数据库 > 数据目录文件。
// 无持久卷的 PaaS（如 Northflank）重启会丢 secret.key 文件，导致两步验证
// 密钥无法解密、恢复码失效；把密钥同步存入数据库可避免重启后锁死。
// 更稳妥的做法仍是设置 LITEPAN_SECRET_KEY 环境变量。
func loadSecret(ctx context.Context, cfg config.Config, st *store.Store) ([]byte, error) {
	if v := strings.TrimSpace(os.Getenv("LITEPAN_SECRET_KEY")); v != "" {
		return []byte(v), nil
	}
	if v, ok, err := st.Configs.Get(ctx, "app_secret_key"); err != nil {
		return nil, err
	} else if ok && len(strings.TrimSpace(v)) >= 16 {
		return []byte(strings.TrimSpace(v)), nil
	}
	secret, err := secretkey.LoadOrCreate(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	if err := st.Configs.Set(ctx, "app_secret_key", string(secret)); err != nil {
		return nil, err
	}
	return secret, nil
}

// bundledPluginsDir 返回镜像内置插件包目录，可用环境变量覆盖或设为空禁用。
func bundledPluginsDir() string {
	if v, ok := os.LookupEnv("LITEPAN_BUNDLED_PLUGINS_DIR"); ok {
		return strings.TrimSpace(v)
	}
	return "/app/bundled-plugins"
}
