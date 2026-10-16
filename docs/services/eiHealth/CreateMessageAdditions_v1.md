# CreateMessageAdditions

绑定问答额外信息。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/chats/{{chat_id}}/messages/{{message_id}}/additions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud eiHealth CreateMessageAdditions/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateMessageAdditions/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data_path": "value",
    "job_id": "value",
    "job_type": "value",
    "tool_type": "value",
    "type": "value",
    "workspace_id": "value"
  },
  "path": {
    "chat_id": "value",
    "message_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth CreateMessageAdditions/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
