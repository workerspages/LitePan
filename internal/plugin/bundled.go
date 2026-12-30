package plugin

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// InstallBundled 安装镜像内置的 .lpp 插件包（无持久卷部署重启后自动恢复）。
// 已安装的跳过；单个失败不影响其它插件和主程序启动，返回成功新装数量。
func (s *Service) InstallBundled(dir string) int {
	if strings.TrimSpace(dir) == "" {
		return 0
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	names := []string{}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".lpp") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	installed := map[string]bool{}
	for _, v := range s.List() {
		installed[v.ID] = true
	}
	count := 0
	for _, name := range names {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		staged, err := s.Stage(f)
		_ = f.Close()
		if err != nil {
			if s.log != nil {
				s.log.Warn("内置插件包校验失败", "file", name, "err", err)
			}
			continue
		}
		if installed[staged.Manifest.ID] {
			_ = os.Remove(filepath.Join(s.root, ".staging", staged.UploadID+".lpp"))
			continue
		}
		if _, err := s.InstallStaged(staged.UploadID); err != nil {
			if s.log != nil {
				s.log.Warn("内置插件安装失败", "file", name, "err", err)
			}
			continue
		}
		count++
	}
	return count
}
