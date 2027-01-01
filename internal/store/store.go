package store

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

type Node struct {
	ID               string            `json:"id"`
	Kind             string            `json:"kind"`
	ParentID         string            `json:"parentId"`
	Title            string            `json:"title"`
	Body             string            `json:"body"`
	Tags             []string          `json:"tags"`
	TemplateIDs      []string          `json:"templateIds"`
	Params           map[string]string `json:"params"`
	TemplateOverride bool              `json:"templateOverride"`
	UpdatedAt        string            `json:"updatedAt"`
}

type Template struct {
	Kind     string `json:"kind"`
	ParentID string `json:"parentId"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	Body     string `json:"body"`
}

type History struct {
	ID        string   `json:"id"`
	NodeID    string   `json:"nodeId"`
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	Text      string   `json:"text"`
	CreatedAt string   `json:"createdAt"`
	UpdatedAt string   `json:"updatedAt"`
	Tags      []string `json:"tags"`
}

type State struct {
	Revision  uint64     `json:"revision"`
	Nodes     []Node     `json:"nodes"`
	Templates []Template `json:"templates"`
	History   []History  `json:"history"`
}

type request struct {
	Clear            bool              `json:"clear"`
	KeepLines        uint64            `json:"keepLines"`
	Op               string            `json:"op"`
	Revision         *uint64           `json:"revision"`
	ID               string            `json:"id"`
	IDs              []string          `json:"ids"`
	Kind             string            `json:"kind"`
	ParentID         *string           `json:"parentId"`
	BeforeID         string            `json:"beforeId"`
	AfterID          string            `json:"afterId"`
	Title            *string           `json:"title"`
	Body             *string           `json:"body"`
	Tags             []string          `json:"tags"`
	TemplateIDs      []string          `json:"templateIds"`
	Params           map[string]string `json:"params"`
	TemplateOverride *bool             `json:"templateOverride"`
}

type response struct {
	State *State  `json:"state"`
	ID    string  `json:"id,omitempty"`
	Text  *string `json:"text,omitempty"`
}

func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func (s *State) nodeIndex(id string) int {
	for i := range s.Nodes {
		if s.Nodes[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *State) templateIndex(id string) int {
	for i := range s.Templates {
		if s.Templates[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *State) checkParent(n Node) error {
	parent := n.ParentID
	for depth := 0; parent != ""; depth++ {
		if parent == n.ID || depth >= len(s.Nodes) {
			return errors.New("不能将节点移入自身或其子树")
		}
		i := s.nodeIndex(parent)
		if i < 0 {
			return errors.New("父节点不存在")
		}
		if depth == 0 && n.Kind == "topic" && s.Nodes[i].Kind != "topic" {
			return errors.New("专题只能放在根目录或其他专题下")
		}
		parent = s.Nodes[i].ParentID
	}
	return nil
}

func (s *State) move(from int, q request) error {
	if q.ParentID == nil {
		return errors.New("移动节点必须指定 parentId，根目录使用空字符串")
	}
	n := s.Nodes[from]
	n.ParentID = *q.ParentID
	if err := s.checkParent(n); err != nil {
		return err
	}

	before := len(s.Nodes)
	if q.BeforeID != "" {
		before = s.nodeIndex(q.BeforeID)
		if before < 0 || before == from || s.Nodes[before].ParentID != n.ParentID {
			return errors.New("beforeId 必须指向目标父级下的其他节点")
		}
	}

	// 子树通过 parentId 关联，只移动当前节点，保留其他节点的相对顺序。
	if from < before {
		copy(s.Nodes[from:before-1], s.Nodes[from+1:before])
		before--
	} else {
		copy(s.Nodes[before+1:from+1], s.Nodes[before:from])
	}
	n.UpdatedAt = now()
	s.Nodes[before] = n
	return nil
}

var textNormalizer = strings.NewReplacer(
	"\r\n", "\n", "\r", "\n",
	"\u00a0", " ", "&nbsp;", " ", "&NonBreakingSpace;", " ", "&#160;", " ",
	"&#xA0;", " ", "&#xa0;", " ", "&#XA0;", " ", "&#Xa0;", " ",
)

func cleanText(text string) string {
	return strings.TrimSpace(textNormalizer.Replace(text))
}

func (s *State) templateBody(id string) (string, error) {
	i := s.templateIndex(id)
	if i < 0 {
		return "", fmt.Errorf("模板不存在：%s", id)
	}
	if s.Templates[i].Kind == "folder" {
		return "", fmt.Errorf("不能引用模板目录：%s", id)
	}
	return s.Templates[i].Body, nil
}

func (n *Node) setParams(params map[string]string) error {
	for key := range params {
		if key == "" || strings.TrimSpace(key) != key || strings.ContainsAny(key, "{}\r\n") {
			return errors.New("参数名不能为空、含首尾空白、大括号或换行符")
		}
	}
	if params != nil {
		n.Params = params
	} else if n.Params == nil {
		n.Params = map[string]string{}
	}
	return nil
}

var (
	placeholder         = regexp.MustCompile(`\{\{[^{}\r\n]+\}\}`)
	paramLine           = regexp.MustCompile(`[^\r\n\x{2028}\x{2029}]+`)
	windowsDrivePath    = regexp.MustCompile(`^[A-Za-z]:\\[^<>:"|?*\p{Cc}]*$`)
	repeatedBackslashes = regexp.MustCompile(`\\{2,}`)
)

func normalizeParamPath(line string) string {
	path := strings.Trim(line, " \t")
	if len(path) >= 2 && path[0] == '"' && path[len(path)-1] == '"' {
		path = path[1 : len(path)-1]
	}
	if !windowsDrivePath.MatchString(path) {
		return line
	}
	return repeatedBackslashes.ReplaceAllLiteralString(line, `\`)
}

func render(text string, params map[string]string) string {
	return cleanText(placeholder.ReplaceAllStringFunc(text, func(match string) string {
		key := strings.TrimSpace(match[2 : len(match)-2])
		if value, ok := params[key]; key != "" && ok {
			if !strings.Contains(value, `\\`) {
				return value
			}
			return paramLine.ReplaceAllStringFunc(value, normalizeParamPath)
		}
		return match
	}))
}

func (s *State) compose(n Node) (string, error) {
	ids := n.TemplateIDs
	templatesResolved := n.TemplateOverride || len(ids) > 0
	params := map[string]string{}
	p := &n
	for depth := 0; ; depth++ {
		// 参数逐键取最近的定义，空值也会遮蔽上层。
		for key, value := range p.Params {
			if _, found := params[key]; !found {
				params[key] = value
			}
		}
		if p.ParentID == "" {
			break
		}
		i := s.nodeIndex(p.ParentID)
		if i < 0 || depth >= len(s.Nodes) {
			return "", errors.New("父节点不存在或层级循环")
		}
		p = &s.Nodes[i]
		// 模板取最近一组；父任务显式选空也停止继承，但参数继续向上查找。
		if !templatesResolved && (p.Kind == "task" || p.Kind == "topic") {
			ids = p.TemplateIDs
			templatesResolved = len(ids) > 0 || (p.Kind == "task" && p.TemplateOverride)
		}
	}
	if _, found := params["path"]; !found {
		params["path"] = ""
	}
	parts := make([]string, 0, len(ids)+1)
	for _, id := range ids {
		body, err := s.templateBody(id)
		if err != nil {
			return "", err
		}
		if body = render(body, params); body != "" {
			parts = append(parts, body)
		}
	}
	if body := render(n.Body, params); body != "" {
		parts = append(parts, body)
	}
	return strings.Join(parts, "\n\n"), nil
}

func firstLines(body string, count uint64) string {
	end := 0
	for ; count > 0; count-- {
		i := strings.IndexAny(body[end:], "\r\n")
		if i < 0 {
			return body
		}
		end += i + 1
		if body[end-1] == '\r' && end < len(body) && body[end] == '\n' {
			end++
		}
	}
	return body[:end]
}

func (s *State) snapshot(n *Node, q request, out *response) error {
	at := now()
	h := History{NodeID: n.ID, Title: n.Title, Body: cleanText(n.Body), Text: *out.Text, CreatedAt: at, UpdatedAt: at, Tags: []string{}}
	s.History = slices.DeleteFunc(s.History, func(old History) bool {
		if old.NodeID != n.ID || cleanText(old.Body) != h.Body {
			return false
		}
		// 旧工作区可能有多条相同原稿，沿用最新记录并合并标签。
		if h.ID == "" {
			h.ID, h.CreatedAt = old.ID, old.CreatedAt
		}
		for _, tag := range old.Tags {
			if !slices.Contains(h.Tags, tag) {
				h.Tags = append(h.Tags, tag)
			}
		}
		return true
	})
	if h.ID == "" {
		id, err := newID()
		if err != nil {
			return err
		}
		h.ID = id
	}
	s.History = slices.Insert(s.History, 0, h)
	out.ID = h.ID
	if q.Clear {
		n.Body, n.UpdatedAt = firstLines(n.Body, q.KeepLines), at
	}
	return nil
}

func (s *State) deleteNodes(q request) error {
	ids := q.IDs
	if q.Op == "delete" {
		ids = []string{q.ID}
	} else if q.Revision == nil {
		return errors.New("批量删除必须提供 revision")
	}
	if len(ids) == 0 {
		return errors.New("删除节点列表不能为空")
	}
	selected := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id == "" {
			return errors.New("节点不存在")
		}
		selected[id] = false
	}

	// 检查每条父子边即可确保所有层级的后代都已显式选中。
	clearHistory := q.Op == "deleteMany"
	for _, n := range s.Nodes {
		if _, ok := selected[n.ID]; ok {
			selected[n.ID] = true
			clearHistory = clearHistory || n.Kind == "task"
		} else if _, ok := selected[n.ParentID]; ok {
			if q.Op == "delete" {
				return errors.New("仅可删除没有子节点的节点")
			}
			return fmt.Errorf("删除列表缺少子节点：%s", n.ID)
		}
	}
	for _, found := range selected {
		if !found {
			return errors.New("节点不存在")
		}
	}

	s.Nodes = slices.DeleteFunc(s.Nodes, func(n Node) bool { return selected[n.ID] })
	if clearHistory {
		s.History = slices.DeleteFunc(s.History, func(h History) bool { return selected[h.NodeID] })
	}
	return nil
}

func (s *State) apply(q request, out *response) error {
	switch q.Op {
	case "list":
		return nil
	case "create":
		title := "新建任务"
		if q.Kind == "topic" {
			title = "新建专题"
		} else if q.Kind != "task" {
			return errors.New("节点类型必须为 task 或 topic")
		}
		if q.Title != nil && strings.TrimSpace(*q.Title) != "" {
			title = *q.Title
		}
		id, err := newID()
		if err != nil {
			return err
		}
		n := Node{ID: id, Kind: q.Kind, Title: title, Tags: []string{}, TemplateIDs: []string{}, UpdatedAt: now()}
		if err := n.setParams(q.Params); err != nil {
			return err
		}
		if n.Kind == "topic" {
			if q.TemplateIDs != nil {
				for _, templateID := range q.TemplateIDs {
					if _, err := s.templateBody(templateID); err != nil {
						return err
					}
				}
				n.TemplateIDs = q.TemplateIDs
			}
		}
		if q.ParentID != nil {
			n.ParentID = *q.ParentID
		}
		if err := s.checkParent(n); err != nil {
			return err
		}
		s.Nodes = append(s.Nodes, n)
		out.ID = id
		return nil
	case "moveTemplate":
		return s.moveTemplate(q, out)
	case "dissolveTemplateFolder":
		return s.dissolveTemplateFolder(q.ID)
	case "template", "deleteTemplate":
		return s.editTemplate(q, out)
	case "deleteHistory":
		if q.Revision == nil {
			return errors.New("删除历史记录必须提供 revision")
		}
		if strings.TrimSpace(q.ID) == "" {
			return errors.New("历史记录 id 不能为空")
		}
		for i := range s.History {
			if s.History[i].ID == q.ID {
				s.History = slices.Delete(s.History, i, i+1)
				return nil
			}
		}
		return errors.New("历史记录不存在")
	case "historyTags":
		if q.Tags == nil {
			return errors.New("需要 tags，清空标签请传空数组")
		}
		for i := range s.History {
			if s.History[i].ID == q.ID {
				s.History[i].Tags = q.Tags
				return nil
			}
		}
		return errors.New("历史记录不存在")
	case "delete", "deleteMany":
		return s.deleteNodes(q)
	case "update", "move", "preview", "snapshot":
		i := s.nodeIndex(q.ID)
		if i < 0 {
			return errors.New("节点不存在")
		}
		n := &s.Nodes[i]
		switch q.Op {
		case "move":
			return s.move(i, q)
		case "update":
			if err := n.setParams(q.Params); err != nil {
				return err
			}
			if q.TemplateOverride != nil {
				if n.Kind != "task" {
					return errors.New("仅任务可覆盖继承模板")
				}
				n.TemplateOverride = *q.TemplateOverride
			}
			if q.ParentID != nil {
				n.ParentID = *q.ParentID
				if err := s.checkParent(*n); err != nil {
					return err
				}
			}
			if q.Title != nil {
				n.Title = *q.Title
			}
			if q.Body != nil {
				n.Body = *q.Body
			}
			if q.Tags != nil {
				n.Tags = q.Tags
			}
			if q.TemplateIDs != nil {
				for _, id := range q.TemplateIDs {
					if _, err := s.templateBody(id); err != nil {
						return err
					}
				}
				n.TemplateIDs = q.TemplateIDs
			}
			n.UpdatedAt = now()
		default:
			if n.Kind == "topic" {
				return errors.New("专题不能预览或保存版本")
			}
			text, err := s.compose(*n)
			if err != nil {
				return err
			}
			out.Text = &text
			if q.Op == "snapshot" {
				return s.snapshot(n, q, out)
			}
		}
		return nil
	default:
		return fmt.Errorf("未知操作：%s", q.Op)
	}
}

func (s *State) editTemplate(q request, out *response) error {
	i := s.templateIndex(q.ID)
	if i < 0 && (q.ID != "" || q.Op == "deleteTemplate") {
		return errors.New("模板不存在")
	}
	if q.Op == "deleteTemplate" {
		for _, t := range s.Templates {
			if t.ParentID == q.ID {
				return errors.New("不能删除非空模板目录")
			}
		}
		s.Templates = append(s.Templates[:i], s.Templates[i+1:]...)
		for j := range s.Nodes {
			n := &s.Nodes[j]
			kept := n.TemplateIDs[:0]
			for _, id := range n.TemplateIDs {
				if id != q.ID {
					kept = append(kept, id)
				}
			}
			if len(kept) != len(n.TemplateIDs) {
				n.TemplateIDs = kept
				n.UpdatedAt = now()
			}
		}
		return nil
	}
	if q.Kind != "" && q.Kind != "folder" && q.Kind != "template" {
		return errors.New("模板类型必须为 folder 或 template")
	}
	var t Template
	if i < 0 {
		if q.Title == nil || (q.Kind != "folder" && q.Body == nil) {
			return errors.New("需要标题，普通模板还需正文")
		}
		id, err := newID()
		if err != nil {
			return err
		}
		t.ID = id
		if q.Kind == "folder" {
			t.Kind = "folder"
		}
	} else {
		t = s.Templates[i]
		if q.Kind != "" && (q.Kind == "folder") != (t.Kind == "folder") {
			return errors.New("不能更改模板类型")
		}
	}
	if q.Title != nil {
		t.Title = *q.Title
	}
	if q.Body != nil && t.Kind != "folder" {
		t.Body = *q.Body
	}
	if q.ParentID != nil {
		t.ParentID = *q.ParentID
	}
	if err := s.validateTemplateParent(t); err != nil {
		return err
	}
	if i < 0 {
		s.Templates = append(s.Templates, t)
	} else {
		s.Templates[i] = t
	}
	out.ID = t.ID
	return nil
}

func (s *State) dissolveTemplateFolder(id string) error {
	i := s.templateIndex(id)
	if id == "" || i < 0 {
		return errors.New("模板目录不存在")
	}
	folder := s.Templates[i]
	if folder.Kind != "folder" {
		return errors.New("只能解散模板目录")
	}

	// 直接子项可能散落在目录前后，按原序收集并记录移除它们后的目录位置。
	var children []Template
	kept := s.Templates[:0]
	pos := 0
	for j, t := range s.Templates {
		switch {
		case j == i:
			pos = len(kept)
		case t.ParentID == id:
			t.ParentID = folder.ParentID
			children = append(children, t)
		default:
			kept = append(kept, t)
		}
	}
	s.Templates = slices.Insert(kept, pos, children...)
	return nil
}

func (s *State) validateTemplateParent(t Template) error {
	parent := t.ParentID
	for depth := 0; parent != ""; depth++ {
		if parent == t.ID || depth >= len(s.Templates) {
			return errors.New("不能将模板目录移入自身或其子目录")
		}
		j := s.templateIndex(parent)
		if j < 0 || s.Templates[j].Kind != "folder" {
			return errors.New("父级必须是已存在的模板目录")
		}
		parent = s.Templates[j].ParentID
	}
	return nil
}

func (s *State) moveTemplate(q request, out *response) error {
	i := s.templateIndex(q.ID)
	if i < 0 {
		return errors.New("模板不存在")
	}
	if q.ParentID == nil || (q.BeforeID != "" && q.AfterID != "") {
		return errors.New("请指定目标目录和至多一个排序位置")
	}
	t := s.Templates[i]
	t.ParentID = *q.ParentID
	if err := s.validateTemplateParent(t); err != nil {
		return err
	}

	// 模板数组的相对顺序即各目录内的组内顺序，无锚点时追加到末尾。
	pos := len(s.Templates)
	anchor := q.BeforeID
	if q.AfterID != "" {
		anchor = q.AfterID
	}
	if anchor != "" {
		pos = s.templateIndex(anchor)
		if pos < 0 || pos == i || s.Templates[pos].ParentID != t.ParentID ||
			(s.Templates[pos].Kind == "folder") != (t.Kind == "folder") {
			return errors.New("排序目标必须是同一目录下的其他同类项")
		}
		if q.AfterID != "" {
			pos++
		}
	}
	if pos > i {
		pos--
		copy(s.Templates[i:pos], s.Templates[i+1:pos+1])
	} else {
		copy(s.Templates[pos+1:i+1], s.Templates[pos:i])
	}
	s.Templates[pos] = t
	out.ID = t.ID
	return nil
}

func example() State {
	at := now()
	params := map[string]string{"应用": "待办清单", "存储": "localStorage"}
	ui := Template{ID: "ui", ParentID: "frontend", Title: "响应式布局", Body: "使用语义化 HTML 和 CSS，确保{{ 应用 }}在手机和桌面浏览器上都能正常显示。"}
	a11y := Template{ID: "a11y", ParentID: "frontend", Title: "无障碍交互", Body: "确保所有操作都能用键盘完成，焦点清晰可见，并为表单控件提供标签。"}
	old := "开发一个待办清单页面，支持添加任务和标记完成。"
	return State{
		Nodes: []Node{
			{ID: "web", Kind: "topic", Title: "Web 开发示例", Body: "试着调整专题模板顺序，修改应用和存储参数，再预览「搭建待办清单页面」任务。", Tags: []string{}, TemplateIDs: []string{"ui", "a11y"}, Params: params, UpdatedAt: at},
			{ID: "todo", ParentID: "web", Kind: "task", Title: "搭建待办清单页面", Body: "开发一个{{ 应用 }}页面，支持添加任务和标记完成。用 {{ 存储 }} 保存任务，刷新后恢复列表。没有任务时显示添加引导。", Tags: []string{"前端", "页面"}, TemplateIDs: []string{}, Params: map[string]string{}, UpdatedAt: at},
			{ID: "filter", ParentID: "web", Kind: "task", Title: "增加状态筛选", Body: "在列表顶部增加全部、待办、已完成三个筛选项，显示各自的任务数量。切换筛选时保留输入框中的草稿。", Tags: []string{"交互"}, TemplateIDs: []string{"a11y"}, Params: map[string]string{}, UpdatedAt: at},
		},
		Templates: []Template{
			{ID: "frontend", Kind: "folder", Title: "前端开发"}, ui, a11y,
			{ID: "auto-release", Title: "自动发布", Body: "完成后自动提交代码、推送、并发布。"},
			{ID: "agent-limit", Title: "子代理限制", Body: "不要使用 Orca 创建子代理。"},
			{ID: "prototype", Title: "快速原型", Body: "尽可能快速开发出原型，不需要测试代码，后续迭代即可。"},
		},
		History: []History{
			{ID: "draft", NodeID: "todo", Title: "待办清单初稿", Body: old, Text: render(ui.Body, params) + "\n\n" + old, CreatedAt: at, UpdatedAt: at, Tags: []string{"初稿"}},
		},
	}
}
