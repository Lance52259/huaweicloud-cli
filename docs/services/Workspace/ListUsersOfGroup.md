# ListUsersOfGroup

该接口用于查询用户组中的用户。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/groups/{{group_id}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    用户组ID。
  --active_type
    optional    string    query    激活类型。
    - USER_ACTIVATE：用户激活
    - ADMIN_ACTIVATE：管理员激活
  --description
    optional    string    query    用户描述支持模糊查询。
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --limit
    optional    integer    query    用于分页查询，返回桌面数量限制。如果不指定或为0，默认2000，最大10000。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --user_name
    optional    string    query    用户名支持模糊查询。
  --user_names
    optional    array<string>    query    用户名列表，支持多用户名查询。
```

## 请求示例

1. 执行 `hcloud Workspace ListUsersOfGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListUsersOfGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "group_id": "value",
    "project_id": "value"
  },
  "query": {
    "active_type": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "user_name": "value",
    "user_names": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ListUsersOfGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].id
    string    用户ID。
  users.[N].user_name
    string    桌面用户名。
  users.[N].domain
    string    用户所属域名。
  users.[N].user_email
    string    用户邮箱。
  users.[N].user_phone
    string    用户手机号。
  users.[N].total_desktops
    integer    用户桌面数。
  users.[N].enterprise_project_id
    string    企业项ID。
  users.[N].description
    string    用户描述。
  total_count
    integer    用户列表中用户总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 2,
  "users": [
    {
      "id": "8357fd328c62447d94e452bf49xxxx",
      "user_email": "xx1@mail.com",
      "user_name": "user1",
      "user_phone": "18818008887"
    },
    {
      "id": "8357fd328c62447d94e452bf495xxxx",
      "user_email": "xx2@mail.com",
      "user_name": "user2",
      "user_phone": "18818008888"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
