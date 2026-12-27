# PromptTree 实施方案

Windows 离线桌面应用，Go + Wails v2 + Vue 3 JS + lucide-vue-next。独立数据目录，不扫描或修改 Obsidian。桌面与独立命令行共享 Go 数据模块，Skill 调用命令行。单用户本地 JSON，跨进程锁、原子替换、版本冲突保护。源码不含真实提示词。

## 接口约定

- Go module `prompttree`，`internal/store` 提供 `func Run(request string) (string,error)`，输入输出为 JSON。Wails `window.go.main.App.Run(request)` 返回相同字符串，`PickFiles()` 返回路径数组，启用原生文件拖放。CLI `prompttree-cli.exe` 从 stdin 读一条请求，stdout 输出响应。
- 所有响应 `{state:{revision,nodes,templates,history},id?,text?}`，数组非 null，revision 从 0 或 1 开始。写请求可携带 revision 做乐观锁。ID 均为字符串，时间 RFC3339。
- Node `{id,kind:'task'|'topic',parentId,title,body,tags:string[],templateIds:string[],updatedAt}` 根 parentId 为空字符串。专题 body 是说明，专题仅可在根或专题下。Template `{id,title,body}`。History `{id,nodeId,title,body,text,createdAt}` 保存原文和拼接快照。首次提供少量中文量化研究示例和常用约束。
- 请求 `{op:'list'}`；`{op:'create',kind,parentId,title?}` 默认命名，返回 id；`{op:'update',id,title?,body?,tags?,templateIds?,parentId?}`；`{op:'delete',id}` 仅叶节点；`{op:'template',id?,title,body}` 新建或修改；`{op:'deleteTemplate',id}` 同步移除引用；`{op:'preview',id}` 返回 text；`{op:'snapshot',id}` 返回 text 并记录历史。模板按选择顺序与正文用两个换行连接，跳过空白段。编辑自动存草稿，复制或手动存版本时记录历史。

## 界面分工

- `frontend/src/App.vue` 负责状态、串行请求、选中节点、提示反馈，提供 `provide('workspace', {state, selected, select, run, patch, flush, notify})`。state 是 ref 完整数据，selected 是 computed 当前节点或 null。select(id) 异步切换；run(request) 自动先 flush、附加 revision、更新 state、返回响应，报错提示并抛出；patch(fields) 同步乐观更新当前节点并防抖；flush() 等待保存；notify(message)。
- `Sidebar.vue` 左栏（含品牌、搜索筛选、树、快速创建）emit `templates`；`Topic.vue` 专题说明、列表及空态。`Editor.vue` 任务标题标签、正文、拖放附件、历史对比、预览复制，包含右侧 `TemplatePanel.vue`。`TemplatePanel.vue` 选择排序模板，emit `manage`；Editor 转发 `templates` 到 App。`TemplateManager.vue` 弹层 emit `close`。均使用 inject，无 props。App 控制挂载，Editor/Topic 按节点 id 设 key。
- 视觉：浅灰绿侧栏、白色工作区、墨绿强调、纤细分割线，中文紧凑专业工具。全局变量 `--ink --muted --line --accent --soft --panel`。App 水平 flex 高 100vh；Sidebar 宽 268px；Editor/Topic flex:1; min-width:0，内部滚动。子模块样式 scoped。

## 交付

构建桌面 exe 和 CLI，连同 Skill、使用说明打包 Windows x64 zip；独立检查构建和临时数据操作，不编写测试代码。提交后确认远程目标及发布权限。

## v0.1.0 实施记录

- 已按上述分工实现。`workspace.js` 串行执行请求，草稿编辑后 450ms 防抖写入，切换和关闭前刷新；空闲时每 3 秒读取外部修订。并发修改同一字段时由用户选择版本。
- `internal/store` 在 `%APPDATA%\PromptTree` 或 `PROMPTTREE_HOME` 下用 `workspace.lock` 串行保护 `workspace.json`。专题不允许拼接、留版本或关联模板。删除叶任务同时清除其历史；删除模板不影响已有快照。
- `HistoryDialog.vue` 按时间展示原稿和拼接快照，支持将历史版本与其所属任务的当前拼接结果逐行比较。子任务范围递归包含全部后代。拖放目标为正文输入区，附件只保留路径。
- `package.ps1` 已生成 Windows amd64 桌面程序、CLI 和 `build/bin/PromptTree-v0.1.0-windows-amd64.zip`。发布包包含使用说明和 `skills/prompttree/SKILL.md`，开发版 Skill 位于 `.agents/skills/prompttree`。
- 隔离目录 CLI 冒烟检查已验证专题嵌套、模板顺序、快照独立性、过期修订及非法父子关系拒绝。未自动导入原有笔记，未引入测试工程。当前全量读取单个 JSON，适合本机原型，不提供多机同步。
