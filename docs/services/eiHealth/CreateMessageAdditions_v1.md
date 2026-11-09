# CreateMessageAdditions

绑定问答额外信息。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/chats/{{chat_id}}/messages/{{message_id}}/additions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --chat_id
    required    string    path    **参数解释**：
    对话ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --message_id
    required    string    path    **参数解释**：
    问答ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --type
    required    string    body    **参数解释**：
    问答类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * chat_call：普通问答
    * tool_call：实验问答
    * deepresearch_call：深度探究
    **默认取值**：
    不涉及
  --data_path
    optional    string    body    **参数解释**：
    深度探究生成报告存储路径。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围为[1-1024]个字符。
    **默认取值**：
    不涉及
  --job_id
    optional    string    body    **参数解释**：
    实验问答的作业ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --job_type
    optional    string    body    **参数解释**：
    作业类型。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围为[1-64]个字符。
    **默认取值**：
    不涉及
  --tool_type
    optional    string    body    **参数解释**：
    实验类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * drug_job：药物实验作业
    * workflow_job：流程实验作业
    **默认取值**：
    不涉及
  --workspace_id
    optional    string    body    **参数解释**：
    实验问答使用的空间ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateMessageAdditions/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateMessageAdditions/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data_path": "string",
    "job_id": "string",
    "job_type": "string",
    "tool_type": "drug_job",
    "type": "chat_call",
    "workspace_id": "string"
  },
  "path": {
    "chat_id": "value",
    "message_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth CreateMessageAdditions/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
