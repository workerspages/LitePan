package app

import (
	"context"
	"encoding/json"
	"os"
	"strings"

	"litepan/internal/domain"
	"litepan/internal/store"
)

// seedSidecarOpenListAccount 在 litepan-openlist 组合镜像首次启动时，
// 自动把容器内 OpenList sidecar 作为账号加进 LitePan，免去手动添加。
// 仅当设置了 OPENLIST_ADMIN_PASSWORD 且未禁用 sidecar 时执行；
// 用 configs 标记保证只种一次，用户删掉账号后重启不会再加回来。
func seedSidecarOpenListAccount(ctx context.Context, st *store.Store) (bool, error) {
	password := os.Getenv("LP_BRIDGE_ADMIN_PASSWORD")
	if password == "" {
		password = os.Getenv("OPENLIST_ADMIN_PASSWORD")
	}
	if password == "" {
		return false, nil
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("OPENLIST_ENABLED")), "false") {
		return false, nil
	}
	if v, ok := os.LookupEnv("LITEPAN_OPENLIST_PROXY_TARGET"); ok && strings.TrimSpace(v) == "" {
		return false, nil
	}
	if _, seeded, err := st.Configs.Get(ctx, "openlist_sidecar_seeded"); err != nil {
		return false, err
	} else if seeded {
		return false, nil
	}
	accounts, err := st.Accounts.List(ctx)
	if err != nil {
		return false, err
	}
	for _, a := range accounts {
		if a.DriverType == "openlist" && strings.Contains(a.Config, "127.0.0.1:5244") {
			return false, st.Configs.Set(ctx, "openlist_sidecar_seeded", "1")
		}
	}
	cfg, err := json.Marshal(map[string]any{
		"address":       "127.0.0.1:5244",
		"username":      "admin",
		"password":      password,
		"root_path":     "/",
		"pass_ua":       true,
		"refresh_list":  false,
		"download_mode": "redirect",
	})
	if err != nil {
		return false, err
	}
	if _, err := st.Accounts.Create(ctx, &domain.Account{
		Name: "桥接服务", DriverType: "openlist", Config: string(cfg), IsActive: true,
	}); err != nil {
		return false, err
	}
	if err := st.Configs.Set(ctx, "openlist_sidecar_seeded", "1"); err != nil {
		return false, err
	}
	return true, nil
}
