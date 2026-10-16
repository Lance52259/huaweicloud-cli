# ShowChat

获取对话详情。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/chats/{{chat_id}}`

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
```

## 请求示例

```bash
hcloud eiHealth ShowChat/v1 --cli-profile=profileName --project_id=value --chat_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：
    对话ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  title
    string    **参数解释**：
    对话名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  alias
    string    **参数解释**：
    对话别名。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  create_time
    string    **参数解释**：
    对话创建时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  update_time
    string    **参数解释**：
    对话更新时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  repo_ids.[N]
    array<string>    **参数解释**：
    绑定的知识库ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  agent_type
    string    **参数解释**：
    助手类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * auto：通用助手
    * drug：药物助手
    * gene：基因助手
    **默认取值**：
    不涉及
  agent_role
    string    **参数解释**：
    助手角色。
    **约束限制**：
    不涉及
    **取值范围**：
    * Common：对话助手角色
    * Biomed：作业助手角色
    **默认取值**：
    Common
  chat_messages.[N].id
    string    **参数解释**：
    问答ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chat_messages.[N].role
    string    **参数解释**：
    问答角色。
    **约束限制**：
    不涉及
    **取值范围**：
    * user：用户问题的内容
    * assistant：助手回答内容
    **默认取值**：
    不涉及
  chat_messages.[N].type
    string    **参数解释**：
    问答类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * chat_call：普通问答
    * tool_call：实验问答
    * deepresearch_call：深度探究
    **默认取值**：
    不涉及
  chat_messages.[N].create_time
    string    **参数解释**：
    问答创建时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chat_messages.[N].update_time
    string    **参数解释**：
    问答更新时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chat_messages.[N].message.content
    string    **参数解释**：
    对话内容。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chat_messages.[N].message.reasoning_content
    string    **参数解释**：
    深度搜索思维链内容。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chat_messages.[N].message.tool_calls.[N].type
    string    **参数解释**：
    工具类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * drug_job：药物作业
    * workflow：流程作业
    **默认取值**：
    不涉及
  chat_messages.[N].message.tool_calls.[N].name
    string    **参数解释**：
    工具名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chat_messages.[N].message.tool_calls.[N].operation
    string    **参数解释**：
    工具操作。
    **约束限制**：
    不涉及
    **取值范围**：
    * create：新增
    * delete：删除
    * update：修改
    * query：查询
    **默认取值**：
    不涉及
  chat_messages.[N].message.tool_calls.[N].parameters.{*}
    object    **参数解释**：
    工具调用所需参数列表。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chat_messages.[N].addition.workspace_id
    string    **参数解释**：
    实验问答使用的空间ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chat_messages.[N].addition.job_id
    string    **参数解释**：
    实验问答的作业ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chat_messages.[N].addition.tool_type
    string    **参数解释**：
    实验类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * drug_job：药物实验作业
    * workflow_job：流程实验作业
    **默认取值**：
    不涉及
  chat_messages.[N].addition.job_type
    string    **参数解释**：
    作业类型。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chat_messages.[N].addition.data_path
    string    **参数解释**：
    深度探究生成报告存储路径。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_type": "auto",
  "alias": "alias",
  "chat_messages": [
    {
      "create_time": "2021-01-30T02:34:36Z",
      "id": "56e0f1b0-ac10-46a5-8fa7-b26831d7d488",
      "type": "chat_call",
      "update_time": "2021-01-30T02:34:36Z"
    }
  ],
  "create_time": "2021-01-30T02:34:36Z",
  "id": "56e0f1b0-ac10-46a5-8fa7-b26831d7d488",
  "repo_ids": [
    "56e0f1b0-ac10-46a5-8fa7-b26831d7d488"
  ],
  "title": "demo_title",
  "update_time": "2021-01-30T02:34:36Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
