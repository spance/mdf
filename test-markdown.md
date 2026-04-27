# Markdown 渲染测试文档 🧪✨

本文件用于全面测试 Markdown 渲染器对各种语法的支持程度，包括**粗体**、*斜体*、~~删除线~~、`行内代码`等基本格式，以及复杂结构如表格、列表、代码块、数学公式和表情符号。

---

## 1. 标题（Headings）

# 一级标题
## 二级标题
### 三级标题
#### 四级标题
##### 五级标题
###### 六级标题

---

## 2. 强调与样式

- **加粗文本（Bold）**
- *斜体文本（Italic）*
- ***加粗且斜体***
- ~~删除线文本（Strikethrough）~~
- 使用下划线不是标准 Markdown，但有些解析器支持：_下划线_ ❌（应不渲染为下划线）

> 注：标准 Markdown 不支持下划线，需 HTML 或扩展支持。

---

## 3. 列表

### 无序列表（Unordered List）
- 苹果 🍎
- 香蕉 🍌
  - 香蕉片
  - 香蕉奶昔
- 橙子 🍊

### 有序列表（Ordered List）
1. 第一步 👣
2. 第二步 👟
   1. 子步骤 A
   2. 子步骤 B
3. 第三步 🏁

### 任务列表（Task List）
- [x] 完成写作 ✅
- [ ] 发布文档 📤
- [ ] 收集反馈 💬

---

## 4. 链接与图片

- [百度](https://www.baidu.com)
- [GitHub](https://github.com "访问 GitHub")

### 4.1 mermaid

```mermaid
flowchart TD
    A[Christmas] -->|Get money| B(Go shopping)
    B --> C{Let me think}
    C -->|One| D[Laptop]
    C -->|Two| E[iPhone]
    C -->|Three| F[fa:fa-car Car]
```

---

## 5. 引用（Blockquote）

> 这是一段引用文字。
> 
> —— 某位哲人 🧙‍♂️
>
> > 嵌套引用也很重要！

---

## 6. 分隔线（Horizontal Rule）

上面是一条分隔线  
---
下面也有一条  
***

---

## 7. 行内代码与代码块

这是 `printf("Hello World");` 一个行内代码示例。

### 多行代码块（带语言高亮）

```python
def hello(name: str) -> str:
    """返回问候语"""
    return f"你好, {name}! 🌍"
    
print(hello("Markdown"))
```

```js
// JavaScript 示例
const greet = (name) => {
  console.log(`Hello, ${name}! 🚀`);
};
greet("World");
```

```sql
-- SQL 查询
SELECT user_id, COUNT(*) 
FROM logs 
WHERE date > '2023-01-01'
GROUP BY user_id;
```

---

## 8. 表格（Table）

| 序号 | 名称     | 年龄 | 是否活跃 | 备注               |
|------|----------|------|----------|--------------------|
| 1    | 张三     | 28   | ✅        | 开发者 👨‍💻         |
| 2    | 李四     | 34   | ❌        | 已离职             |
| 3    | 王五     | 25   | ✅        | 实习生 🎓           |

> 表格支持对齐：
>
> | 左对齐 | 居中 | 右对齐 |
> |:-------|:----:|-------:|
> | A      | B    | C      |
> | `code` | 😊   | 100%   |

---

## 9. 数学公式（LaTeX）

### 行内公式

爱因斯坦质能方程是 $E = mc^2$，其中 $m$ 是质量，$c$ 是光速 🌟。

二次方程的解为：$x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}$。

### 公式块（Block Math）

欧拉恒等式：

$$
e^{i\pi} + 1 = 0
$$

贝叶斯定理：

$$
P(A|B) = \frac{P(B|A) \cdot P(A)}{P(B)}
$$

矩阵示例：

$$
\begin{bmatrix}
a & b \\
c & d
\end{bmatrix}
\quad
\vec{v} = \begin{pmatrix} x \\ y \\ z \end{pmatrix}
$$

---

## 10. 脚注（Footnotes）

这是一个带有脚注的例子[^example].

另一个引用[^citation].

[^example]: 这是脚注内容，用于补充说明。
[^citation]: 引用来源：《Markdown 权威指南》，2025年版。

---

## 11. 表情符号（Emoji）

常用表情：
- 😊 微笑
- 🚀 发射
- 🔥 火热
- 🐞 Bug 修复
- 🎉 成功！
- ⚠️ 注意事项
- ❌ 错误
- ✅ 正确

> 渲染器应正确显示 Unicode 表情符号。

---

## 12. 内嵌 HTML（可选支持）

某些 Markdown 解析器支持 HTML：

<details id="__DETAIL_0__"/>


---

## 13. 自动链接与邮箱

网址自动识别：https://www.example.com

邮箱自动识别：contact@example.org

---

## 14. 结束语

✅ 所有 Markdown 语法均已测试  
🎯 请确认以下内容是否完美渲染：

- [ ] 各级标题
- [ ] 加粗、斜体、删除线
- [ ] 列表（含任务列表）
- [ ] 表格与对齐
- [ ] 代码块与语法高亮
- [ ] 数学公式（行内与块）
- [ ] 表情符号显示正常
- [ ] 脚注可点击跳转
- [ ] 图片与链接有效
- [ ] 引用与分隔线清晰

感谢使用本测试文档！👏🎉
