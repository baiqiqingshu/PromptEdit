package store

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

type Node struct {
	ID          string   `json:"id"`
	Kind        string   `json:"kind"`
	ParentID    string   `json:"parentId"`
	Title       string   `json:"title"`
	Body        string   `json:"body"`
	Tags        []string `json:"tags"`
	TemplateIDs []string `json:"templateIds"`
	UpdatedAt   string   `json:"updatedAt"`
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
	Clear       bool     `json:"clear"`
	Op          string   `json:"op"`
	Revision    *uint64  `json:"revision"`
	ID          string   `json:"id"`
	IDs         []string `json:"ids"`
	Kind        string   `json:"kind"`
	ParentID    *string  `json:"parentId"`
	BeforeID    string   `json:"beforeId"`
	Title       *string  `json:"title"`
	Body        *string  `json:"body"`
	Tags        []string `json:"tags"`
	TemplateIDs []string `json:"templateIds"`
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

func (s *State) compose(n Node) (string, error) {
	parts := make([]string, 0, len(n.TemplateIDs)+1)
	for _, id := range n.TemplateIDs {
		body, err := s.templateBody(id)
		if err != nil {
			return "", err
		}
		if body = cleanText(body); body != "" {
			parts = append(parts, body)
		}
	}
	if body := cleanText(n.Body); body != "" {
		parts = append(parts, body)
	}
	return strings.Join(parts, "\n\n"), nil
}

func (s *State) snapshot(n *Node, clear bool, out *response) error {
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
	if clear {
		n.Body, n.UpdatedAt = "", at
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
		if q.ParentID != nil {
			n.ParentID = *q.ParentID
		}
		if err := s.checkParent(n); err != nil {
			return err
		}
		s.Nodes = append(s.Nodes, n)
		out.ID = id
		return nil
	case "template", "deleteTemplate":
		return s.editTemplate(q, out)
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
		if n.Kind == "topic" {
			switch q.Op {
			case "preview", "snapshot":
				return errors.New("专题不能预览或保存版本")
			case "update":
				if len(q.TemplateIDs) > 0 {
					return errors.New("专题不能关联模板")
				}
			}
		}
		switch q.Op {
		case "move":
			return s.move(i, q)
		case "update":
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
			text, err := s.compose(*n)
			if err != nil {
				return err
			}
			out.Text = &text
			if q.Op == "snapshot" {
				return s.snapshot(n, q.Clear, out)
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
	if i < 0 {
		s.Templates = append(s.Templates, t)
	} else {
		s.Templates[i] = t
	}
	out.ID = t.ID
	return nil
}

func example() State {
	at := now()
	ui := Template{ID: "ui", ParentID: "frontend", Title: "响应式布局", Body: "使用语义化 HTML 和 CSS，确保手机和桌面浏览器都能正常显示。"}
	a11y := Template{ID: "a11y", ParentID: "frontend", Title: "无障碍交互", Body: "确保所有操作都能用键盘完成，焦点清晰可见，并为表单控件提供标签。"}
	old := "开发一个待办清单页面，支持添加任务和标记完成。"
	return State{
		Nodes: []Node{
			{ID: "web", Kind: "topic", Title: "Web 开发示例", Body: "开发一个待办清单应用。试着编辑任务正文，调整模板顺序，再预览完整提示词。", Tags: []string{}, TemplateIDs: []string{}, UpdatedAt: at},
			{ID: "todo", ParentID: "web", Kind: "task", Title: "搭建待办清单页面", Body: old + "用 localStorage 保存任务，刷新后恢复列表。没有任务时显示添加引导。", Tags: []string{"前端", "页面"}, TemplateIDs: []string{"ui", "a11y"}, UpdatedAt: at},
			{ID: "filter", ParentID: "web", Kind: "task", Title: "增加状态筛选", Body: "在列表顶部增加全部、待办、已完成三个筛选项，显示各自的任务数量。切换筛选时保留输入框中的草稿。", Tags: []string{"交互"}, TemplateIDs: []string{"a11y"}, UpdatedAt: at},
		},
		Templates: []Template{
			{ID: "frontend", Kind: "folder", Title: "前端开发"}, ui, a11y,
			{ID: "auto-release", Title: "自动发布", Body: "完成后自动提交代码、推送、并发布。"},
			{ID: "agent-limit", Title: "子代理限制", Body: "不要使用 Orca 创建子代理。"},
			{ID: "prototype", Title: "快速原型", Body: "尽可能快速开发出原型，不需要测试代码，后续迭代即可。"},
		},
		History: []History{
			{ID: "draft", NodeID: "todo", Title: "待办清单初稿", Body: old, Text: ui.Body + "\n\n" + old, CreatedAt: at, UpdatedAt: at, Tags: []string{"初稿"}},
		},
	}
}
