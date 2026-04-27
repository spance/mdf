[English](./README.md) | [中文](./README_CN.md)

# mdf

一个 Go 编写的命令行工具，将 Markdown 转换为 **PDF / HTML / SVG**，渲染风格对齐 GitHub，基于 [Typst](https://typst.app) 引擎。

**零 Go 依赖，唯一外部工具：`typst`。**

```bash
./mdf README.md              # → README.pdf
./mdf -f html README.md      # → README.html
./mdf -o out.svg README.md   # → out.svg
```

## 特性

- **GitHub 风格渲染** — 标题、代码块、表格、引用、链接样式对齐 GitHub 视觉规范
- **LaTeX 数学公式** — 通过 mitex 支持行内与块级公式（`$E=mc^2$`、`$$...$$`）
- **Mermaid 图表** — 通过 kroki.io 自动转为 SVG
- **远程图片** — 自动下载并本地化
- **中日韩排版** — 按操作系统自动选择最佳字体栈
- **跨平台** — macOS / Windows / Linux 字体自动适配，PDF 内嵌字体子集，跨平台查看无需安装

## 安装

```bash
go build -o mdf .
```

需要 [typst](https://github.com/typst/typst#installation) 在 `$PATH` 中。
Typst 包（`cmarker`、`mitex`）首次编译时自动下载。

## 用法

```
mdf [flags] <input.md>

  -o <path>      输出文件路径（格式根据扩展名自动推断）
  -f, -format    输出格式：pdf（默认）、html、svg
  -version       显示版本信息
```

## 支持的 Markdown 语法

标题、段落、**粗体**、*斜体*、~~删除线~~、`行内代码`、带语法高亮的围栏代码块、链接、图片、引用、有序/无序列表、管道表格、脚注、数学公式、分隔线、Emoji。

## 已知限制

以下为上游问题，无法在 mdf 中修复：

| 问题 | 来源 |
|------|------|
| HTML 导出仍为实验性功能 | [typst/typst#5512](https://github.com/typst/typst/issues/5512) |
| 数学公式在 HTML 输出中被忽略 | Typst HTML 导出路线图 |
| 分隔线（`---`）在 HTML 输出中被忽略 | cmarker 的 `#line()` 不被支持 |
| Mermaid SVG 可能渲染异常 | [typst/typst#1421](https://github.com/typst/typst/issues/1421) |
| 任务列表（`- [x]`）会导致崩溃 | cmarker 源码标记为 `unreachable` |
| 可变字体字重渲染错误 | Typst 不支持可变字体，请安装静态 OTF 版本 |

## 许可证

MIT
