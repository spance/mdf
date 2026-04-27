# mdf — Markdown to PDF/HTML/SVG

`mdf` 是一个以 Go 编写的跨平台命令行工具，将 Markdown 文件高保真地编译为 PDF、HTML 或 SVG。
其核心渲染引擎基于 [Typst](https://typst.app)，通过 cmarker 包在 Typst 编译时直接解析 Markdown，无需 pandoc 等额外依赖。

---

## 架构概览

```mermaid
flowchart TD
    IN([input .md]) --> PRE

    subgraph PRE["预处理管道 (preprocess)"]
        direction TB
        P1["扫描 Mermaid 代码块\n``` ```mermaid ... ``` ```"]
        P2["zlib deflate level=9\n+ base64 URL-safe encode"]
        P3["GET kroki.io/mermaid/svg/&lt;encoded&gt;"]
        P4["SVG 写入临时目录\n代码块替换为本地图片引用"]

        P5["扫描远程图片\n![alt](https://...)"]
        P6["HTTP GET 下载\n按 URL 后缀推断扩展名"]
        P7["写入临时目录\nURL 替换为相对路径"]

        P1 --> P2 --> P3 --> P4
        P5 --> P6 --> P7
    end

    subgraph TRANS["转换 (transform)"]
        direction TB
        T1["cmarker + mitex\n在 Typst 内编译时解析 Markdown"]
        T2["动态生成 .mdf_wrap.typ"]
        T1 --> T2
    end

    subgraph RENDER["渲染 (render)"]
        direction TB
        R1["PDF/SVG\n拼接 GitHub Typst 样式\ntypst compile"]
        R2["HTML\n跳过 Typst 样式（保留语义 HTML）\n注入 GitHub CSS"]
        T2 --> R1
        T2 --> R2
    end

    PRE --> TRANS --> RENDER
    R1 --> OUT_PDF([.pdf / .svg])
    R2 --> OUT_HTML([.html])
```

整体流程遵循 **预处理 → 转换 → 渲染** 的线性管道模型：

1. **预处理**：将 Markdown 中所有外部依赖（远程图片、Mermaid 图表）本地化，消除后续编译器的网络访问需求
2. **转换**：通过 `@preview/cmarker` 在 Typst 编译时直接解析 Markdown，配合 `@preview/mitex` 渲染 LaTeX 数学公式
3. **渲染**：根据输出格式选择不同的渲染策略

---

## 预处理管道

### 远程图片本地化

通过正则表达式匹配 `![alt](https?://...)` 模式，对每张远程图片：
1. 按原始 URL 后缀推断 MIME 类型，回退至 `.png`
2. HTTP GET 下载至临时目录
3. 将 Markdown 原文中的 URL 替换为相对路径

### Mermaid 图表渲染

mermaid 代码块经由 [kroki.io](https://kroki.io) 公共渲染服务转换为 SVG。
编码协议遵循 kroki 规范：

```
diagram source
  ──[zlib deflate, level=9]──[base64 URL-safe encode]──→ GET /mermaid/svg/<encoded>
```

Go 实现直接使用标准库 `compress/zlib` + `encoding/base64`，无第三方依赖。

---

## 渲染策略

### PDF / SVG

在 Typst 源码前拼接 GitHub 风格样式模板（`simpleGithubStyle`），通过 Typst 的 `#set`/`#show` 规则实现：
- 六级标题尺寸与间距，H1/H2 底部分隔线
- 链接着色（`#0969da`）
- 行内代码与代码块圆角背景
- 引用块左侧边框
- 表格边框与内边距

### HTML

跳过 Typst 样式（避免 `#show` 规则破坏语义 HTML 标签），直接编译裸 cmarker 输出，然后在 HTML 中注入 `<style>` 块。
这样 Typst 会生成正确的 `<h1>`~`<h6>`、`<blockquote>`、`<table>` 等语义标签，CSS 提供完整的 GitHub 视觉风格。

---

## 字体系统

根据操作系统自动选择最佳字体栈，最大化渲染质量并消除无关字体警告：

| 平台 | 正文字体 | 等宽字体 |
|------|---------|---------|
| **macOS** | Helvetica Neue → Tahoma → PingFang SC | Menlo → PingFang SC |
| **Windows** | Segoe UI → Tahoma → Microsoft YaHei | Consolas → Microsoft YaHei |
| **Linux** | Noto Sans → DejaVu Sans → 文泉驿微米黑 | DejaVu Sans Mono → 文泉驿等宽微米黑 |

字体在 PDF 中以子集形式嵌入，跨平台查看无需安装对应字体。

---

## 使用方法

```bash
# 编译
go build -o mdf .

# 转换为 PDF（默认）
./mdf README.md

# 指定输出路径
./mdf -o output.pdf README.md

# 转换为 HTML
./mdf -o output.html README.md
# 或
./mdf -f html README.md

# 转换为 SVG
./mdf -o output.svg README.md

# 查看版本
./mdf -version
```

**命令行参数**：

| 参数 | 说明 |
|------|------|
| `-o <path>` | 输出文件路径（根据扩展名自动推断格式） |
| `-f`, `-format <fmt>` | 输出格式：`pdf`、`html`、`svg` |
| `-version` | 显示版本信息 |

**运行时依赖**：
- `typst` — 唯一必需的外部工具（首次编译时自动下载 `@preview/cmarker:0.1.7` 和 `@preview/mitex:0.2.6`）

---

## 已知限制

以下限制来自 Typst 引擎或其上游包，无法在 mdf 中修复：

| 限制 | 来源 | 说明 |
|------|------|------|
| HTML 导出仍为实验性功能 | Typst | Typst 的 HTML 导出尚未正式发布，部分特性不可用 |
| 数学公式在 HTML 输出中被忽略 | Typst | Typst HTML 导出尚不支持 `math.equation()` |
| 分隔线（`---`）在 HTML 输出中被忽略 | cmarker | cmarker 使用 `#line()` 渲染分隔线，Typst HTML 导出忽略 `#line()` |
| Mermaid SVG 可能渲染异常 | Typst | SVG 中的 HTML foreign objects 不被 Typst 完全支持 |
| 任务列表（`- [x]`）会导致崩溃 | cmarker | cmarker 源码中任务列表标记为 `unreachable` |
| 可变字体（Variable Font）字重错误 | Typst | Typst 不支持可变字体，会错误使用最细字重（Thin），需安装静态 OTF 版本 |

---

## 项目信息

- **模块名**：`github.com/spance/mdf`
- **语言**：Go 1.21+
- **零运行时第三方 Go 依赖**（仅使用标准库）
- **外部工具**：[Typst](https://typst.app)
- **外部服务**：[kroki.io](https://kroki.io)（Mermaid → SVG，仅预处理阶段按需调用）
