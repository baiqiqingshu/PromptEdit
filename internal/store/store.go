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
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

type History struct {
	ID        string `json:"id"`
	NodeID    string `json:"nodeId"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	Text      string `json:"text"`
	CreatedAt string `json:"createdAt"`
}

type State struct {
	Revision  uint64     `json:"revision"`
	Nodes     []Node     `json:"nodes"`
	Templates []Template `json:"templates"`
	History   []History  `json:"history"`
}

type request struct {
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

func (s *State) compose(n Node) (string, error) {
	parts := make([]string, 0, len(n.TemplateIDs)+1)
	for _, id := range n.TemplateIDs {
		i := s.templateIndex(id)
		if i < 0 {
			return "", fmt.Errorf("模板不存在：%s", id)
		}
		if body := s.Templates[i].Body; strings.TrimSpace(body) != "" {
			parts = append(parts, strings.Trim(body, "\r\n"))
		}
	}
	if strings.TrimSpace(n.Body) != "" {
		parts = append(parts, n.Body)
	}
	return strings.Join(parts, "\n\n"), nil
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
					if s.templateIndex(id) < 0 {
						return fmt.Errorf("模板不存在：%s", id)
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
				id, err := newID()
				if err != nil {
					return err
				}
				h := History{ID: id, NodeID: n.ID, Title: n.Title, Body: n.Body, Text: text, CreatedAt: now()}
				s.History = append([]History{h}, s.History...)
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
	if q.Title == nil || q.Body == nil {
		return errors.New("需要模板标题和正文")
	}
	t := Template{ID: q.ID, Title: *q.Title, Body: *q.Body}
	if i < 0 {
		id, err := newID()
		if err != nil {
			return err
		}
		t.ID = id
		s.Templates = append(s.Templates, t)
	} else {
		s.Templates[i] = t
	}
	out.ID = t.ID
	return nil
}

func example() State {
	at := now()
	source := Template{ID: "source", Title: "数据可追溯", Body: "注明数据来源、频率和可用日期。缺失数据请明确标注，不要编造数值。"}
	bias := Template{ID: "bias", Title: "回测约束", Body: "只使用决策时已公开的信息，计入手续费和滑点，并单独报告样本外表现。"}
	old := "设计一个按月调仓的动量策略，说明选股规则。"
	return State{
		Nodes: []Node{
			{ID: "research", Kind: "topic", Title: "量化研究示例", Body: "从因子假设到回测复核。可编辑任务正文，调整约束顺序，再预览完整提示词。", Tags: []string{}, TemplateIDs: []string{}, UpdatedAt: at},
			{ID: "momentum", ParentID: "research", Kind: "task", Title: "验证动量因子", Body: "按过去 12 个月剔除最近 1 个月的收益率排序，每月等权买入前 10%。请列出所需字段、调仓步骤和基准，并解释如何检验结果是否稳健。", Tags: []string{"因子", "动量"}, TemplateIDs: []string{"source", "bias"}, UpdatedAt: at},
			{ID: "cost", ParentID: "research", Kind: "task", Title: "交易成本敏感性", Body: "比较单边成本为 5、10、20 个基点时的年化收益和最大回撤。若没有成交明细，请给出计算步骤和空表。", Tags: []string{"回测"}, TemplateIDs: []string{"bias"}, UpdatedAt: at},
		},
		Templates: []Template{
			source, bias,
			{ID: "auto-release", Title: "自动发布", Body: "完成后自动提交代码、推送、并发布。"},
			{ID: "agent-limit", Title: "子代理限制", Body: "不要使用 Orca 创建子代理。"},
			{ID: "prototype", Title: "快速原型", Body: "尽可能快速开发出原型，不需要测试代码，后续迭代即可。"},
		},
		History: []History{
			{ID: "draft", NodeID: "momentum", Title: "动量策略初稿", Body: old, Text: source.Body + "\n\n" + old, CreatedAt: at},
		},
	}
}
