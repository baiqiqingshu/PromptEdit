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

- 从左侧品牌栏收起导航，给长提示词腾出更多宽度。再次点击展开，或按 `Ctrl+\` 切换。复制成功后按钮显示对勾，随后恢复。
- 拖动左侧任务或专题到另一行的上沿或下沿可以排序，拖到行中央可以移入。移回顶层时拖到根目录落点。子树随父项移动，专题不能放入任务中。
- 可视编辑适合标题、列表、粗体和代码。切换视图不会主动改写原稿。富文本编辑可能规范化 Markdown 语法；需要逐字符保留的提示词或特殊语法建议使用源码模式。
- 从侧栏或任务右侧进入「模板管理」独立页面。左侧搜索、新建和选择模板，右侧切换可视或源码模式。模板需要点击保存或按 `Ctrl+S`，不同于任务的自动保存。修改会影响引用它的任务，不影响历史快照。
- 复制时按勾选顺序先放模板，再放正文。非空模板之间留一个空行。预览显示实际发送的纯文本，而不是渲染后的 HTML。

## 粘贴截图

在任务或模板正文中按 `Ctrl+V` 粘贴剪贴板图片。可视和源码模式都会将图片保存到当前工作区的 `images` 子目录，并在光标处插入本地绝对路径。单张图片上限为 32 MiB。普通文本照常粘贴，选取或拖入已有文件仍只引用原路径。

正文只显示路径，不显示图片或缩略图。可视模式点击独占一行的本地图片路径，源码模式点击编辑区下方的文件名，即可打开预览。按 `Esc` 关闭。仅支持本地磁盘上的 PNG、JPEG、GIF、BMP 和 WebP。

删除正文中的路径不会删除图片文件。**复制并切换工作区只复制 `workspace.json`**，不会搬移图片或重写路径。备份请一并保留 `images` 目录。移动便携目录或换电脑后，原来的绝对路径可能需要手动更新。

## 数据和 Agent

在侧栏的存储设置中查看、打开或更改数据目录。升级不会自动搬动工作区。

| 模式 | 工作区位置 |
| --- | --- |
| 默认 | `%APPDATA%\PromptTree\workspace.json` |
| 自定义 | 所选目录下的 `workspace.json`，目录偏好保存在 `%APPDATA%\PromptTree\storage.json` |
| 便携 | 程序同级的 `data\workspace.json`，由同级 `prompttree.portable` 标记启用 |

要带着现有任务和模板换目录，选择**复制当前工作区**，目标不能已有 `workspace.json`。要使用另一个工作区，直接切换，目标不存在数据时会初始化示例。原数据保留，两处不会同步或合并。切换前请先退出其他实例，切换完成后重新启动其他实例。

便携模式需程序所在目录可写。搬到另一台电脑时一并复制两个 exe、`prompttree.portable` 和 `data` 目录。不要将唯一副本留在可能被清理的 `build/bin` 中。自定义目录适合放在构建目录以外的独立数据盘。

`PROMPTTREE_HOME` 环境变量优先于便携标记和用户设置。若要通过界面切换，请先取消该变量再启动。桌面和 CLI 应放在同一目录并使用相同环境。数据以明文保存在本机，包括历史内容和文件路径，请勿写入密钥。备份时关闭应用并复制数据目录，不要提交个人数据。

### 安装与同步用户级 Skill

在已解压的发布包根目录，或已构建的项目根目录运行：

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\Install-Skill.ps1
```

这会把 `SKILL.md` 安装到 `%USERPROFILE%\.agents\skills\prompttree`，供扫描该目录的 Agent 跨项目使用。已打开的 Agent 可能需要重启或刷新技能。安装记录 `prompttree-install.json` 指向原目录下的 CLI，避免复制程序导致便携模式选错工作区。请保留该目录。

项目源文件为 `.agents/skills/prompttree/SKILL.md`。运行 `package.ps1` 会同步从本项目安装的用户副本，不会自动接管其他来源。手动同步可重新执行安装命令；若解压到新路径，请在新目录运行该命令来更新 CLI 路径。加 `-SyncOnly` 只更新同来源的已有安装。遇到未托管目录或手改过的副本，安装器会拒绝覆盖，请先备份并移走冲突目录。

无需安装也能让 Agent 直接读取发布包的 `skills/prompttree/SKILL.md` 并使用同包 CLI，无需常驻 HTTP 服务。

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

产物位于 `build/bin`。发布包包含桌面程序、CLI、使用说明、Skill 及其安装脚本和 DawnUI 许可，不包含用户数据。开发时可用 `wails dev`。

## 设计授权

侧栏收起与复制完成交互改编自 DawnUI 的 `sidebar-toggle`、`copy-done`。其许可为 PolyForm Noncommercial 1.0.0，商业使用须先取得作者授权，详见 `DAWNUI-LICENSE.md`。

Required Notice: Copyright 2026 清晨方白晓 (Fang Baixiao in the morning)
