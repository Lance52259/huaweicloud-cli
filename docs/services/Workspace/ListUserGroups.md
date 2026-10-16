# ListUserGroups

查询用户组列表，支持分页。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain
    optional    string    query    根据用户组的域名进行过滤。
  --keyword
    optional    string    query    用来匹配用户组的搜索关键字。例如根据组名模糊查询。
  --limit
    optional    string    query    用于分页查询，返回用户组数量限制。如果不指定或为0，则使用默认值100，从1开始，最大100。
  --offset
    optional    string    query    用于分页查询，查询的起始记录序号，从0开始，默认值0，必须与limit同时使用。
  --platform_type
    optional    array<string>    query    用户类型。
    * AD： AD域用户
    * LOCAL： 本地liteAs用户
    * UOS： UOS域用户
```

## 请求示例

1. 执行 `hcloud Workspace ListUserGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListUserGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value",
    "keyword": "value",
    "limit": "value",
    "offset": "value",
    "platform_type": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ListUserGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    满足条件的用户组总数。
  user_groups.[N].name
    string    用户组名。
  user_groups.[N].id
    string    用户组ID。
  user_groups.[N].create_time
    string    用户组对应的创建时间，UTC时间：yyyy-MM-ddTHH:mm:ss.SSSZ。
  user_groups.[N].description
    string    用户组描述。
  user_groups.[N].user_quantity
    integer    用户列表中用户数。
  user_groups.[N].realm_id
    string    用户组域Id。
  user_groups.[N].platform_type
    string    用户组类型。
    * AD： AD域用户组
    * LOCAL： 本地liteAs用户组
    * UOS： UOS域用户组
  user_groups.[N].group_dn
    string    用户组专有名。
  user_groups.[N].domain
    string    用户组域名。
  user_groups.[N].sid
    string    用户组sid。
  user_groups.[N].total_desktops
    integer    用户列表中用户数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 1,
  "user_groups": [
    {
      "create_time": "string",
      "description": "string",
      "domain": "string",
      "group_dn": "string",
      "id": "string",
      "name": "string",
      "parent": {},
      "platform_type": "AD",
      "realm_id": "string",
      "sid": "string",
      "total_desktops": 0,
      "user_quantity": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
