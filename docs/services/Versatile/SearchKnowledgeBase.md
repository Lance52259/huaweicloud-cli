# SearchKnowledgeBase

提供多知识库并行检索能力，支持语义、关键词、混合及FAQ四种检索模式，并允许自定义相似度阈值与返回结果数量，实现精准高效的信息匹配。

**适用场景**：
- 同时从多个知识库或文档集合中搜索相关内容。
- 在预设的问答列表中快速定位最相关的答案（FAQ检索）。
- 通过混合模式或调整阈值，兼顾搜索结果的准确性和全面性。

- 云服务：Versatile（Versatile）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/knowledge-bases/retrieve`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --knowledge_base_ids.[N]
    required    array<string>    body    知识库ID。
  --query
    required    string    body    **参数解释**：
    用户输入的问题或关键词。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    长度 1 至 4096 字符。
    
    **默认取值**：
    不涉及。
  --image_mask_policy
    optional    string    body    **参数解释**：
    知识检索结果切片中，对图片标签进行处理和保留的具体方式。
    
    **约束限制**：
    该功能要求被检索的知识库本身支持返回图片信息。
    
    **取值范围**：
    - RETAIN_IMAGE_ID：保留图片ID，格式：{KI|imageId}。
    - RETAIN_PLACEHOLDER：保留占位符，格式：{KI|N}，N为序号。
    - REMOVE_IMAGE：移除图片（即替换为空字符串）。
    
    **默认取值**：
    REMOVE_IMAGE。
  --search_mode
    optional    string    body    **参数解释**：
    检索策略模式。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    - doc：语义检索。
    - keyword：关键词检索。
    - mix：混合检索。
    - faq：FAQ检索。
    
    **默认取值**：
    doc。
  --similarity_threshold
    optional    number    body    **参数解释**：
    检索结果的最低相关度得分，低于此值的片段将被过滤。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    [0.0, 1.0]，包含两端。
    
    **默认取值**：
    0.5。
  --top_k
    optional    integer    body    **参数解释**：
    每个知识库最多返回的检索结果数量。
    
    **约束限制**：
    若传入小数，系统会默认截断小数部分。
    
    **取值范围**：
    1 至 100（含）。
    
    **默认取值**：
    10。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Versatile SearchKnowledgeBase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Versatile SearchKnowledgeBase --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "image_mask_policy": "RETAIN_IMAGE_ID",
    "knowledge_base_ids": [
      {}
    ],
    "query": "测试检索问题。",
    "search_mode": "doc",
    "similarity_threshold": 0,
    "top_k": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Versatile SearchKnowledgeBase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：
    检索结果总数。
    
    **取值范围**：
    不涉及。
  retrieve_result_list.[N].file_id
    string    **参数解释**：
    文件ID（或FAQ ID）。
    
    **取值范围**：
    不涉及。
  retrieve_result_list.[N].title
    string    **参数解释**：
    文档标题（如果是FAQ，返回QUESTION）。
    
    **取值范围**：
    不涉及。
  retrieve_result_list.[N].chunk_id
    string    **参数解释**：
    分片ID。
    
    **取值范围**：
    不涉及。
  retrieve_result_list.[N].content
    string    **参数解释**：
    文本内容（如果是FAQ，返回ANSWER）。
    
    **取值范围**：
    不涉及。
  retrieve_result_list.[N].similarity
    number    **参数解释**：
    相似度。
    
    **取值范围**：
    [0.0, 1.0]，包含两端。
  retrieve_result_list.[N].knowledge_base_id
    string    **参数解释**：
    知识库ID。
    
    **取值范围**：
    不涉及。
  retrieve_result_list.[N].image_ids.[N]
    array<string>    图片ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "retrieve_result_list": [
    {
      "chunk_id": "string",
      "content": "string",
      "file_id": "string",
      "image_ids": [
        "string"
      ],
      "knowledge_base_id": "string",
      "similarity": 0,
      "title": "string"
    }
  ],
  "total": 0
}
```

## 常见错误码

该云服务暂无内置错误码数据。
