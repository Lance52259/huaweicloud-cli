# ListSubscribeAiAssistantUsers

查询订阅AI助手的项目，用户组，用户列表

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/users/ai-assistant/subscribe`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    用于分页查询，返回用户数量限制。如果不指定，则返回所有符合条件的用户。
  --offset
    optional    integer    query    分页查询起始条数。
```

## 请求示例

```bash
hcloud Workspace ListSubscribeAiAssistantUsers --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    订阅用户总数。
  users.[N].user_id
    string    用户id。
  users.[N].user_name
    string    桌面用户名。
  users.[N].user_phone
    string    用户手机号。
  users.[N].ai_func
    boolean    ai 功能是否启用。
    * true： 启用
    * false： 不启用
  usergroups.[N].group_id
    string    用户组ID。
  usergroups.[N].group_name
    string    用户组名称。
  usergroups.[N].ai_func
    boolean    ai 功能是否启用。
    * true： 启用
    * false： 不启用
  project.project_id
    string    项目ID。
  project.ai_func
    boolean    ai 功能是否启用。
    * true： 启用
    * false： 不启用
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "project": {
    "ai_func": true,
    "project_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx"
  },
  "total_count": 100,
  "usergroups": [
    {
      "ai_func": false,
      "group_id": "8885bcc45da1f762015da20130a1000"
    }
  ],
  "users": [
    {
      "ai_func": true,
      "user_id": "1c873056-9f4d-11ec-b909-0242ac120002"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
