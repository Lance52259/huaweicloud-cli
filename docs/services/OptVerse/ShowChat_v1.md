# ShowChat

获取对话详情。

- 云服务：OptVerse（OptVerse）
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
hcloud OptVerse ShowChat/v1 --cli-profile=profileName --project_id=value --chat_id=value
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
    * optverse：天筹工具链
    * predict：预测工具链
    * vrp：路径规划工具链
    * demand：需求助手
    **默认取值**：
    不涉及
  route_id
    string    **参数解释**：
    对话路由ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chat_messages.[N].[N]
    array<object>    **参数解释**：
    单轮对话，第一个元素为用户问题(Object)，后续元素为Agent回答事件(Array)。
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
  "agent_type": "optverse",
  "alias": "alias",
  "chat_messages": [
    {
      "create_time": "2021-01-30T02:34:36Z",
      "id": "56e0f1b0-ac10-46a5-8fa7-b26831d7d488",
      "message": {
        "content": "什么是定量构效关系"
      },
      "type": "chat_call",
      "update_time": "2021-01-30T02:34:36Z"
    }
  ],
  "create_time": "2021-01-30T02:34:36Z",
  "id": "56e0f1b0-ac10-46a5-8fa7-b26831d7d488",
  "title": "demo_title",
  "update_time": "2021-01-30T02:34:36Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
