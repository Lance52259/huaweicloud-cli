# ListAdOuUsers

查询OU下用户信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/ou-users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ou_dn
    required    string    query    OU的域名地址。
  --has_existed
    optional    boolean    query    用户是否已存在。
  --limit
    optional    integer    query    用于分页查询，返回桌面数量限制。如果不指定，则返回所有符合条件的桌面。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --user_name
    optional    string    query    用户名，支持模糊查询。
```

## 请求示例

1. 执行 `hcloud Workspace ListAdOuUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListAdOuUsers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "has_existed": true,
    "limit": 1,
    "offset": 1,
    "ou_dn": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud Workspace ListAdOuUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user_infos.[N].user_name
    string    名称。
  user_infos.[N].expired_time
    string    过期时间 -1代表永不过期。
  user_infos.[N].has_existed
    boolean    是否存在于用户列表。
  total_count
    integer    用户数。
  enable_create_count
    integer    可以创建的用户数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 2,
  "user_infos": [
    {
      "expired_time": "2022-12-17 00:00:00",
      "has_existed": false,
      "user_name": "wksmanager"
    },
    {
      "expired_time": "-1",
      "has_existed": false,
      "user_name": "wksmanager"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
