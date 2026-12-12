package workspace

// 管理用户主动添加的远程 Git 仓库、用户偏好与恢复位置。
// 不通过 GitHub API 发现或关注所有者，不建设本地仓库接入。
// 用简单的本地持久状态记录必要信息，与可重新获取的仓库数据分离。
// 从 Reader 更名为 Arbor 时妥善处理原有用户配置、裸仓库和阅读现场，
// 不因应用名或标识变化丢失数据；已有目标数据时避免覆盖或重复迁移。
// 采用最小必要迁移方案，验证已有用户升级和首次安装。
// 不继承浏览器存储、URL 状态同步或跨端兼容层。
// 不因原生化而预建账户、同步或复杂工作区管理系统。
// 分支来自最近一次成功同步的远程状态，不持久维护独立的本地分支列表。
// 启动恢复上次阅读；添加仓库后进入远程默认分支；切换仓库恢复各自的阅读位置。
// 启动或切换仓库不隐式 Fetch。远程分支删除后不另建本地归档分支。
// 各分支独立记忆必要的阅读现场；不建立任务队列、已读基准或本地归档。
// 默认分支优先，其余分支顺序稳定；新增与删除随远程同步，不按更新时间重排。
import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Project struct {
	URL, Folder, Current string
	Scenes               map[string]*Scene
}

func (p *Project) Name() string { return strings.TrimSuffix(filepath.Base(p.URL), ".git") }

type State struct {
	Projects []*Project
	Selected string
	Root     string `json:"-"`
}

func Open() (*State, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	return openAt(dir)
}
func openAt(dir string) (*State, error) {
	root := filepath.Join(dir, "Arbor")
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	current, err := readState(root)
	if !os.IsNotExist(err) {
		return current, err
	}
	legacy, err := readState(filepath.Join(dir, "Reader"))
	if os.IsNotExist(err) {
		return &State{Root: root}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("读取 Reader 工作区失败：%w", err)
	}
	if err = legacy.migrate(root); err != nil {
		return nil, fmt.Errorf("迁移 Reader 工作区失败，旧数据已保留：%w", err)
	}
	return legacy, nil
}
func readState(root string) (*State, error) {
	s := &State{Root: root}
	b, err := os.ReadFile(filepath.Join(root, "workspace.json"))

	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(b, s); err != nil {
		return nil, err
	}
	for _, p := range s.Projects {
		if p == nil || !strings.HasPrefix(p.Folder, "repo-") || filepath.Base(p.Folder) != p.Folder {
			return nil, fmt.Errorf("无效仓库路径")
		}
	}
	return s, nil
}
func (s *State) Save() error {
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	p := filepath.Join(s.Root, "workspace.json")
	if e = os.WriteFile(p+".tmp", b, 0600); e != nil {
		return e
	}
	return os.Rename(p+".tmp", p)
}
