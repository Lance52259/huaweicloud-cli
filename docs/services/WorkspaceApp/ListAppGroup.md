# ListAppGroup

查询用户创建的应用组，按照名称、授权类型分页查询。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_group_id
    optional    string    query    应用组ID。
  --app_server_group_id
    optional    string    query    应用服务器组ID。
  --app_type
    optional    string    query    应用组类型：
    * `SESSION_DESKTOP_APP` - 会话桌面app
    * `COMMON_APP` - 普通app
  --authorization_type
    optional    string    query    授权类型：
    * `APP` - 应用
    * `APP_GROUP` - 应用组
  --limit
    optional    integer    query    单次查询的大小[1-100]，默认值10。
  --name
    optional    string    query    应用组名称。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListAppGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListAppGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_group_id": "value",
    "app_server_group_id": "value",
    "app_type": "value",
    "authorization_type": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud WorkspaceApp ListAppGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N]
    array<string>    应用组。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 3,
  "items": [
    {
      "app_count": 0,
      "app_server_group_id": "",
      "app_type": "COMMON_APP",
      "authorization_type": "APP_GROUP",
      "create_at": "2023-06-06T14:14:02.246Z",
      "description": "开放性API测试。",
      "id": "575772274859184145",
      "name": "开放性API创建应用组测试",
      "tenant_id": "a4da8115c9d8464ead3a38309130523f"
    },
    {
      "app_count": 1,
      "app_server_group_id": "cb5a5079-67cb-45f6-9e4a-e489f3d821d6",
      "app_server_group_name": "lmn-530test-勿删",
      "app_type": "COMMON_APP",
      "authorization_type": "APP_GROUP",
      "create_at": "2023-06-05T03:43:24.806Z",
      "description": "",
      "id": "573743978327834676",
      "name": "lmn",
      "tenant_id": "a4da8115c9d8464ead3a38309130523f"
    },
    {
      "app_count": 14,
      "app_server_group_id": "a0890780-7ef2-4aaf-b56d-b25fb53b717e",
      "app_server_group_name": "Nas",
      "app_type": "COMMON_APP",
      "authorization_type": "APP_GROUP",
      "create_at": "2023-04-28T07:17:03.085Z",
      "description": "",
      "id": "561707361090142208",
      "name": "tmp",
      "tenant_id": "a4da8115c9d8464ead3a38309130523f"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
