# PromptTree

面向多轮 Agent 开发的 Windows 提示词工作台。一个研究方向可以作为专题，每个实验作为任务，后续验证拆成子任务。任务保留可编辑的草稿和独立的历史版本。

## 开始使用

解压 Windows x64 发布包，运行 `PromptTree.exe`。需要 Microsoft Edge WebView2 运行时。首次启动会看到演示内容，不会读取或迁移 Obsidian 笔记。

1. 在导航树新建专题，例如「量化研究」。专题可以嵌套，只有说明和任务列表，不参与提示词拼接。
2. 点击加号直接创建任务，再改标题、添加标签。用子任务区分同一思路下的不同实验。
3. 在中间直接编辑带格式的 Markdown，或切换到源码模式。按需勾选和排列约束模板。通过文件选择或拖放插入路径。**只复制路径，不会上传文件或附带文件内容**；接收提示词的 Agent 需能访问该路径。
4. 预览拼接结果，确认后复制。草稿自动保存；要保留一个可比较的节点，请复制或手动存版本。历史保留当时的拼接结果，之后修改模板不会改变旧版本。
5. 在历史中对比迭代，按需纳入子任务。通过导航搜索和标签筛选回到任务。

## 排序和编辑

- 拖动左侧任务或专题到另一行的上沿或下沿可以排序，拖到行中央可以移入。移回顶层时拖到根目录落点。子树随父项移动，专题不能放入任务中。
- 可视编辑适合标题、列表、粗体和代码。切换视图不会主动改写原稿。富文本编辑可能规范化 Markdown 语法；需要逐字符保留的提示词或特殊语法建议使用源码模式。
- 复制时按勾选顺序先放模板，再放正文。非空模板之间留一个空行。预览显示实际发送的纯文本，而不是渲染后的 HTML。

## 数据和 Agent

工作区默认位于 `%APPDATA%\PromptTree\workspace.json`，也可在启动前设置 `PROMPTTREE_HOME` 指向独立目录。桌面和 CLI 应使用同一目录。数据以明文保存在本机，包括历史内容和文件路径，请勿写入密钥。备份时关闭应用并复制整个数据目录。不要把工作目录放入源码仓库。

发布包中的 `skills/prompttree/SKILL.md` 描述了 Agent 可以调用的操作。可让 Agent 直接读取它，并使用同包的 `prompttree-cli.exe`。源码中的对应位置为 `.agents/skills/prompttree/SKILL.md`。无需常驻 HTTP 服务。

在解压目录运行 PowerShell：

```powershell
'{"op":"list"}' | .\prompttree-cli.exe
```

返回完整工作区，包括历史和提示词。向外部 Agent 分享前请检查内容。写入时建议携带读取到的 `revision`，遇到冲突先重新读取并核对改动。

## 从源码构建

Windows x64，安装 Go、Node.js、npm、Wails CLI v2.16.0 及 WebView2 后，在仓库根目录运行：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\package.ps1
```

产物位于 `build/bin`。发布包只包含桌面程序、CLI、使用说明和 Skill，不包含用户数据。开发时可用 `wails dev`，接口与分工见 `docs/implementation.md`。
