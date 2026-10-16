# CheckRecallKnowledgeLibrary

该接口用于知识库召回测试。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/wise-brain-manager/knowledge-library/recall`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --knowledge_library_id
    required    string    body    知识库名称。
  --knowledge_type
    required    string    body    知识库类型
    * QUESTION_ANSWER：问答
    * DOCUMENT：文档
  --query
    required    string    body    知识库召回请求文本
  --score
    optional    number    body    知识库召回得分
  --topk
    optional    integer    body    文档库召回topk
```

## 请求示例

1. 执行 `hcloud MetaStudio CheckRecallKnowledgeLibrary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CheckRecallKnowledgeLibrary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "knowledge_library_id": "value",
    "knowledge_type": "value",
    "query": "value",
    "score": 1,
    "topk": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio CheckRecallKnowledgeLibrary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].document_id
    string    文档ID。
  [N].file_name
    string    文档名称。
  [N].file_type
    string    文档类型。
  [N].question_answer_id
    string    问答对ID。
  [N].content
    string    召回文本
  [N].score
    number    知识库召回得分
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  "string"
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
